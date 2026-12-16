CREATE SCHEMA IF NOT EXISTS courses;

CREATE TABLE IF NOT EXISTS courses.courses (
    id           text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name         varchar(255) NOT NULL,
    description  text NOT NULL DEFAULT '',
    updated      timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    logo_path    varchar(512),
    is_published boolean NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS courses.chapters (
    id          text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    course_id   text NOT NULL REFERENCES courses.courses(id) ON DELETE CASCADE,
    name        varchar(255) NOT NULL,
    description text NOT NULL DEFAULT '',
    updated     timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "position"  integer NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_chapters_course_id
    ON courses.chapters (course_id, "position");

CREATE TABLE IF NOT EXISTS courses.lessons (
    id          text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    chapter_id  text REFERENCES courses.chapters(id) ON DELETE CASCADE,
    title       text NOT NULL,
    text        text NOT NULL DEFAULT '',
    "position"  integer NOT NULL DEFAULT 0,
    updated     timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_lessons_chapter_id
    ON courses.lessons (chapter_id, "position");

CREATE INDEX IF NOT EXISTS idx_courses_published
    ON courses.courses (is_published, updated DESC);
