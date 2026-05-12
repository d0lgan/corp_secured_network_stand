-- name: CreatePolicy :one
INSERT INTO policies (name, allowed_networks, description)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetPolicy :one
SELECT * FROM policies WHERE id = $1;

-- name: GetPolicyByName :one
SELECT * FROM policies WHERE name = $1;

-- name: ListPolicies :many
SELECT * FROM policies ORDER BY id;

-- name: UpdatePolicy :one
UPDATE policies
SET name = $2, allowed_networks = $3, description = $4
WHERE id = $1
RETURNING *;
