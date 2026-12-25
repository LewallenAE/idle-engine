CREATE TABLE reward_jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    player_id bigint NOT NULL REFERENCES players(id),
    through_at timestamptz NOT NULL,
    done_at timestamptz
);
CREATE INDEX reward_jobs_pending ON reward_jobs (id) WHERE done_at IS NULL;
