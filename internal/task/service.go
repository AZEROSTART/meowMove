package task

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/meowmove/backend/internal/reward"
)

var ErrAlreadyCompleted = errors.New("task already completed today")

type Service struct {
	repo       *Repository
	rewardRepo *reward.Repository
}

func NewService(db *sql.DB) *Service {
	return &Service{
		repo:       NewRepository(db),
		rewardRepo: reward.NewRepository(db),
	}
}

func (s *Service) List(ctx context.Context, userID string) ([]Task, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	tasks, err := s.repo.ListWithStatus(ctx, userID, today)
	if err != nil {
		return nil, err
	}
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, nil
}

func (s *Service) Complete(ctx context.Context, userID, templateID string) (*Task, int, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	tmpl, err := s.repo.GetTemplate(ctx, templateID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, ErrNotFound
		}
		return nil, 0, err
	}

	completedAt, err := s.repo.Complete(ctx, userID, templateID, today)
	if err != nil {
		return nil, 0, err // includes ErrAlreadyCompleted
	}

	// Credit fish treats
	walletID, err := s.rewardRepo.EnsureWallet(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	tx := reward.Transaction{
		WalletID:    walletID,
		CurrencyKey: reward.CurrencyFishTreat,
		Amount:      tmpl.Reward,
		Reason:      "task_completion",
	}
	if _, err := s.rewardRepo.InsertTransaction(ctx, tx); err != nil {
		return nil, 0, err
	}

	task := &Task{
		Template:    *tmpl,
		IsCompleted: true,
		CompletedAt: &completedAt,
	}
	return task, tmpl.Reward, nil
}
