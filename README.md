# Idle Engine

A Go and PostgreSQL proof of concept for offline idle-game reward claiming and crash-recoverable background reward processing, built using the standard library and `pgx/v5`.

The HTTP service exposes `POST /claims/{id}` with an `Idempotency-Key` header (1–128 bytes). Each claim awards **3 gold per whole elapsed clock minute**, capped at **60 minutes (180 gold)** per claim, and advances the player's reward cursor atomically.

## Design Highlights

- **Idempotent claims:** `claims` enforces a composite primary key on `(player_id, request_key)` with `INSERT ... ON CONFLICT DO NOTHING`, ensuring network retries keep the original receipt and never pay twice.
- **Deadlock-safe row locking:** `creditThroughTx` locks player state using `SELECT ... FOR NO KEY UPDATE`, avoiding lock-upgrade deadlocks against the `FOR KEY SHARE` lock acquired by foreign-key inserts into `claims`.
- **Crash-recoverable job queue:** Background reward jobs use `FOR UPDATE SKIP LOCKED` backed by a partial index (`WHERE done_at IS NULL`) so balance updates and job completion commit or roll back as a single transaction.
- **Server-authoritative time:** Payout windows are computed from server timestamps truncated to whole minutes, preventing client clock spoofing.
- **Production lifecycle defaults:** Explicit `http.Server` timeouts, per-request `context.WithTimeout` deadlines, and graceful `SIGINT`/`SIGTERM` shutdown on the worker.

## Quickstart

Run all commands from the repository root. Start PostgreSQL 17 with Docker Compose and apply the migrations in order:

```bash
export DB_PASSWORD=idle_dev
docker compose up -d --wait db

export DATABASE_URL="postgres://postgres:${DB_PASSWORD}@127.0.0.1:5433/postgres?sslmode=disable"
export IDLE_TEST_DATABASE_URL="$DATABASE_URL"

for migration in migrations/*.sql; do
  psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$migration"
done
```

## Run Tests

Run the full test suite (including race detection and database-backed concurrency/crash-recovery tests) with all migrations applied and no worker polling the database:

```bash
go test -race -count=1 ./...
go vet ./...
```

To inspect the crash-recovery test output directly:

```bash
go test -v ./internal/store -run '^TestRewardWorkerRecovery$' -count=1
```

What the integration tests verify:

- **Concurrency & idempotency (`TestClaimElapsedConcurrent`):** Fires two concurrent claims with distinct keys against the same 4-minute window, asserting exactly one earns 12 gold and the other records a 0-gold receipt, then checks key replay, sub-minute truncation, stale cutoffs, and the 60-minute cap.
- **Worker crash recovery (`TestRewardWorkerRecovery`):** Enqueues a reward job and terminates a child process with exit code `99` right before `tx.Commit`. Verifies the database rolled back cleanly (pending job, unchanged cursor, 0 balance), then launches a fresh worker process to confirm the job completes once and drains the queue.

## HTTP Smoke Test

Start the API server (`127.0.0.1:8080`):

```bash
go run ./cmd/server
```

In another terminal (with `DATABASE_URL` exported), seed a player 4 minutes behind the current minute and verify idempotent replays and input validation:

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c \
  "INSERT INTO players (id, gold, rewarded_through) VALUES (501, 0, date_trunc('minute', now()) - interval '4 minutes');"

# Both requests return 204 No Content; only the first credits gold
curl -si -X POST -H 'Idempotency-Key: smoke-1' [http://127.0.0.1:8080/claims/501](http://127.0.0.1:8080/claims/501)
curl -si -X POST -H 'Idempotency-Key: smoke-1' [http://127.0.0.1:8080/claims/501](http://127.0.0.1:8080/claims/501)

# Verify single receipt and balance
psql "$DATABASE_URL" -c \
  "SELECT p.gold, c.award FROM players p JOIN claims c ON c.player_id = p.id WHERE p.id = 501;"

# Invalid requests return 400 Bad Request
curl -si -X POST [http://127.0.0.1:8080/claims/501](http://127.0.0.1:8080/claims/501)
curl -si -X POST -H 'Idempotency-Key: smoke-1' [http://127.0.0.1:8080/claims/nope](http://127.0.0.1:8080/claims/nope)
```

## Background Worker

Start the reward worker to poll `reward_jobs` (draining immediately while pending rows exist, otherwise every 250ms) until interrupted:

```bash
go run ./cmd/worker
```

Producers enqueue jobs via `store.EnqueueReward` with a player ID and server-selected cutoff. Each worker locks one pending row with `FOR UPDATE SKIP LOCKED`, credits the player using the same `FOR NO KEY UPDATE` lock as HTTP claims, and marks `done_at` in one transaction.

## Teardown

Stop the container and remove the local data volume for a clean reset:

```bash
docker compose down -v
```
