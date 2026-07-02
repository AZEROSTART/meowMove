-- +goose Up
CREATE TABLE currencies (
    key          VARCHAR(50) PRIMARY KEY,
    display_name VARCHAR(100) NOT NULL
);

CREATE TABLE wallets (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE
);

-- balance is always derived: SELECT COALESCE(SUM(amount),0) FROM transactions WHERE wallet_id=?
CREATE TABLE transactions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id    UUID NOT NULL REFERENCES wallets(id),
    currency_key VARCHAR(50) NOT NULL REFERENCES currencies(key),
    amount       INT NOT NULL,                    -- positive = earned, negative = spent
    reason       VARCHAR(100) NOT NULL,           -- e.g. 'activity_reward', 'purchase_cat_food'
    reference_id UUID,                            -- activity_record.id or inventory_item.id
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transactions_wallet_id ON transactions(wallet_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS wallets;
DROP TABLE IF EXISTS currencies;
