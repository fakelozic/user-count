-- name: GetUserHistory :many
SELECT 
    v.time, 
    u.original_url
FROM visits v
JOIN urls u ON v.url_id = u.id
WHERE v.user_id = $1
ORDER BY v.time DESC
LIMIT 100;

-- name: GetURLStats :one
SELECT count(*) as total_views
FROM visits
WHERE url_id = $1;