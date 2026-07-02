package pet

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// petRow is the raw DB representation (satiety stored at last-write time).
type petRow struct {
	ID               string
	UserID           string
	SpeciesKey       string
	Satiety          float64
	SatietyUpdatedAt time.Time
	Intimacy         float64
	Level            int
	Equipped         json.RawMessage
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) EnsurePet(ctx context.Context, userID, speciesKey string) (*petRow, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO pets (user_id, species_key) VALUES ($1,$2) ON CONFLICT (user_id) DO NOTHING`,
		userID, speciesKey)
	if err != nil {
		return nil, err
	}
	return r.findByUserID(ctx, userID)
}

func (r *Repository) findByUserID(ctx context.Context, userID string) (*petRow, error) {
	const q = `
		SELECT id, user_id, species_key, satiety, satiety_updated_at,
		       intimacy, level, equipped, created_at, updated_at
		FROM pets WHERE user_id=$1`
	row := &petRow{}
	return row, r.db.QueryRowContext(ctx, q, userID).Scan(
		&row.ID, &row.UserID, &row.SpeciesKey, &row.Satiety, &row.SatietyUpdatedAt,
		&row.Intimacy, &row.Level, &row.Equipped, &row.CreatedAt, &row.UpdatedAt,
	)
}

func (r *Repository) FindByUserID(ctx context.Context, userID string) (*petRow, error) {
	return r.findByUserID(ctx, userID)
}

func (r *Repository) GetSpecies(ctx context.Context, speciesKey string) (*PetSpecies, error) {
	const q = `SELECT species_key, display_name, growth_curve, default_state, asset_refs FROM pet_species WHERE species_key=$1`
	sp := &PetSpecies{}
	var defaultStateRaw []byte
	err := r.db.QueryRowContext(ctx, q, speciesKey).Scan(
		&sp.SpeciesKey, &sp.DisplayName, &sp.GrowthCurve, &defaultStateRaw, &sp.AssetRefs)
	if err != nil {
		return nil, err
	}
	return sp, json.Unmarshal(defaultStateRaw, &sp.DefaultState)
}

// UpdateAfterInteraction saves satiety and intimacy changes, recalculates level.
func (r *Repository) UpdateAfterInteraction(ctx context.Context, userID string, satiety, intimacy float64, level int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE pets
		SET satiety=$1, satiety_updated_at=NOW(), intimacy=$2, level=$3, updated_at=NOW()
		WHERE user_id=$4`,
		satiety, intimacy, level, userID)
	return err
}
