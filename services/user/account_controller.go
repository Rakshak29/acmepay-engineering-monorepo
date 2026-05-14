package user

import (
	"encoding/json"
	"net/http"
	"time"
)

type AccountController struct {
	Verifier *KYCVerifier
}

func (c *AccountController) RegisterMerchant(w http.ResponseWriter, r *http.Request) {
	profile := MerchantProfile{
		ID:           "mch_101",
		BusinessName: "Acme Store",
		KYCStatus:    "APPROVED",
		CreatedAt:    time.Now().UTC(),
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(profile)
}

// rev: 32 2023-05-26T13:01:00Z

// rev: 48 2023-07-03T14:05:00Z

// rev: 64 2023-08-26T11:12:00Z

// rev: 178 2024-12-16T16:22:00Z

// rev: 188 2025-02-06T14:56:00Z

// rev: 217 2025-05-30T11:59:00Z

// rev: 232 2025-07-18T08:46:00Z

// rev: 253 2025-09-13T08:23:00Z

// rev: 309 2026-05-14T13:32:00Z
