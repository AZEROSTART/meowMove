-- +goose Up
CREATE TABLE streaks (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    current     INT NOT NULL DEFAULT 0,
    longest     INT NOT NULL DEFAULT 0,
    last_active DATE
);

CREATE TABLE progress_snapshots (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    period  DATE NOT NULL,              -- first day of the period (week/month)
    -- metrics: {"total_steps":50000, "active_minutes":150, "days_active":5}
    metrics JSONB NOT NULL DEFAULT '{}',
    UNIQUE (user_id, period)
);

-- +goose Down
DROP TABLE IF EXISTS progress_snapshots;
DROP TABLE IF EXISTS streaks;
