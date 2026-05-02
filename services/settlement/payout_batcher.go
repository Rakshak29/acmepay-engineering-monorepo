package settlement

import (
	"fmt"
	"time"
)

type PayoutBatch struct {
	ID        string    `json:"id"`
	MerchantID string   `json:"merchant_id"`
	Amount    int64     `json:"amount"`
	Scheduled time.Time `json:"scheduled"`
}

type PayoutBatcher struct{}

func (b *PayoutBatcher) CreatePayoutBatch(merchantID string, amount int64) PayoutBatch {
	return PayoutBatch{
		ID:         fmt.Sprintf("po_%d", time.Now().UnixNano()),
		MerchantID: merchantID,
		Amount:     amount,
		Scheduled:  time.Now().UTC().Add(24 * time.Hour),
	}
}

// rev: 181 2024-12-26T16:27:00Z

// rev: 210 2025-04-28T13:34:00Z

// rev: 271 2025-12-10T14:58:00Z

// rev: 307 2026-05-02T10:49:00Z
