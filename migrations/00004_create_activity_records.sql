-- +goose Up
CREATE TABLE activity_records (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source             VARCHAR(50) NOT NULL,  -- healthkit | healthconnect | manual
    activity_type      VARCHAR(50) NOT NULL,  -- steps | active_minutes
    value              NUMERIC(12,2) NOT NULL,
    device_activity_id VARCHAR(255),          -- HealthKit UUID for dedup
    occurred_at        TIMESTAMPTZ NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Dedup: same device event can't be recorded twice for the same user
CREATE UNIQUE INDEX idx_activity_records_dedup
    ON activity_records(user_id, device_activity_id)
    WHERE device_activity_id IS NOT NULL;

CREATE INDEX idx_activity_records_user_date
    ON activity_records(user_id, occurred_at DESC);

-- +goose Down
DROP TABLE IF EXISTS activity_records;
