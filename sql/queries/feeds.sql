-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES
($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: FetchFeedsForDisplay :many
SELECT feeds.name AS feed_name, feeds.url AS feed_url, users.name AS user_name 
FROM feeds 
INNER JOIN users 
ON feeds.user_id = users.id;

-- name: FetchFeedsByUrl :one
SELECT * FROM feeds WHERE url = $1 LIMIT 1;

-- name: MarkFeedFetchedById :exec
UPDATE feeds SET created_at=$1, last_fetched_at=$1 WHERE id = $2;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at ASC NULLS FIRST LIMIT 1;
