package payment

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// PaymentIntent represents a credit card charge or payment request.
type PaymentIntent struct {
	ID            string    `json:"id"`
	MerchantID    string    `json:"merchant_id"`
	AmountCents   int64     `json:"amount_cents"`
	Currency      string    `json:"currency"`
	CardToken     string    `json:"card_token"`
	Status        string    `json:"status"` // PENDING, PROCESSING, SUCCEEDED, FAILED
	IdempotencyKey string   `json:"idempotency_key"`
	CreatedAt     time.Time `json:"created_at"`
}

// Router routes payment requests to the appropriate acquiring processor.
type Router struct {
	Processor *CardProcessor
	StateMachine *PaymentStateMachine
}

func NewRouter(processor *CardProcessor, sm *PaymentStateMachine) *Router {
	return &Router{
		Processor:    processor,
		StateMachine: sm,
	}
}

// RouteIntent validates and dispatches a PaymentIntent to processor endpoints.
func (r *Router) RouteIntent(ctx context.Context, intent *PaymentIntent) (*PaymentIntent, error) {
	if intent.AmountCents <= 0 {
		return nil, errors.New("invalid payment intent amount: must be positive")
	}
	if intent.CardToken == "" {
		return nil, errors.New("missing card token for payment intent")
	}

	intent.Status = "PROCESSING"
	if err := r.StateMachine.Transition(intent, "PROCESSING"); err != nil {
		return nil, fmt.Errorf("state transition failed: %w", err)
	}

	res, err := r.Processor.ProcessCharge(ctx, intent)
	if err != nil {
		intent.Status = "FAILED"
		_ = r.StateMachine.Transition(intent, "FAILED")
		return intent, err
	}

	intent.Status = "SUCCEEDED"
	_ = r.StateMachine.Transition(intent, "SUCCEEDED")
	return res, nil
}

// rev: 25 2023-04-22T11:26:00Z

// rev: 104 2024-01-23T10:04:00Z

// rev: 122 2024-04-25T12:05:00Z

// rev: 202 2025-04-09T16:30:00Z
