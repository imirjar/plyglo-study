-- Rename Chapter -> Lesson and Lesson -> Dialogue, then attach exercises to
-- the new Lesson (the former chapter).

ALTER TABLE courses.lessons RENAME TO dialogues;
ALTER TABLE courses.dialogues RENAME COLUMN chapter_id TO lesson_id;
ALTER TABLE courses.dialogues DROP COLUMN IF EXISTS title;
ALTER TABLE courses.dialogues ADD COLUMN IF NOT EXISTS image_svg text NOT NULL DEFAULT '';

ALTER TABLE courses.chapters RENAME TO lessons;
ALTER TABLE courses.lessons RENAME COLUMN name TO title;

ALTER INDEX IF EXISTS courses.idx_chapters_course_id RENAME TO idx_lessons_course_id;
ALTER INDEX IF EXISTS courses.idx_lessons_chapter_id RENAME TO idx_dialogues_lesson_id;

-- Exercises used to belong to the old Lesson (now Dialogue). Move them up to
-- the parent new Lesson.
ALTER TABLE courses.exercises ADD COLUMN IF NOT EXISTS new_lesson_id text;
UPDATE courses.exercises e
SET new_lesson_id = d.lesson_id
FROM courses.dialogues d
WHERE e.lesson_id = d.id;

DELETE FROM courses.exercises WHERE new_lesson_id IS NULL;

ALTER TABLE courses.exercises DROP COLUMN lesson_id;
ALTER TABLE courses.exercises RENAME COLUMN new_lesson_id TO lesson_id;
ALTER TABLE courses.exercises ALTER COLUMN lesson_id SET NOT NULL;

ALTER TABLE courses.exercises
    ADD CONSTRAINT exercises_lesson_id_fkey
    FOREIGN KEY (lesson_id) REFERENCES courses.lessons(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_exercises_lesson_id
    ON courses.exercises (lesson_id, "position");
