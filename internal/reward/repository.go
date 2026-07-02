package reward

import (
	"context"
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ActiveRules(ctx context.Context) ([]RewardRule, error) {
	const q = `SELECT key, activity_type, source, rate, bonus, active FROM reward_rules WHERE active=TRUE`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rules []RewardRule
	for rows.Next() {
		var rule RewardRule
		if err := rows.Scan(&rule.Key, &rule.ActivityType, &rule.Source,
			&rule.Rate, &rule.Bonus, &rule.Active); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

// EnsureWallet creates a wallet for the user if not exists, returns wallet ID.
func (r *Repository) EnsureWallet(ctx context.Context, userID string) (string, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO wallets (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID)
	if err != nil {
		return "", err
	}
	var id string
	err = r.db.QueryRowContext(ctx, `SELECT id FROM wallets WHERE user_id=$1`, userID).Scan(&id)
	return id, err
}

func (r *Repository) InsertTransaction(ctx context.Context, t Transaction) (*Transaction, error) {
	const q = `
		INSERT INTO transactions (wallet_id, currency_key, amount, reason, reference_id)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, created_at`
	err := r.db.QueryRowContext(ctx, q,
		t.WalletID, t.CurrencyKey, t.Amount, t.Reason, t.ReferenceID).
		Scan(&t.ID, &t.CreatedAt)
	return &t, err
}

// Balance returns the current balance (SUM of all transactions).
func (r *Repository) Balance(ctx context.Context, walletID, currencyKey string) (int, error) {
	var bal int
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount),0) FROM transactions WHERE wallet_id=$1 AND currency_key=$2`,
		walletID, currencyKey).Scan(&bal)
	return bal, err
}

// WalletIDByUser returns the wallet ID for a user.
func (r *Repository) WalletIDByUser(ctx context.Context, userID string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM wallets WHERE user_id=$1`, userID).Scan(&id)
	return id, err
}

// ListTransactions returns paginated transactions for a wallet.
func (r *Repository) ListTransactions(ctx context.Context, walletID string, limit, offset int) ([]Transaction, error) {
	const q = `
		SELECT id, wallet_id, currency_key, amount, reason, reference_id, created_at
		FROM transactions
		WHERE wallet_id=$1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, q, walletID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.ID, &t.WalletID, &t.CurrencyKey,
			&t.Amount, &t.Reason, &t.ReferenceID, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// TotalStepsToday returns sum of step activity_records for a user on UTC today.
func (r *Repository) TotalStepsToday(ctx context.Context, userID string) (float64, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	var sum float64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(value),0)
		FROM activity_records
		WHERE user_id=$1 AND activity_type='steps' AND occurred_at>=$2`,
		userID, today).Scan(&sum)
	return sum, err
}
