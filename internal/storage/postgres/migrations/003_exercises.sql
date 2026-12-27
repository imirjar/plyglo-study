CREATE TABLE IF NOT EXISTS courses.exercises (
    id        text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    lesson_id text NOT NULL REFERENCES courses.lessons(id) ON DELETE CASCADE,
    "position" integer NOT NULL DEFAULT 0,
    data      text[] NOT NULL DEFAULT '{}',
    answers   text[] NOT NULL DEFAULT '{}',
    updated   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_exercises_lesson_id
    ON courses.exercises (lesson_id, "position");

ALTER TABLE courses.lessons
    DROP COLUMN IF EXISTS content,
    DROP COLUMN IF EXISTS solutions,
    DROP COLUMN IF EXISTS schema_version;
