# Idle Engine

Run commands from the repository root. The local claim server accepts `POST /claims/{id}` with an `Idempotency-Key` of 1–128 bytes. It awards 3 gold per elapsed whole clock minute, capped at 60 minutes per claim. A successful claim accounts for the entire window. Reusing a key keeps its original receipt even after more time has elapsed.

## Start a disposable database

The verification run used PostgreSQL 16 on a private Unix socket. These Bash commands create a fresh cluster and apply the migrations in order.

```bash
set -e
d=$(mktemp -d /tmp/idle-pg.XXXXXX)
/usr/lib/postgresql/16/bin/initdb -A trust -D "$d/data" > "$d/init.log"
/usr/lib/postgresql/16/bin/pg_ctl -D "$d/data" -l "$d/server.log" -o "-k $d -h ''" -w start
export DATABASE_URL="postgresql:///postgres?host=$d"
export IDLE_TEST_DATABASE_URL="$DATABASE_URL"
for migration in migrations/*.sql; do
  psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$migration"
done
```

For the repository's Postgres 17 Compose service, set `DB_PASSWORD`, run `docker compose up -d --wait db`, and point `DATABASE_URL` at that service on port 5433. Apply the same migration loop once to a fresh database. For a database already on module 04, apply only migrations 003 and 004. Migration 003 initializes existing players at the current minute.

## Verify claims and crash recovery

Run against the disposable database with all four migrations applied and no worker polling it.

```bash
export GOCACHE=/tmp/idle-build-cache
go test -race -count=1 ./...
go test ./internal/store -run '^TestRewardWorkerRecovery$' -count=1 -v
go vet ./...
```

The concurrency test releases two distinct claim keys for one four-minute window and checks both receipts. One earns 12 and the other earns zero. Replaying a key five minutes later leaves the cursor unchanged. A fresh key earns 15 more.

The worker test enqueues a fixed cutoff, then exits a child process with status 99 between the job update and commit. It reads the pending job, original cursor and zero balance, starts a fresh process, and checks for 12 gold, a completed job and an empty queue. The database-backed verification run produced:

```text
=== RUN   TestRewardWorkerRecovery
--- PASS: TestRewardWorkerRecovery (0.04s)
PASS
```

## Run the HTTP smoke test

In the same shell, start the server and seed a fresh four-minute fixture. The amount depends on server time, so seeding just before a minute boundary can add one more minute before the first request.

```bash
go build -o "$d/idle-server" ./cmd/server
"$d/idle-server" > "$d/http.log" 2>&1 &
server_pid=$!
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c "INSERT INTO players (id,gold,rewarded_through) VALUES (501,0,date_trunc('minute',now()) - interval '4 minutes')"
for attempt in 1 2; do
  curl -si -X POST -H 'Idempotency-Key: smoke-1' http://127.0.0.1:8080/claims/501
done
psql "$DATABASE_URL" -c "SELECT p.gold, c.award FROM players p JOIN claims c ON c.player_id=p.id WHERE p.id=501"
curl -si -X POST http://127.0.0.1:8080/claims/501
curl -si -X POST -H 'Idempotency-Key: smoke-1' http://127.0.0.1:8080/claims/nope
kill "$server_pid"
```

The live run returned 204 twice, with one receipt for 12 and a balance of 12. Both invalid requests returned 400. To replay the saved request, repeat the curl loop and SELECT while the server is running.

## Run the reward worker

Run `DATABASE_URL="$DATABASE_URL" go run ./cmd/worker` to poll until interrupted. A trusted producer can call `store.EnqueueReward` with a player ID and server-selected cutoff. Each worker locks one pending job, credits through its saved cutoff using the same player lock as HTTP claims, and records completion in one transaction.

After stopping the worker and server, stop the disposable cluster with `/usr/lib/postgresql/16/bin/pg_ctl -D "$d/data" -m fast -w stop`.
