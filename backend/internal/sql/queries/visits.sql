-- name: CreateVisit :exec
INSERT INTO visits (url_id, user_id)
VALUES ($1, $2);