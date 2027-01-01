-- name: UpsertOrg :one
-- Postgres generates an ID if the given one is blank.
INSERT INTO org (
  id,
  name
) VALUES (
  COALESCE(NULLIF(@id::text, '')::uuid, gen_random_uuid()),
  @name
)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name
RETURNING id;

-- name: GetOrg :one
SELECT * FROM org
WHERE id = $1;

-- name: ListOrgs :many
SELECT * FROM org
LIMIT $1;
