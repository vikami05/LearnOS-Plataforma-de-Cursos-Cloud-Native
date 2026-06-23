ALTER TABLE lesson_completions ADD COLUMN IF NOT EXISTS course_id UUID;

UPDATE lesson_completions SET course_id = '00000000-0000-0000-0000-000000000000' WHERE course_id IS NULL;

ALTER TABLE lesson_completions ALTER COLUMN course_id SET NOT NULL;

DROP INDEX IF EXISTS idx_lesson_completions_user_lesson;
ALTER TABLE lesson_completions DROP CONSTRAINT IF EXISTS lesson_completions_user_lesson_key;

ALTER TABLE lesson_completions ADD UNIQUE (user_id, course_id, lesson_id);
CREATE INDEX IF NOT EXISTS idx_lesson_completions_course_id ON lesson_completions(course_id);
