package store

import (
	"testing"
)

func TestGrantReplay(t *testing.T) {
	ctx, pool := testPool(t)
	const id int64 = 4001
	if _, err := InsertAndRead(ctx, pool, id, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { removeTestPlayer(t, pool, id) })
	if err := Grant(ctx, pool, id, "first-grant", 12); err != nil {
		t.Fatal(err)
	}
	if err := Grant(ctx, pool, id, "first-grant", 12); err != nil {
		t.Fatal(err)
	}
	var got int64
	if err := pool.QueryRow(ctx, "SELECT gold FROM players WHERE id = $1", id).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 12 {
		t.Fatalf("want 12 gold: got %d", got)
	}
}
