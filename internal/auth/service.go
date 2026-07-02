package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/meowmove/backend/internal/config"
)

type Service struct {
	repo *Repository
	cfg  config.JWTConfig
}

func NewService(db *sql.DB, cfg config.JWTConfig) *Service {
	return &Service{repo: NewRepository(db), cfg: cfg}
}

// Login upserts the user and issues a token pair.
// For phone flow in MVP: OTP is not verified (mock), any code is accepted.
func (s *Service) Login(ctx context.Context, req LoginRequest) (*TokenPair, *User, error) {
	providerUID := req.ProviderUID
	if req.Provider == "phone" {
		providerUID = req.ProviderUID // phone number is the uid
	}
	if providerUID == "" {
		return nil, nil, fmt.Errorf("provider_uid required")
	}

	user, err := s.repo.FindOrCreate(ctx, req.Provider, providerUID, req.DisplayName)
	if err != nil {
		return nil, nil, fmt.Errorf("find or create user: %w", err)
	}

	pair, err := s.issueTokenPair(ctx, user.ID)
	return pair, user, err
}

// Refresh validates a refresh token and issues a new pair (rotation).
func (s *Service) Refresh(ctx context.Context, rawToken string) (*TokenPair, error) {
	hash := hashToken(rawToken)
	userID, err := s.repo.ConsumeRefreshToken(ctx, hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("invalid or expired refresh token")
		}
		return nil, err
	}
	return s.issueTokenPair(ctx, userID)
}

func (s *Service) issueTokenPair(ctx context.Context, userID string) (*TokenPair, error) {
	accessTTL := time.Duration(s.cfg.AccessTTLHours) * time.Hour
	accessToken, err := s.signJWT(userID, accessTTL)
	if err != nil {
		return nil, err
	}

	rawRefresh, err := generateToken()
	if err != nil {
		return nil, err
	}
	refreshExpiry := time.Now().Add(time.Duration(s.cfg.RefreshTTLDays) * 24 * time.Hour)
	if err := s.repo.SaveRefreshToken(ctx, userID, hashToken(rawRefresh), refreshExpiry); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &TokenPair{AccessToken: accessToken, RefreshToken: rawRefresh}, nil
}

func (s *Service) signJWT(userID string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(ttl).Unix(),
		"iat": time.Now().Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(s.cfg.Secret))
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}
