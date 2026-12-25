package worker

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"idle-engine/internal/store"
)

func Run(ctx context.Context, pool *pgxpool.Pool) error {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		step, cancel := context.WithTimeout(ctx, 3*time.Second)
		worked, err := store.WorkOne(step, pool, nil)
		cancel()
		if err != nil {
			return err
		}
		if worked {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
	return ctx.Err()
}
