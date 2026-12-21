package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"resource-booking/internal/postgres"
	"resource-booking/internal/service"
	"resource-booking/migrations"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAPIWithPostgreSQL(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	base, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer base.Close()
	schema := fmt.Sprintf("booking_test_%d", time.Now().UnixNano())
	if _, e = base.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer func() {
		cleanup, cancelCleanup := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelCleanup()
		if _, err := base.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop integration schema: %v", err)
		}
	}()
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		t.Fatal(e)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	p, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	if _, e = p.Exec(ctx, migrations.InitSQL); e != nil {
		t.Fatal(e)
	}
	gin.SetMode(gin.TestMode)
	repo := postgres.New(p)
	router := NewRouter(service.NewResource(repo), service.NewBooking(repo, repo))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	check := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := request(method, path, body)
		if w.Code != want {
			t.Fatalf("%s %s: wanted %d got %d: %s", method, path, want, w.Code, w.Body.String())
		}
		return w
	}
	check("GET", "/api/resources", "", 200)
	w := check("POST", "/api/resources", `{"name":"Auditorium","type":"room","description":"30 seats"}`, 201)
	if w.Header().Get("Location") != "/api/resources/1" {
		t.Fatal("missing Location")
	}
	check("GET", "/api/resources/1", "", 200)
	check("PUT", "/api/resources/1", `{"name":"Auditorium 305","type":"room"}`, 200)
	check("PUT", "/api/resources/1", `{"name":"Auditorium 305","type":"unknown"}`, 400)
	check("POST", "/api/resources", `{"name":"","type":"room"}`, 400)
	check("GET", "/api/resources/999", "", 404)
	booking := func(id int, start, end string) string {
		return fmt.Sprintf(`{"resource_id":%d,"user_name":"Student","start_time":"2027-01-10T%s:00Z","end_time":"2027-01-10T%s:00Z"}`, id, start, end)
	}
	w = check("POST", "/api/bookings", booking(1, "09:00", "10:00"), 201)
	if w.Header().Get("Location") != "/api/bookings/1" {
		t.Fatal("missing Location")
	}
	w = check("POST", "/api/bookings", booking(1, "09:30", "10:30"), 409)
	var errBody ErrorResponse
	if json.Unmarshal(w.Body.Bytes(), &errBody) != nil || errBody.Error.Code != "conflict" {
		t.Fatal(w.Body.String())
	}
	check("POST", "/api/bookings", booking(1, "10:00", "11:00"), 201)
	check("POST", "/api/bookings", booking(1, "12:00", "11:00"), 400)
	check("POST", "/api/bookings", booking(999, "12:00", "13:00"), 404)
	check("GET", "/api/bookings", "", 200)
	check("GET", "/api/bookings/1", "", 200)
	check("PUT", "/api/bookings/1", booking(1, "10:00", "09:00"), 400)
	check("PUT", "/api/bookings/1", booking(1, "09:15", "10:15"), 409)
	check("PUT", "/api/bookings/1", booking(1, "08:30", "09:45"), 200)
	check("DELETE", "/api/resources/1", "", 409)
	// Both clients request exactly the same free interval concurrently.
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); codes <- request("POST", "/api/bookings", booking(1, "13:00", "14:00")).Code }()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[201] != 1 || counts[409] != 1 {
		t.Fatalf("concurrent conflict not prevented: %v", counts)
	}
	// Different resources can share the same interval.
	check("POST", "/api/resources", `{"name":"Projector","type":"equipment"}`, 201)
	check("POST", "/api/bookings", booking(2, "13:00", "14:00"), 201)
	w = check("GET", "/api/bookings", "", 200)
	var all []BookingResponse
	if e = json.NewDecoder(bytes.NewReader(w.Body.Bytes())).Decode(&all); e != nil {
		t.Fatal(e)
	}
	for _, b := range all {
		check("DELETE", fmt.Sprintf("/api/bookings/%d", b.ID), "", 204)
	}
	check("GET", "/api/bookings/1", "", 404)
	check("DELETE", "/api/resources/1", "", 204)
	check("DELETE", "/api/resources/2", "", 204)
	check("GET", "/swagger/openapi.json", "", 200)
	check("GET", "/health", "", 200)
}

var _ http.Handler = (*gin.Engine)(nil)
