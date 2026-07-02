package reward

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/meowmove/backend/internal/activity"
	"github.com/meowmove/backend/pkg/event"
)

const CurrencyFishTreat = "fish_treat"

// Engine listens to ActivityRecorded events and calculates rewards.
type Engine struct {
	repo     *Repository
	mu       sync.RWMutex
	rules    []RewardRule
	cacheExp time.Time
}

func NewEngine(db *sql.DB, bus *event.Bus) *Engine {
	e := &Engine{repo: NewRepository(db)}
	bus.Subscribe(event.ActivityRecorded, e.onActivity)
	return e
}

func (e *Engine) onActivity(ev event.Event) {
	payload, ok := ev.Payload.(activity.ActivityRecordedPayload)
	if !ok {
		return
	}
	ctx := context.Background()
	if err := e.processRecord(ctx, payload.Record); err != nil {
		log.Printf("reward engine error for record %s: %v", payload.Record.ID, err)
	}
}

func (e *Engine) processRecord(ctx context.Context, rec *activity.Record) error {
	rules, err := e.cachedRules(ctx)
	if err != nil {
		return err
	}

	walletID, err := e.repo.EnsureWallet(ctx, rec.UserID)
	if err != nil {
		return fmt.Errorf("ensure wallet: %w", err)
	}

	for _, rule := range rules {
		if rule.ActivityType != rec.ActivityType {
			continue
		}
		if rule.Source != nil && *rule.Source != rec.Source {
			continue
		}

		earned := int(math.Floor(rec.Value * rule.Rate))
		if earned <= 0 {
			continue
		}

		refID := rec.ID
		_, err := e.repo.InsertTransaction(ctx, Transaction{
			WalletID:    walletID,
			CurrencyKey: CurrencyFishTreat,
			Amount:      earned,
			Reason:      "activity_reward",
			ReferenceID: &refID,
		})
		if err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}

		// Check daily goal bonus
		if err := e.checkDailyGoalBonus(ctx, rec, rule, walletID); err != nil {
			log.Printf("daily goal bonus error: %v", err)
		}
	}
	return nil
}

func (e *Engine) checkDailyGoalBonus(ctx context.Context, rec *activity.Record, rule RewardRule, walletID string) error {
	if rule.Bonus == nil {
		return nil
	}
	var bonus RuleBonus
	if err := json.Unmarshal(rule.Bonus, &bonus); err != nil {
		return err
	}
	if bonus.DailyGoalSteps == nil || bonus.DailyGoalReward == nil {
		return nil
	}
	if rec.ActivityType != "steps" {
		return nil
	}
	totalToday, err := e.repo.TotalStepsToday(ctx, rec.UserID)
	if err != nil {
		return err
	}
	prevTotal := totalToday - rec.Value
	goal := float64(*bonus.DailyGoalSteps)
	if prevTotal < goal && totalToday >= goal {
		// crossed the goal threshold with this record — issue bonus
		refID := rec.ID
		_, err := e.repo.InsertTransaction(ctx, Transaction{
			WalletID:    walletID,
			CurrencyKey: CurrencyFishTreat,
			Amount:      *bonus.DailyGoalReward,
			Reason:      "daily_goal_bonus",
			ReferenceID: &refID,
		})
		return err
	}
	return nil
}

func (e *Engine) cachedRules(ctx context.Context) ([]RewardRule, error) {
	e.mu.RLock()
	if time.Now().Before(e.cacheExp) {
		rules := e.rules
		e.mu.RUnlock()
		return rules, nil
	}
	e.mu.RUnlock()

	rules, err := e.repo.ActiveRules(ctx)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.rules = rules
	e.cacheExp = time.Now().Add(5 * time.Minute)
	e.mu.Unlock()
	return rules, nil
}
