-- name: CreateUser :one
INSERT INTO users (id, username, email, password_hash)
VALUES ($1,$2,$3,$4)
RETURNING *;

-- name: GetByID :one
SELECT * FROM users
WHERE id = $1;

-- name: GetByEmail :one
SELECT * FROM users
WHERE email = $1;
