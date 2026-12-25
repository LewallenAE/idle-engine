package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func EnqueueReward(ctx context.Context, pool *pgxpool.Pool, playerID int64, trustedThrough time.Time) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx, "INSERT INTO reward_jobs (player_id, through_at) VALUES ($1,$2) RETURNING id", playerID, trustedThrough).Scan(&id)
	return id, err
}

func WorkOne(ctx context.Context, pool *pgxpool.Pool, beforeCommit func()) (bool, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var jobID, playerID int64
	var cutoff time.Time
	err = tx.QueryRow(ctx, `SELECT id, player_id, through_at FROM reward_jobs
		WHERE done_at IS NULL ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&jobID, &playerID, &cutoff)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := creditThroughTx(ctx, tx, playerID, cutoff); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, "UPDATE reward_jobs SET done_at=clock_timestamp() WHERE id=$1", jobID); err != nil {
		return false, err
	}
	if beforeCommit != nil {
		beforeCommit()
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
