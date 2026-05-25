-- LogSense initial schema

CREATE TABLE IF NOT EXISTS log_events (
    id           TEXT PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    level        VARCHAR(50)  NOT NULL,
    message      TEXT,
    latency_ms   DOUBLE PRECISION,
    status_code  INT,
    timestamp    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT log_events_level_check
        CHECK (level IN ('info', 'warn', 'error'))
);

COMMENT ON TABLE log_events IS
    'Append-only ingest log. Never UPDATE rows — historical record only.';

CREATE INDEX IF NOT EXISTS idx_log_events_service_timestamp
    ON log_events (service_name, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_log_events_timestamp
    ON log_events (timestamp DESC);

CREATE TABLE IF NOT EXISTS log_metrics (
    id               BIGSERIAL PRIMARY KEY,
    service_name     VARCHAR(255) NOT NULL,
    window_start     TIMESTAMPTZ NOT NULL,
    window_end       TIMESTAMPTZ NOT NULL,
    request_count    INT NOT NULL DEFAULT 0,
    error_count      INT NOT NULL DEFAULT 0,
    p95_latency_ms   DOUBLE PRECISION NOT NULL,
    error_rate       DOUBLE PRECISION NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT log_metrics_window_check
        CHECK (window_end > window_start),
    CONSTRAINT log_metrics_error_rate_check
        CHECK (error_rate >= 0 AND error_rate <= 1),
    CONSTRAINT log_metrics_counts_check
        CHECK (request_count >= 0 AND error_count >= 0 AND error_count <= request_count)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_log_metrics_service_window_unique
    ON log_metrics (service_name, window_start, window_end);

CREATE INDEX IF NOT EXISTS idx_log_metrics_service_window_end
    ON log_metrics (service_name, window_end DESC);

CREATE TABLE IF NOT EXISTS incidents (
    id             TEXT PRIMARY KEY,
    service_name   VARCHAR(255) NOT NULL,
    incident_type  VARCHAR(100) NOT NULL,
    status         VARCHAR(50)  NOT NULL DEFAULT 'open',
    title          VARCHAR(512),
    raw_context    JSONB        NOT NULL DEFAULT '{}',
    ai_summary     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at    TIMESTAMPTZ,

    CONSTRAINT incidents_status_check
        CHECK (status IN ('open', 'resolved')),
    CONSTRAINT incidents_resolved_check
        CHECK (
            (status = 'resolved' AND resolved_at IS NOT NULL)
            OR (status = 'open' AND resolved_at IS NULL)
        )
);

CREATE INDEX IF NOT EXISTS idx_incidents_service_type_status
    ON incidents (service_name, incident_type, status);

CREATE INDEX IF NOT EXISTS idx_incidents_created_at
    ON incidents (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_incidents_raw_context_gin
    ON incidents USING GIN (raw_context);
