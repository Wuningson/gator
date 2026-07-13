-- name: CreateFeedFollow :one
WITH inserted_follow_feed AS (
  INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id) 
  VALUES ($1, $2, $3, $4, $5)
  RETURNING *
)
SELECT 
inserted_follow_feed.*, 
feeds.name as feed_name, 
users.name as user_name
FROM inserted_follow_feed
INNER JOIN feeds 
ON feeds.id = inserted_follow_feed.feed_id
INNER JOIN users
ON users.id = inserted_follow_feed.user_id;

-- name: GetFeedFollowsForUser :many
SELECT users.name as user_name, feeds.name as feed_name
FROM feed_follows 
INNER JOIN feeds ON feeds.id = feed_follows.feed_id
INNER JOIN users ON users.id = feed_follows.user_id
WHERE feed_follows.user_id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;
