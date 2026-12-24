package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"idle-engine/internal/db"
	"idle-engine/internal/store"
)

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}
	pool, err := db.OpenPool(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Local only
	gold, err := store.InsertAndRead(ctx, pool, 101, 25)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(gold)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
