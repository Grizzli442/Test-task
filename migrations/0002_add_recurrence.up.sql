-- Добавляем поля для периодических задач.
--
-- start_date / end_date — границы существования задачи (по календарным датам).
-- recurrence — JSONB с правилом повторения (см. internal/domain/task/recurrence.go).
--   Структура:
--     {"type":"daily","interval":2}
--     {"type":"monthly_day","day":15}
--     {"type":"dates","dates":["2026-04-15","2026-05-20"]}
--     {"type":"even_days"}
--     {"type":"odd_days"}
--
-- Все поля nullable, чтобы остаться обратно-совместимыми с уже существующими
-- задачами без расписания.

ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS start_date DATE,
    ADD COLUMN IF NOT EXISTS end_date   DATE,
    ADD COLUMN IF NOT EXISTS recurrence JSONB;

-- Базовая защита от рассогласований на уровне БД.
ALTER TABLE tasks
    ADD CONSTRAINT tasks_recurrence_requires_start
        CHECK (recurrence IS NULL OR start_date IS NOT NULL);

ALTER TABLE tasks
    ADD CONSTRAINT tasks_end_after_start
        CHECK (end_date IS NULL OR (start_date IS NOT NULL AND end_date >= start_date));

CREATE INDEX IF NOT EXISTS idx_tasks_start_date ON tasks (start_date);
