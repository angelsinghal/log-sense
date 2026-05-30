-- Scope alert rules by tenant organization

ALTER TABLE alert_rules
    ADD COLUMN IF NOT EXISTS organization_id TEXT;

UPDATE alert_rules
SET organization_id = COALESCE(organization_id, '')
WHERE organization_id IS NULL;

ALTER TABLE alert_rules
    ALTER COLUMN organization_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_alert_rules_org_enabled
    ON alert_rules (organization_id, enabled);

CREATE INDEX IF NOT EXISTS idx_alert_rules_org_service
    ON alert_rules (organization_id, service_name);
