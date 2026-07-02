-- +goose Up
-- REWARD_RULE is config-driven so adjustments don't require redeployment.
CREATE TABLE reward_rules (
    key           VARCHAR(50) PRIMARY KEY,
    activity_type VARCHAR(50) NOT NULL,  -- steps | active_minutes
    source        VARCHAR(50),           -- NULL = applies to all sources
    rate          NUMERIC(10,4) NOT NULL, -- fish_treats per unit
    bonus         JSONB,                  -- e.g. {"daily_goal_steps":8000,"daily_goal_reward":50,"daily_manual_cap":30}
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS reward_rules;
