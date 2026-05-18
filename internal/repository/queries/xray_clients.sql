-- name: CreateXrayClient :one
INSERT INTO xray_clients (user_id, client_uuid, flow, email, short_id, subscription_token, policy_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetXrayClientByID :one
SELECT * FROM xray_clients WHERE id = $1;

-- name: GetXrayClientByUserID :one
SELECT * FROM xray_clients
WHERE user_id = $1 AND status = 'active'
ORDER BY issued_at DESC
LIMIT 1;

-- name: GetXrayClientByToken :one
SELECT * FROM xray_clients WHERE subscription_token = $1;

-- name: ListXrayClients :many
SELECT
    xc.id,
    xc.user_id,
    xc.client_uuid,
    xc.flow,
    xc.email,
    xc.short_id,
    xc.subscription_token,
    xc.status,
    xc.policy_id,
    xc.issued_at,
    xc.revoked_at,
    u.username
FROM xray_clients xc
LEFT JOIN users u ON xc.user_id = u.id
ORDER BY xc.issued_at DESC;

-- name: RevokeXrayClient :one
UPDATE xray_clients
SET status = 'revoked', revoked_at = NOW()
WHERE id = $1
RETURNING *;
