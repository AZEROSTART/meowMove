package economy

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ListItems(ctx context.Context) ([]Item, error) {
	const q = `
		SELECT key, category_key, display_name, price, currency_key, effects, active
		FROM items WHERE active=TRUE ORDER BY category_key, price`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.Key, &it.CategoryKey, &it.DisplayName,
			&it.Price, &it.CurrencyKey, &it.Effects, &it.Active); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *Repository) GetItem(ctx context.Context, key string) (*Item, error) {
	const q = `SELECT key, category_key, display_name, price, currency_key, effects, active FROM items WHERE key=$1`
	it := &Item{}
	err := r.db.QueryRowContext(ctx, q, key).Scan(
		&it.Key, &it.CategoryKey, &it.DisplayName, &it.Price, &it.CurrencyKey, &it.Effects, &it.Active)
	if err != nil {
		return nil, err
	}
	return it, nil
}

// Purchase atomically deducts wallet balance and adds to inventory.
func (r *Repository) Purchase(ctx context.Context, userID, walletID, itemKey, currencyKey string, price, quantity int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Check balance
	var bal int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount),0) FROM transactions WHERE wallet_id=$1 AND currency_key=$2`,
		walletID, currencyKey).Scan(&bal); err != nil {
		return err
	}
	total := price * quantity
	if bal < total {
		return fmt.Errorf("insufficient balance: have %d, need %d", bal, total)
	}

	// Deduct
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO transactions (wallet_id, currency_key, amount, reason)
		 VALUES ($1,$2,$3,$4)`,
		walletID, currencyKey, -total, "purchase_"+itemKey); err != nil {
		return err
	}

	// Add to inventory
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO inventory_items (user_id, item_key, quantity) VALUES ($1,$2,$3)
		 ON CONFLICT (user_id, item_key) DO UPDATE SET quantity = inventory_items.quantity + EXCLUDED.quantity`,
		userID, itemKey, quantity); err != nil {
		return err
	}

	return tx.Commit()
}

// ConsumeItem decrements inventory by 1 and returns the item's effects JSON.
func (r *Repository) ConsumeItem(ctx context.Context, userID, itemKey string) ([]byte, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var qty int
	if err := tx.QueryRowContext(ctx,
		`SELECT quantity FROM inventory_items WHERE user_id=$1 AND item_key=$2 FOR UPDATE`,
		userID, itemKey).Scan(&qty); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("item %s not in inventory", itemKey)
		}
		return nil, err
	}
	if qty < 1 {
		return nil, fmt.Errorf("no %s left in inventory", itemKey)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE inventory_items SET quantity=quantity-1 WHERE user_id=$1 AND item_key=$2`,
		userID, itemKey); err != nil {
		return nil, err
	}

	var effects []byte
	if err := tx.QueryRowContext(ctx,
		`SELECT effects FROM items WHERE key=$1`, itemKey).Scan(&effects); err != nil {
		return nil, err
	}

	return effects, tx.Commit()
}

// ListInventory returns the user's current inventory.
func (r *Repository) ListInventory(ctx context.Context, userID string) ([]InventoryItem, error) {
	const q = `
		SELECT ii.item_key, i.display_name, ii.quantity, i.effects
		FROM inventory_items ii
		JOIN items i ON i.key = ii.item_key
		WHERE ii.user_id=$1 AND ii.quantity>0`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InventoryItem
	for rows.Next() {
		var it InventoryItem
		if err := rows.Scan(&it.ItemKey, &it.DisplayName, &it.Quantity, &it.Effects); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *Repository) WalletIDByUser(ctx context.Context, userID string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM wallets WHERE user_id=$1`, userID).Scan(&id)
	return id, err
}
