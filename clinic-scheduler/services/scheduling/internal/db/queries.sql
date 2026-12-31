-- name: AppendEvent :exec
INSERT INTO event (aggregate_id, version, type, payload)
VALUES ($1, $2, $3, $4);

-- name: ListEvents :many
SELECT type, payload
FROM event
WHERE aggregate_id = $1
ORDER BY version;

-- name: GetClinic :one
SELECT version, state
FROM clinic
WHERE id = $1;

-- name: ListClinics :many
SELECT id, (state ->> 'name')::text AS name
FROM clinic
ORDER BY name, id;

-- name: SaveClinic :exec
INSERT INTO clinic (id, version, state)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE
SET version = excluded.version, state = excluded.state;
