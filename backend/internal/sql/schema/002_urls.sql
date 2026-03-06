-- +goose Up
CREATE TABLE
    IF NOT EXISTS urls (
        id SERIAL PRIMARY KEY,
        url_hash TEXT UNIQUE NOT NULL,
        original_url TEXT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
    );

CREATE INDEX IF NOT EXISTS idx_urls_hash ON urls (url_hash);

-- +goose Down