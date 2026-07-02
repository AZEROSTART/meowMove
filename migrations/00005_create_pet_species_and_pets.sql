-- +goose Up
CREATE TABLE pet_species (
    species_key  VARCHAR(50) PRIMARY KEY,
    display_name VARCHAR(100) NOT NULL,
    -- growth_curve: [{level:1, min_intimacy:0}, {level:2, min_intimacy:100}, ...]
    growth_curve JSONB NOT NULL DEFAULT '[]',
    -- default_state: {satiety_max:100, satiety_decay_per_hour:2.0, ...}
    default_state JSONB NOT NULL DEFAULT '{}',
    asset_refs   JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE pets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    species_key VARCHAR(50) NOT NULL REFERENCES pet_species(species_key),
    satiety     NUMERIC(6,2) NOT NULL DEFAULT 80,
    satiety_updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),  -- needed for read-time decay calc
    intimacy    NUMERIC(10,2) NOT NULL DEFAULT 0,
    level       INT NOT NULL DEFAULT 1,
    equipped    JSONB NOT NULL DEFAULT '{}',  -- {slot: item_key}
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS pets;
DROP TABLE IF EXISTS pet_species;
