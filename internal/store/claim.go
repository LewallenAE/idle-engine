package store

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Grant(ctx context.Context, pool *pgxpool.Pool, id int64, key string, award int64) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, "INSERT INTO claims (player_id, request_key, award) VALUES ($1, $2, $3) ON CONFLICT (player_id, request_key) DO NOTHING", id, key, award)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	_, err = tx.Exec(ctx, "UPDATE players SET gold = gold + $1 WHERE id = $2", award, id)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
