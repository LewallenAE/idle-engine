ALTER TABLE players ADD COLUMN rewarded_through timestamptz NOT NULL
    DEFAULT date_trunc('minute', statement_timestamp());
