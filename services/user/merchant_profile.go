package user

import (
	"time"
)

type MerchantProfile struct {
	ID          string    `json:"id"`
	BusinessName string   `json:"business_name"`
	Email       string    `json:"email"`
	KYCStatus   string    `json:"kyc_status"` // PENDING, APPROVED, REJECTED
	CreatedAt   time.Time `json:"created_at"`
}

// rev: 40 2023-06-09T18:03:00Z

// rev: 97 2023-12-08T08:09:00Z

// rev: 134 2024-06-02T12:35:00Z

// rev: 146 2024-07-12T10:04:00Z

// rev: 231 2025-07-16T17:45:00Z

// rev: 254 2025-09-20T16:24:00Z

// rev: 304 2026-04-25T15:32:00Z

// rev: 327 2026-07-26T17:49:00Z
