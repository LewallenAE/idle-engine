package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"idle-engine/internal/db"
	httpapi "idle-engine/internal/http"
	"idle-engine/internal/store"
)

func run() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}
	pool, err := db.OpenPool(context.Background(), url)
	if err != nil {
		return err
	}
	defer pool.Close()
	handler := httpapi.NewClaimHandler(func(ctx context.Context, id int64, key string) error {
		return store.ClaimElapsed(ctx, pool, id, key, time.Now())
	})
	server := &http.Server{
		Addr: "127.0.0.1:8080", Handler: httpapi.NewClaimMux(handler),
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
	}
	return server.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
