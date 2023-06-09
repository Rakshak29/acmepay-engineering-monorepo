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
