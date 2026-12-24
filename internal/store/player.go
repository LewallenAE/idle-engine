package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertAndRead(ctx context.Context, pool *pgxpool.Pool, id, initial int64) (int64, error) {
	_, err := pool.Exec(ctx, "INSERT INTO players (id, gold) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET gold = EXCLUDED.gold", id, initial)
	if err != nil {
		return 0, err
	}
	var gold int64
	err = pool.QueryRow(ctx, "SELECT gold FROM players WHERE id = $1", id).Scan(&gold)
	return gold, err
}
