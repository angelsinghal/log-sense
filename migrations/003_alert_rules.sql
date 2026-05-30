-- Configurable alert rules for dynamic anomaly detection

CREATE TABLE IF NOT EXISTS alert_rules (
    id           TEXT PRIMARY KEY,
    name         VARCHAR(255) NOT NULL,
    metric_type  VARCHAR(50)  NOT NULL,
    operator     VARCHAR(10)  NOT NULL,
    threshold    DOUBLE PRECISION NOT NULL,
    service_name VARCHAR(255),
    enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT alert_rules_metric_type_check
        CHECK (metric_type IN ('error_rate', 'p95_latency')),
    CONSTRAINT alert_rules_operator_check
        CHECK (operator IN ('gt', 'gte', 'lt', 'lte', 'eq')),
    CONSTRAINT alert_rules_error_rate_threshold_check
        CHECK (metric_type != 'error_rate' OR (threshold >= 0 AND threshold <= 1))
);

CREATE INDEX IF NOT EXISTS idx_alert_rules_enabled
    ON alert_rules (enabled) WHERE enabled = TRUE;

CREATE INDEX IF NOT EXISTS idx_alert_rules_service
    ON alert_rules (service_name) WHERE service_name IS NOT NULL;

-- Default rules (global — apply to all services)
INSERT INTO alert_rules (id, name, metric_type, operator, threshold, service_name, enabled)
VALUES
    ('00000000-0000-4000-8000-000000000001', 'High error rate', 'error_rate', 'gt', 0.05, NULL, TRUE),
    ('00000000-0000-4000-8000-000000000002', 'High p95 latency', 'p95_latency', 'gt', 1000, NULL, TRUE)
ON CONFLICT (id) DO NOTHING;
