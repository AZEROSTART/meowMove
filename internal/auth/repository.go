package auth

import (
	"context"
	"database/sql"
	"errors"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindOrCreate(ctx context.Context, provider, providerUID, displayName string) (*User, error) {
	const upsert = `
		INSERT INTO users (auth_provider, provider_uid, display_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (auth_provider, provider_uid) DO UPDATE
		    SET display_name = COALESCE(EXCLUDED.display_name, users.display_name),
		        updated_at   = NOW()
		RETURNING id, auth_provider, provider_uid, display_name, created_at`
	u := &User{}
	err := r.db.QueryRowContext(ctx, upsert, provider, providerUID, nullableStr(displayName)).
		Scan(&u.ID, &u.AuthProvider, &u.ProviderUID, &u.DisplayName, &u.CreatedAt)
	return u, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*User, error) {
	const q = `SELECT id, auth_provider, provider_uid, phone, display_name, created_at FROM users WHERE id=$1`
	u := &User{}
	err := r.db.QueryRowContext(ctx, q, id).
		Scan(&u.ID, &u.AuthProvider, &u.ProviderUID, &u.Phone, &u.DisplayName, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (r *Repository) SaveRefreshToken(ctx context.Context, userID, hash string, expiresAt interface{}) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1,$2,$3)`,
		userID, hash, expiresAt)
	return err
}

func (r *Repository) ConsumeRefreshToken(ctx context.Context, hash string) (userID string, err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	err = tx.QueryRowContext(ctx,
		`DELETE FROM refresh_tokens WHERE token_hash=$1 AND expires_at>NOW() RETURNING user_id`,
		hash).Scan(&userID)
	if err != nil {
		_ = tx.Rollback()
		return "", err
	}
	return userID, tx.Commit()
}

func nullableStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
