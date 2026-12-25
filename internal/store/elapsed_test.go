package store

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedCursor(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id int64, cursor time.Time) {
	t.Helper()
	if _, err := pool.Exec(ctx, "INSERT INTO players (id,gold,rewarded_through) VALUES ($1,0,$2)", id, cursor); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { removeTestPlayer(t, pool, id) })
}

func checkPlayer(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id, wantGold int64, wantCursor time.Time) {
	t.Helper()
	var gold int64
	var cursor time.Time
	if err := pool.QueryRow(ctx, "SELECT gold,rewarded_through FROM players WHERE id=$1", id).Scan(&gold, &cursor); err != nil {
		t.Fatal(err)
	}
	if gold != wantGold || !cursor.Equal(wantCursor) {
		t.Fatalf("got (%d, %s), want (%d, %s)", gold, cursor, wantGold, wantCursor)
	}
}

func TestClaimElapsedConcurrent(t *testing.T) {
	ctx, pool := testPool(t)
	const id = 6001
	cutoff := time.Date(2026, 1, 1, 0, 4, 0, 0, time.UTC)
	seedCursor(t, ctx, pool, id, cutoff.Add(-4*time.Minute))
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, key := range []string{"race-a", "race-b"} {
		go func() { <-start; results <- ClaimElapsed(ctx, pool, id, key, cutoff) }()
	}
	close(start)
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	checkPlayer(t, ctx, pool, id, 12, cutoff)
	var paid, empty int
	if err := pool.QueryRow(ctx, "SELECT count(*) FILTER (WHERE award=12), count(*) FILTER (WHERE award=0) FROM claims WHERE player_id=$1", id).Scan(&paid, &empty); err != nil || paid != 1 || empty != 1 {
		t.Fatalf("receipts: paid=%d empty=%d err=%v", paid, empty, err)
	}
	later := cutoff.Add(5 * time.Minute)
	for _, tc := range []struct {
		key     string
		at      time.Time
		gold    int64
		through time.Time
	}{
		{"race-a", later, 12, cutoff},
		{"next", later.Add(30 * time.Second), 27, later},
		{"stale", cutoff, 27, later},
		{"capped", later.Add(75 * time.Minute), 207, later.Add(75 * time.Minute)},
	} {
		if err := ClaimElapsed(ctx, pool, id, tc.key, tc.at); err != nil {
			t.Fatal(err)
		}
		checkPlayer(t, ctx, pool, id, tc.gold, tc.through)
	}
}
