-- Async incident notifications and on-call assignments

CREATE TABLE IF NOT EXISTS on_call_assignments (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    starts_at  TIMESTAMPTZ NOT NULL,
    ends_at    TIMESTAMPTZ,
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT on_call_assignments_time_check
        CHECK (ends_at IS NULL OR ends_at > starts_at)
);

CREATE INDEX IF NOT EXISTS idx_on_call_assignments_active_window
    ON on_call_assignments (active, starts_at, ends_at);

CREATE TABLE IF NOT EXISTS notifications (
    id              TEXT PRIMARY KEY,
    incident_id     TEXT NOT NULL REFERENCES incidents (id) ON DELETE CASCADE,
    status          VARCHAR(20) NOT NULL,
    attempts        INTEGER NOT NULL DEFAULT 0,
    max_attempts    INTEGER NOT NULL DEFAULT 5,
    last_error      TEXT,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT notifications_status_check
        CHECK (status IN ('queued', 'retrying', 'processing', 'sent', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_notifications_dispatch
    ON notifications (status, next_attempt_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_notifications_incident_unique
    ON notifications (incident_id);
