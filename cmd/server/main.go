package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"resource-booking/internal/config"
	"resource-booking/internal/httpapi"
	"resource-booking/internal/postgres"
	"resource-booking/internal/service"
)

func main() {
	c, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, e := pgxpool.New(ctx, c.DatabaseURL)
	if e != nil {
		cancel()
		log.Fatal("invalid database configuration")
	}
	if e = pool.Ping(ctx); e != nil {
		cancel()
		pool.Close()
		log.Fatal("database unavailable: check DATABASE_URL and PostgreSQL")
	}
	cancel()
	defer pool.Close()
	repo := postgres.New(pool)
	router := httpapi.NewRouter(service.NewResource(repo), service.NewBooking(repo, repo))
	srv := &http.Server{Addr: c.Address, Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	sig, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-sig.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	log.Printf("Resource Booking API: http://%s/swagger/index.html", c.Address)
	log.Printf("Resource Booking web: http://%s/", c.Address)
	if e = srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
		log.Fatal(e)
	}
}
