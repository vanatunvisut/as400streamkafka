-- Source Connections

-- name: GetSourceConnectionByID :one
SELECT * FROM source_connections WHERE id = $1;

-- name: ListSourceConnections :many
SELECT * FROM source_connections ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CreateSourceConnection :one
INSERT INTO source_connections (name, host, port, library, username, password_encrypted, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateSourceConnection :one
UPDATE source_connections
SET name = $2, host = $3, port = $4, library = $5, username = $6, password_encrypted = $7
WHERE id = $1
RETURNING *;

-- name: UpdateSourceConnectionStatus :exec
UPDATE source_connections SET status = $2, last_health_check = CURRENT_TIMESTAMP WHERE id = $1;

-- name: DeleteSourceConnection :exec
DELETE FROM source_connections WHERE id = $1;

-- name: CountSourceConnections :one
SELECT COUNT(*) FROM source_connections;

-- Target Connections

-- name: GetTargetConnectionByID :one
SELECT * FROM target_connections WHERE id = $1;

-- name: ListTargetConnections :many
SELECT * FROM target_connections ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CreateTargetConnection :one
INSERT INTO target_connections (name, db_type, host, port, database_name, schema_name, username, password_encrypted, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateTargetConnection :one
UPDATE target_connections
SET name = $2, db_type = $3, host = $4, port = $5, database_name = $6, schema_name = $7, username = $8, password_encrypted = $9
WHERE id = $1
RETURNING *;

-- name: UpdateTargetConnectionStatus :exec
UPDATE target_connections SET status = $2, last_health_check = CURRENT_TIMESTAMP WHERE id = $1;

-- name: DeleteTargetConnection :exec
DELETE FROM target_connections WHERE id = $1;

-- name: CountTargetConnections :one
SELECT COUNT(*) FROM target_connections;
