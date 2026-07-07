package auth

import "time"

type User struct {
	ID          string    `json:"id"`
	AuthProvider string   `json:"-"`
	ProviderUID string    `json:"-"`
	Phone       *string   `json:"phone,omitempty"`
	DisplayName *string   `json:"display_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// LoginRequest covers both phone-OTP and social-token flows.
type LoginRequest struct {
	Provider    string `json:"provider" binding:"required,oneof=phone apple google"` // apple | google | phone
	ProviderUID string `json:"provider_uid"`                 // social subject or phone number
	OTPCode     string `json:"otp_code"`                    // for phone flow (mock in MVP)
	DisplayName string `json:"display_name"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
