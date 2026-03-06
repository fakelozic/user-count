-- +goose Up
CREATE TABLE
    IF NOT EXISTS visits (
        id BIGSERIAL PRIMARY KEY,
        time TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        url_id INT REFERENCES urls (id) ON DELETE CASCADE,
        user_id UUID REFERENCES users (id) ON DELETE SET NULL
    );

CREATE INDEX IF NOT EXISTS idx_visits_user_time ON visits (user_id, time DESC);

CREATE INDEX IF NOT EXISTS idx_visits_url ON visits (url_id);

-- +goose Down