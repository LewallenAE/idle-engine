package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"idle-engine/internal/reward"
)

// creditThroughTx accounts for the full window even when the payout hits its cap.
func creditThroughTx(ctx context.Context, tx pgx.Tx, id int64, cutoff time.Time) (int64, error) {
	cutoff = cutoff.Truncate(time.Minute)
	var previous time.Time
	err := tx.QueryRow(ctx, "SELECT rewarded_through FROM players WHERE id=$1 FOR NO KEY UPDATE", id).Scan(&previous)
	if err != nil || !cutoff.After(previous) {
		return 0, err
	}
	award := reward.Credits(int64(cutoff.Sub(previous) / time.Minute))
	_, err = tx.Exec(ctx, "UPDATE players SET rewarded_through=$2, gold=gold+$3 WHERE id=$1", id, cutoff, award)
	return award, err
}

func ClaimElapsed(ctx context.Context, pool *pgxpool.Pool, id int64, key string, cutoff time.Time) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, "INSERT INTO claims (player_id, request_key, award) VALUES ($1,$2,0) ON CONFLICT (player_id, request_key) DO NOTHING", id, key)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	award, err := creditThroughTx(ctx, tx, id, cutoff)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "UPDATE claims SET award=$3 WHERE player_id=$1 AND request_key=$2", id, key, award); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
