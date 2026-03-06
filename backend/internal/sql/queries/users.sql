-- name: CreateUser :one
INSERT INTO users (username, password)
VALUES($1, $2)
RETURNING id, username, created_at, updated_at;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1;

-- name: UpdateUser :one
UPDATE users
SET
    username = $1,
    password = $2,
    updated_at = $3
    WHERE id = $4
RETURNING *;

-- name: DeleteUser :one
DELETE FROM users
WHERE id = $1
RETURNING *;