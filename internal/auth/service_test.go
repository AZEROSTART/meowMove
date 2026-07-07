package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/meowmove/backend/internal/config"
)

func newTestService(secret string, ttlHours int) *Service {
	return &Service{cfg: config.JWTConfig{Secret: secret, AccessTTLHours: ttlHours}}
}

func TestSignJWT_ValidToken(t *testing.T) {
	svc := newTestService("test-secret-32-bytes-long-enough!", 24)

	userID := "550e8400-e29b-41d4-a716-446655440000"
	token, err := svc.signJWT(userID, time.Hour)
	if err != nil {
		t.Fatalf("signJWT: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	parsed, err := jwt.Parse(token,
		func(*jwt.Token) (any, error) { return []byte(svc.cfg.Secret), nil })
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		t.Fatal("invalid claims")
	}
	if claims["sub"] != userID {
		t.Errorf("sub = %v; want %q", claims["sub"], userID)
	}
}

func TestSignJWT_ExpiredToken(t *testing.T) {
	svc := newTestService("test-secret-32-bytes-long-enough!", 24)

	token, err := svc.signJWT("user-1", -time.Second)
	if err != nil {
		t.Fatalf("signJWT: %v", err)
	}

	_, err = jwt.Parse(token,
		func(*jwt.Token) (any, error) { return []byte(svc.cfg.Secret), nil })
	if err == nil {
		t.Error("expected error for expired token, got nil")
	}
}

func TestSignJWT_WrongSecret(t *testing.T) {
	svc := newTestService("correct-secret-32-bytes-padded!!", 24)

	token, _ := svc.signJWT("user-1", time.Hour)

	_, err := jwt.Parse(token,
		func(*jwt.Token) (any, error) { return []byte("wrong-secret"), nil })
	if err == nil {
		t.Error("expected error with wrong secret, got nil")
	}
}
