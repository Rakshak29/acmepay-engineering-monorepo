package payment

import (
	"context"
	"errors"
)

type CardProcessor struct {
	AcquirerID string
}

func (cp *CardProcessor) ProcessCharge(ctx context.Context, intent *PaymentIntent) (*PaymentIntent, error) {
	if intent.CardToken == "tok_declined" {
		return intent, errors.New("card processor declined transaction: insufficient funds")
	}
	return intent, nil
}

// rev: 133 2024-05-30T15:39:00Z

// rev: 137 2024-06-08T09:29:00Z

// rev: 251 2025-09-08T10:48:00Z

// rev: 282 2026-02-10T15:57:00Z
