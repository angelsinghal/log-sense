-- On-call schedules used by notification dispatch

CREATE TABLE IF NOT EXISTS oncall_schedules (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    start_date TIMESTAMPTZ NOT NULL,
    end_date   TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT oncall_schedules_range_check
        CHECK (end_date > start_date)
);

CREATE INDEX IF NOT EXISTS idx_oncall_schedules_start_end
    ON oncall_schedules (start_date, end_date);

CREATE INDEX IF NOT EXISTS idx_oncall_schedules_user_id
    ON oncall_schedules (user_id);
