-- Create "license" table
CREATE TABLE "license" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "start_time" timestamptz NOT NULL,
  "end_time" timestamptz NOT NULL,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id")
);
-- Set comment to table: "license"
COMMENT ON TABLE "license" IS 'A license indicating some kind of purchase, valid for a specific window of time';
-- Set comment to column: "id" on table: "license"
COMMENT ON COLUMN "license"."id" IS 'UUID primary key';
-- Set comment to column: "user_id" on table: "license"
COMMENT ON COLUMN "license"."user_id" IS 'The license''s user';
