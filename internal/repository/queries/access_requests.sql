-- name: CreateAccessRequest :one
INSERT INTO access_requests (
    user_id, requested_by, purpose, requested_resources,
    valid_from, valid_until, status
) VALUES (
    $1, $2, $3, $4, $5, $6,
    COALESCE(sqlc.narg('status')::text, 'pending')
)
RETURNING *;

-- name: GetAccessRequest :one
SELECT * FROM access_requests WHERE id = $1;

-- name: ListAccessRequests :many
SELECT * FROM access_requests
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY created_at DESC;

-- name: ListAccessRequestsByRequester :many
SELECT * FROM access_requests
WHERE requested_by = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY created_at DESC;

-- name: ApproveAccessRequest :one
UPDATE access_requests
SET status = 'approved', approved_by = $2
WHERE id = $1
RETURNING *;

-- name: RejectAccessRequest :one
UPDATE access_requests
SET status = 'rejected', approved_by = $2
WHERE id = $1
RETURNING *;
