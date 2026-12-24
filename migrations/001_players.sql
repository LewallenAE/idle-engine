CREATE TABLE players (id bigint PRIMARY KEY, gold bigint NOT NULL CHECK (gold >= 0));

