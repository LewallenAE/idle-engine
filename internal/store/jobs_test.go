package store

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"idle-engine/internal/db"
)

func TestRewardWorkerChild(t *testing.T) {
	mode := os.Getenv("IDLE_WORKER_CHILD")
	if mode == "" {
		t.Skip("subprocess helper")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := db.OpenPool(ctx, os.Getenv("IDLE_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	worked, err := WorkOne(ctx, pool, func() {
		if mode == "crash" {
			os.Exit(99)
		}
	})
	if err != nil || !worked {
		t.Fatalf("worked=%t err=%v", worked, err)
	}
}

func TestRewardWorkerRecovery(t *testing.T) {
	ctx, pool := testPool(t)
	var pending int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM reward_jobs WHERE done_at IS NULL").Scan(&pending); err != nil || pending != 0 {
		t.Fatalf("need an empty test queue: pending=%d err=%v", pending, err)
	}
	const id = 7001
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cutoff := start.Add(4 * time.Minute)
	seedCursor(t, ctx, pool, id, start)
	job, err := EnqueueReward(ctx, pool, id, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM reward_jobs WHERE id=$1", job); err != nil {
			t.Error(err)
		}
	})
	run := func(mode string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRewardWorkerChild$")
		cmd.Env = append(os.Environ(), "IDLE_WORKER_CHILD="+mode)
		return cmd.CombinedOutput()
	}
	checkDone := func(want bool) {
		t.Helper()
		var done bool
		if err := pool.QueryRow(ctx, "SELECT done_at IS NOT NULL FROM reward_jobs WHERE id=$1 FOR UPDATE", job).Scan(&done); err != nil || done != want {
			t.Fatalf("done=%t want=%t err=%v", done, want, err)
		}
	}
	out, err := run("crash")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 99 {
		t.Fatalf("expected exit 99: %v %s", err, out)
	}
	checkDone(false)
	checkPlayer(t, ctx, pool, id, 0, start)
	if out, err := run("resume"); err != nil {
		t.Fatalf("resume: %v %s", err, out)
	}
	checkDone(true)
	checkPlayer(t, ctx, pool, id, 12, cutoff)
	if worked, err := WorkOne(ctx, pool, nil); err != nil || worked {
		t.Fatalf("expected empty queue: worked=%t err=%v", worked, err)
	}
}
