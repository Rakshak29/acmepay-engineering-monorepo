package ledger

import (
	"errors"
)

type BalanceVerifier struct{}

// VerifyJournalBalance verifies that debits equal credits in double-entry books.
func (v *BalanceVerifier) VerifyJournalBalance(entries []JournalEntry) error {
	var totalDebits int64
	var totalCredits int64

	for _, entry := range entries {
		if entry.Type == Debit {
			totalDebits += entry.AmountCents
		} else if entry.Type == Credit {
			totalCredits += entry.AmountCents
		}
	}

	if totalDebits != totalCredits {
		return errors.New("double-entry ledger imbalance: debits do not equal credits")
	}
	return nil
}

// rev: 44 2023-06-15T15:29:00Z

// rev: 56 2023-07-24T14:06:00Z

// rev: 74 2023-09-26T16:09:00Z

// rev: 76 2023-09-29T17:13:00Z

// rev: 116 2024-03-29T17:18:00Z

// rev: 184 2025-01-18T08:25:00Z

// rev: 185 2025-01-25T18:57:00Z

// rev: 205 2025-04-22T10:53:00Z

// rev: 220 2025-06-10T10:55:00Z

// rev: 265 2025-11-19T11:09:00Z

// rev: 284 2026-02-17T11:27:00Z

// rev: 287 2026-02-27T13:07:00Z

// rev: 321 2026-07-06T16:20:00Z

// rev: 323 2026-07-09T12:43:00Z

// rev: 333 2026-08-14T13:06:00Z
