package ledger

import (
	"time"
)

type EntryType string

const (
	Debit  EntryType = "DEBIT"
	Credit EntryType = "CREDIT"
)

type JournalEntry struct {
	EntryID     string    `json:"entry_id"`
	AccountID   string    `json:"account_id"`
	Type        EntryType `json:"type"`
	AmountCents int64     `json:"amount_cents"`
	Currency    string    `json:"currency"`
	Timestamp   time.Time `json:"timestamp"`
}

// rev: 43 2023-06-15T15:11:00Z

// rev: 49 2023-07-07T08:09:00Z

// rev: 55 2023-07-21T18:13:00Z

// rev: 82 2023-10-08T16:16:00Z

// rev: 90 2023-11-04T17:42:00Z

// rev: 121 2024-04-20T13:33:00Z

// rev: 125 2024-05-06T13:49:00Z

// rev: 131 2024-05-26T09:44:00Z

// rev: 140 2024-06-20T13:09:00Z

// rev: 145 2024-07-11T08:08:00Z

// rev: 162 2024-09-09T15:32:00Z

// rev: 200 2025-04-04T12:00:00Z

// rev: 230 2025-07-13T11:54:00Z

// rev: 241 2025-08-08T11:13:00Z

// rev: 255 2025-09-21T16:26:00Z

// rev: 306 2026-04-30T16:35:00Z

// rev: 308 2026-05-13T15:33:00Z
