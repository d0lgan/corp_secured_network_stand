-- name: CreateAuditEvent :one
INSERT INTO audit_log (event_id, actor, target_user_id, event_type, result, details)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetAuditEventByID :one
SELECT * FROM audit_log WHERE event_id = $1;

-- name: ListAuditEvents :many
SELECT * FROM audit_log
WHERE (sqlc.narg('event_type')::text     IS NULL OR event_type     = sqlc.narg('event_type')::text)
  AND (sqlc.narg('actor')::text          IS NULL OR actor          = sqlc.narg('actor')::text)
  AND (sqlc.narg('target_user_id')::uuid IS NULL OR target_user_id = sqlc.narg('target_user_id')::uuid)
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR event_time >= sqlc.narg('from_time')::timestamptz)
  AND (sqlc.narg('to_time')::timestamptz   IS NULL OR event_time <= sqlc.narg('to_time')::timestamptz)
ORDER BY event_time DESC
LIMIT  sqlc.arg('limit_n')::int
OFFSET sqlc.arg('offset_n')::int;

-- name: CountAuditEvents :one
SELECT COUNT(*)::bigint AS total FROM audit_log
WHERE (sqlc.narg('event_type')::text     IS NULL OR event_type     = sqlc.narg('event_type')::text)
  AND (sqlc.narg('actor')::text          IS NULL OR actor          = sqlc.narg('actor')::text)
  AND (sqlc.narg('target_user_id')::uuid IS NULL OR target_user_id = sqlc.narg('target_user_id')::uuid)
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR event_time >= sqlc.narg('from_time')::timestamptz)
  AND (sqlc.narg('to_time')::timestamptz   IS NULL OR event_time <= sqlc.narg('to_time')::timestamptz);

-- name: GetNextAuditSeq :one
SELECT nextval('audit_seq') AS seq;
