-- Create "profile" table
CREATE TABLE "profile" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "full_name" character varying(100) NULL,
  "org_id" uuid NOT NULL,
  PRIMARY KEY ("id")
);
-- Set comment to table: "profile"
COMMENT ON TABLE "profile" IS 'A user profile';
-- Set comment to column: "id" on table: "profile"
COMMENT ON COLUMN "profile"."id" IS 'UUID primary key';
-- Set comment to column: "full_name" on table: "profile"
COMMENT ON COLUMN "profile"."full_name" IS 'The user''s full name';
-- Set comment to column: "org_id" on table: "profile"
COMMENT ON COLUMN "profile"."org_id" IS 'The user''s organization';
