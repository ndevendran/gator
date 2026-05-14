-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
	$1,
	$2,
	$3,
	$4

)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE name=$1;

-- name: GetUserById :one
SELECT * FROM users
WHERE id=$1;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetUsers :many
SELECT * FROM users;

-- name: GetFeedFollowsForUser :many
SELECT feed_follows.*, feeds.name AS feed_name, users.name AS user_name
FROM feed_follows
INNER JOIN feeds on feed_follows.feed_id = feeds.id
INNER JOIN users on feed_follows.user_id = users.id
WHERE feed_follows.user_id=$1;
