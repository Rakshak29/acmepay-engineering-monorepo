package payment

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxJitter  time.Duration
}

type RetryEngine struct {
	Config RetryConfig
}

func NewRetryEngine(config RetryConfig) *RetryEngine {
	return &RetryEngine{Config: config}
}

// ExecuteWithRetry executes a payment operation with exponential backoff and jitter.
func (e *RetryEngine) ExecuteWithRetry(ctx context.Context, op func() error) error {
	var err error
	for attempt := 0; attempt < e.Config.MaxRetries; attempt++ {
		err = op()
		if err == nil {
			return nil
		}

		backoff := e.Config.BaseDelay * (1 << attempt)
		jitter := time.Duration(rand.Int63n(int64(e.Config.MaxJitter)))
		sleepTime := backoff + jitter

		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled during payment retry: %w", ctx.Err())
		case <-time.After(sleepTime):
		}
	}
	return fmt.Errorf("payment retry max attempts (%d) reached: %w", e.Config.MaxRetries, err)
}

// rev: 18 2023-04-09T15:58:00Z

// rev: 21 2023-04-14T18:24:00Z

// rev: 67 2023-09-08T12:11:00Z

// rev: 96 2023-12-04T15:53:00Z

// rev: 174 2024-12-11T12:09:00Z

// rev: 198 2025-03-16T12:16:00Z

// rev: 207 2025-04-25T16:53:00Z

// rev: 245 2025-08-17T15:02:00Z

// rev: 273 2025-12-23T16:39:00Z

// rev: 275 2026-01-02T08:42:00Z

// rev: 328 2026-07-30T18:21:00Z
