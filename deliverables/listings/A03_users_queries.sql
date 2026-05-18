-- Листинг А.03 — SQL-запросы модуля users/roles (sqlc)
-- Из файла: internal/repository/queries/users.sql
-- Версия проекта: a5426e9

-- name: CreateUser :one
INSERT INTO users (username, email, password_hash, role_id, department, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: ListUsers :many
SELECT
    u.id,
    u.username,
    u.email,
    r.name AS role_name,
    u.department,
    u.status,
    u.created_at
FROM users u
LEFT JOIN roles r ON u.role_id = r.id
ORDER BY u.created_at DESC;

-- name: UpdateUserStatus :exec
UPDATE users SET status = $2 WHERE id = $1;

-- name: CreateRole :one
INSERT INTO roles (name, description) VALUES ($1, $2)
RETURNING *;

-- name: GetRoleByName :one
SELECT * FROM roles WHERE name = $1;

-- name: GetRoleByID :one
SELECT * FROM roles WHERE id = $1;

-- name: ListRoles :many
SELECT * FROM roles ORDER BY id;
