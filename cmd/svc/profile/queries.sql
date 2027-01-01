-- name: UpsertProfile :one
-- Postgres generates an ID if the given one is blank.
INSERT INTO profile (
  id,
  full_name,
  org_id
) VALUES (
  COALESCE(NULLIF(@id::text, '')::uuid, gen_random_uuid()),
  @full_name,
  @org_id
)
ON CONFLICT (id) DO UPDATE SET
  full_name = EXCLUDED.full_name,
  org_id = EXCLUDED.org_id
RETURNING id;

-- name: GetProfile :one
SELECT * FROM profile
WHERE id = $1;

-- name: ListProfiles :many
SELECT * FROM profile
LIMIT $1;
