-- Create "org" table
CREATE TABLE "org" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "name" character varying(100) NULL,
  PRIMARY KEY ("id")
);
-- Set comment to table: "org"
COMMENT ON TABLE "org" IS 'An organization';
-- Set comment to column: "id" on table: "org"
COMMENT ON COLUMN "org"."id" IS 'UUID primary key';
-- Set comment to column: "name" on table: "org"
COMMENT ON COLUMN "org"."name" IS 'The organization''s name';
