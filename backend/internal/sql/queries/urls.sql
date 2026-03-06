-- name: UpsertURL :one
INSERT INTO urls (url_hash, original_url)
VALUES ($1, $2)
ON CONFLICT (url_hash) 
DO UPDATE SET original_url = EXCLUDED.original_url
RETURNING id;