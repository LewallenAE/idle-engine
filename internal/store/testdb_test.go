package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"idle-engine/internal/db"
)

// Point IDLE_TEST_DATABASE_URL at a disposable database, never production.
func testPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("IDLE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set IDLE_TEST_DATABASE_URL to a disposable database with the migrations applied")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	pool, err := db.OpenPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool
}

func removeTestPlayer(t *testing.T, pool *pgxpool.Pool, id int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, "DELETE FROM claims WHERE player_id = $1", id); err != nil {
		t.Errorf("cleanup claims: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM players WHERE id = $1", id); err != nil {
		t.Errorf("cleanup player: %v", err)
	}
}
