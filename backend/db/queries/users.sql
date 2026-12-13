-- name: GetUserByGoogleSub :one
SELECT * FROM users
WHERE google_sub = $1;
