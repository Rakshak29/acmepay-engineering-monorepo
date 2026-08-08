package ledger

import (
	"context"
	"fmt"
	"time"
)

type DoubleEntryEngine struct {
	Verifier *BalanceVerifier
}

func (d *DoubleEntryEngine) PostTransaction(ctx context.Context, debitAccount, creditAccount string, amount int64) ([]JournalEntry, error) {
	now := time.Now().UTC()
	entries := []JournalEntry{
		{EntryID: fmt.Sprintf("j_%d_d", now.UnixNano()), AccountID: debitAccount, Type: Debit, AmountCents: amount, Timestamp: now},
		{EntryID: fmt.Sprintf("j_%d_c", now.UnixNano()), AccountID: creditAccount, Type: Credit, AmountCents: amount, Timestamp: now},
	}

	if err := d.Verifier.VerifyJournalBalance(entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// rev: 7 2023-02-14T13:50:00Z

// rev: 42 2023-06-14T14:32:00Z

// rev: 62 2023-08-23T14:08:00Z

// rev: 73 2023-09-25T15:23:00Z

// rev: 109 2024-03-01T10:50:00Z

// rev: 130 2024-05-13T15:01:00Z

// rev: 152 2024-07-27T12:58:00Z

// rev: 177 2024-12-13T10:23:00Z

// rev: 180 2024-12-26T09:35:00Z

// rev: 194 2025-03-01T13:13:00Z

// rev: 197 2025-03-04T15:00:00Z

// rev: 216 2025-05-30T08:18:00Z

// rev: 229 2025-07-11T09:57:00Z

// rev: 238 2025-07-31T14:26:00Z

// rev: 260 2025-10-24T17:56:00Z

// rev: 319 2026-06-28T14:17:00Z

// rev: 324 2026-07-11T17:43:00Z

// rev: 332 2026-08-08T15:58:00Z
