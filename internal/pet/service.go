package pet

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/meowmove/backend/internal/reward"
)

const defaultSpeciesKey = "cat"

type Service struct {
	repo       *Repository
	rewardRepo *reward.Repository // for wallet deduction on feed/play
}

func NewService(db *sql.DB) *Service {
	return &Service{
		repo:       NewRepository(db),
		rewardRepo: reward.NewRepository(db),
	}
}

// Get returns the pet for the user, creating it on first call.
// Satiety is calculated at read time to avoid constant DB writes.
func (s *Service) Get(ctx context.Context, userID string) (*Pet, error) {
	row, err := s.repo.EnsurePet(ctx, userID, defaultSpeciesKey)
	if err != nil {
		return nil, err
	}
	species, err := s.repo.GetSpecies(ctx, row.SpeciesKey)
	if err != nil {
		return nil, err
	}
	return s.hydrate(row, species), nil
}

// Feed consumes an inventory item that has a "satiety" effect.
func (s *Service) Feed(ctx context.Context, userID, itemKey string, effects ItemEffects) (*Pet, error) {
	return s.applyEffects(ctx, userID, itemKey, effects)
}

// Play consumes an inventory item that has an "intimacy" effect.
func (s *Service) Play(ctx context.Context, userID, itemKey string, effects ItemEffects) (*Pet, error) {
	return s.applyEffects(ctx, userID, itemKey, effects)
}

func (s *Service) applyEffects(ctx context.Context, userID, itemKey string, effects ItemEffects) (*Pet, error) {
	row, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get pet: %w", err)
	}
	species, err := s.repo.GetSpecies(ctx, row.SpeciesKey)
	if err != nil {
		return nil, err
	}

	// Start from current calculated satiety
	current := s.hydrate(row, species)

	newSatiety := math.Min(current.Satiety+effects.Satiety, species.DefaultState.SatietyMax)
	newIntimacy := current.Intimacy + effects.Intimacy
	newLevel := calcLevel(newIntimacy, species)

	if err := s.repo.UpdateAfterInteraction(ctx, userID, newSatiety, newIntimacy, newLevel); err != nil {
		return nil, err
	}

	current.Satiety = newSatiety
	current.Intimacy = newIntimacy
	current.Level = newLevel
	return current, nil
}

// hydrate calculates current satiety at read time.
func (s *Service) hydrate(row *petRow, species *PetSpecies) *Pet {
	elapsed := time.Since(row.SatietyUpdatedAt).Hours()
	decayed := row.Satiety - species.DefaultState.SatietyDecayPerHour*elapsed
	satiety := math.Max(0, math.Min(decayed, species.DefaultState.SatietyMax))

	return &Pet{
		ID:         row.ID,
		UserID:     row.UserID,
		SpeciesKey: row.SpeciesKey,
		Satiety:    math.Round(satiety*100) / 100,
		Intimacy:   row.Intimacy,
		Level:      row.Level,
		Equipped:   row.Equipped,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
}

func calcLevel(intimacy float64, species *PetSpecies) int {
	var curve []GrowthLevel
	if err := json.Unmarshal(species.GrowthCurve, &curve); err != nil {
		return 1
	}
	level := 1
	for _, g := range curve {
		if intimacy >= g.MinIntimacy {
			level = g.Level
		}
	}
	return level
}

// ItemEffects holds the numeric effects of consuming an item.
type ItemEffects struct {
	Satiety  float64 `json:"satiety"`
	Intimacy float64 `json:"intimacy"`
}

func ParseEffects(raw []byte) (ItemEffects, error) {
	var e ItemEffects
	if raw == nil {
		return e, nil
	}
	err := json.Unmarshal(raw, &e)
	return e, err
}

// VerifyBalance checks the user has enough funds; does NOT deduct.
// Deduction is handled by the economy module before calling pet service.
func (s *Service) VerifyWallet(ctx context.Context, userID string, cost int) error {
	walletID, err := s.rewardRepo.WalletIDByUser(ctx, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("insufficient balance")
		}
		return err
	}
	bal, err := s.rewardRepo.Balance(ctx, walletID, reward.CurrencyFishTreat)
	if err != nil {
		return err
	}
	if bal < cost {
		return fmt.Errorf("insufficient balance: have %d, need %d", bal, cost)
	}
	return nil
}
