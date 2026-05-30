-- Tenant scoping for logs, metrics, and incidents

ALTER TABLE log_events
    ADD COLUMN IF NOT EXISTS organization_id TEXT;

ALTER TABLE log_metrics
    ADD COLUMN IF NOT EXISTS organization_id TEXT;

ALTER TABLE incidents
    ADD COLUMN IF NOT EXISTS organization_id TEXT;

UPDATE log_events
SET organization_id = COALESCE(organization_id, '')
WHERE organization_id IS NULL;

UPDATE log_metrics
SET organization_id = COALESCE(organization_id, '')
WHERE organization_id IS NULL;

UPDATE incidents
SET organization_id = COALESCE(organization_id, '')
WHERE organization_id IS NULL;

ALTER TABLE log_events
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE log_metrics
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE incidents
    ALTER COLUMN organization_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_log_events_org_service_timestamp
    ON log_events (organization_id, service_name, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_log_metrics_org_service_window_end
    ON log_metrics (organization_id, service_name, window_end DESC);

CREATE UNIQUE INDEX IF NOT EXISTS idx_log_metrics_org_service_window_unique
    ON log_metrics (organization_id, service_name, window_start, window_end);

CREATE INDEX IF NOT EXISTS idx_incidents_org_created_at
    ON incidents (organization_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_incidents_org_service_type_status
    ON incidents (organization_id, service_name, incident_type, status);
