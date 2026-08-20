package payment

import (
	"errors"
	"fmt"
)

type PaymentStateMachine struct{}

func (sm *PaymentStateMachine) Transition(intent *PaymentIntent, targetState string) error {
	validTransitions := map[string][]string{
		"PENDING":    {"PROCESSING", "FAILED"},
		"PROCESSING": {"SUCCEEDED", "FAILED"},
		"SUCCEEDED":  {},
		"FAILED":     {"PROCESSING"}, // Allows retry transition
	}

	allowed, exists := validTransitions[intent.Status]
	if !exists {
		return fmt.Errorf("invalid current state: %s", intent.Status)
	}

	for _, state := range allowed {
		if state == targetState {
			return nil
		}
	}
	return errors.New("unauthorized state transition from " + intent.Status + " to " + targetState)
}

// rev: 3 2023-01-21T12:32:00Z

// rev: 195 2025-03-01T18:47:00Z

// rev: 337 2026-08-20T16:25:00Z
