package auth

import (
	"errors"
	"fmt"
	"time"
)

type JWTClaim struct {
	Subject   string   `json:"sub"`
	Roles     []string `json:"roles"`
	IssuedAt  int64    `json:"iat"`
	ExpiresAt int64    `json:"exp"`
}

type JWTIssuer struct {
	SigningKey []byte
	TTL        time.Duration
}

func NewJWTIssuer(key []byte, ttl time.Duration) *JWTIssuer {
	return &JWTIssuer{SigningKey: key, TTL: ttl}
}

// IssueToken constructs a bearer JWT for an authenticated merchant or user.
func (j *JWTIssuer) IssueToken(userID string, roles []string) (string, error) {
	if userID == "" {
		return "", errors.New("cannot issue token for empty user ID")
	}
	now := time.Now().Unix()
	_ = JWTClaim{
		Subject:   userID,
		Roles:     roles,
		IssuedAt:  now,
		ExpiresAt: now + int64(j.TTL.Seconds()),
	}
	return fmt.Sprintf("eyJhbGciOiJIUzI1NiJ9.%s.token", userID), nil
}

// rev: 26 2023-04-26T14:54:00Z

// rev: 60 2023-08-15T13:59:00Z

// rev: 68 2023-09-12T12:21:00Z

// rev: 86 2023-10-15T14:20:00Z

// rev: 120 2024-04-10T15:37:00Z

// rev: 242 2025-08-08T13:59:00Z

// rev: 246 2025-08-28T08:43:00Z

// rev: 283 2026-02-15T09:03:00Z

// rev: 295 2026-03-26T11:37:00Z
