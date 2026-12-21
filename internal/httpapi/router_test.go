package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"resource-booking/internal/domain"
	"resource-booking/internal/service"

	"github.com/gin-gonic/gin"
)

type failingResources struct{ domain.ResourceRepository }

func (failingResources) ListResources(context.Context) ([]domain.Resource, error) {
	return nil, errors.New("database offline: internal details")
}

func TestInternalErrorResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(service.NewResource(failingResources{}), service.NewBooking(nil, nil))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/api/resources", nil))
	var response ErrorResponse
	if w.Code != 500 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Error.Code != "internal_error" || strings.Contains(w.Body.String(), "database offline") {
		t.Fatalf("expected safe 500 error, got %d %s", w.Code, w.Body.String())
	}
}

func TestRESTClientErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(service.NewResource(nil), service.NewBooking(nil, nil))
	for _, tc := range []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"invalid ID", http.MethodGet, "/api/resources/0", "", http.StatusBadRequest, "invalid_input"},
		{"malformed JSON", http.MethodPost, "/api/resources", `{"name":`, http.StatusBadRequest, "invalid_input"},
		{"unknown field", http.MethodPost, "/api/resources", `{"name":"Room","type":"room","extra":true}`, http.StatusBadRequest, "invalid_input"},
		{"trailing JSON", http.MethodPost, "/api/resources", `{"name":"Room","type":"room"} {}`, http.StatusBadRequest, "invalid_input"},
		{"invalid timestamp", http.MethodPost, "/api/bookings", `{"start_time":"tomorrow"}`, http.StatusBadRequest, "invalid_input"},
		{"unknown route", http.MethodGet, "/api/missing", "", http.StatusNotFound, "not_found"},
		{"unsupported method", http.MethodPatch, "/api/resources/1", "", http.StatusMethodNotAllowed, "method_not_allowed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			var body ErrorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode %d response %q: %v", response.Code, response.Body.String(), err)
			}
			if response.Code != tc.status || body.Error.Code != tc.code || body.Error.Message == "" {
				t.Fatalf("expected %d %s with a message, got %d %+v", tc.status, tc.code, response.Code, body.Error)
			}
		})
	}
}

func TestEmbeddedWebClient(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(service.NewResource(nil), service.NewBooking(nil, nil))
	for _, tc := range []struct {
		path, contentType, contains string
	}{
		{"/", "text/html", "Resource Booking"},
		{"/web/app.css", "text/css", ".calendar-row"},
		{"/web/app.js", "application/javascript", "/api/bookings"},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.contentType) || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("unexpected response for %s: %d %s", tc.path, w.Code, w.Header().Get("Content-Type"))
		}
	}
}
