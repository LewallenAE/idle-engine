
CREATE TABLE claims (player_id bigint REFERENCES players(id), request_key text, award bigint NOT NULL, PRIMARY KEY (player_id, request_key));
