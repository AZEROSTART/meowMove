-- +goose Up
CREATE TABLE item_categories (
    key          VARCHAR(50) PRIMARY KEY,
    display_name VARCHAR(100) NOT NULL
);

CREATE TABLE items (
    key          VARCHAR(50) PRIMARY KEY,
    category_key VARCHAR(50) NOT NULL REFERENCES item_categories(key),
    display_name VARCHAR(100) NOT NULL,
    price        INT NOT NULL,
    currency_key VARCHAR(50) NOT NULL REFERENCES currencies(key),
    -- effects: {"satiety": 20, "intimacy": 5, "unlock_anim": "play_ball"}
    effects      JSONB NOT NULL DEFAULT '{}',
    active       BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE inventory_items (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_key VARCHAR(50) NOT NULL REFERENCES items(key),
    quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    UNIQUE (user_id, item_key)
);

-- +goose Down
DROP TABLE IF EXISTS inventory_items;
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS item_categories;
