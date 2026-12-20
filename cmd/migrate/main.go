package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
	"os"
	"resource-booking/migrations"
	"time"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, e := pgx.Connect(ctx, url)
	if e != nil {
		log.Fatal("database unavailable")
	}
	defer conn.Close(context.Background())
	if _, e = conn.Exec(ctx, migrations.InitSQL); e != nil {
		log.Fatal("migration failed: ", e)
	}
	log.Println("migration applied")
}
