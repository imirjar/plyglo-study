ALTER TABLE courses.lessons
    ADD COLUMN IF NOT EXISTS content        jsonb   NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS solutions      jsonb   NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS schema_version integer NOT NULL DEFAULT 1;
