-- name: UpsertLicense :one
-- Postgres generates an ID if the given one is blank.
INSERT INTO license (
  id,
  start_time,
  end_time,
  user_id
) VALUES (
  COALESCE(NULLIF(@id::text, '')::uuid, gen_random_uuid()),
  @start_time,
  @end_time,
  @user_id
)
ON CONFLICT (id) DO UPDATE SET
  start_time = EXCLUDED.start_time,
  end_time = EXCLUDED.end_time,
  user_id = EXCLUDED.user_id
RETURNING id;

-- name: GetLicense :one
SELECT * FROM license
WHERE id = $1;

-- name: ListLicenses :many
SELECT * FROM license
LIMIT $1;
