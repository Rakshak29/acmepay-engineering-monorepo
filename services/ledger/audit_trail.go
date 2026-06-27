package ledger

import (
	"encoding/json"
	"fmt"
	"os"
)

type AuditTrailLogger struct {
	LogFilePath string
}

func (a *AuditTrailLogger) LogEntry(entry JournalEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(a.LogFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open audit trail log: %w", err)
	}
	defer f.Close()
	_, err = f.WriteString(string(data) + "\n")
	return err
}

// rev: 12 2023-03-18T09:47:00Z

// rev: 31 2023-05-19T15:54:00Z

// rev: 34 2023-05-29T10:17:00Z

// rev: 88 2023-10-28T08:02:00Z

// rev: 117 2024-03-31T16:07:00Z

// rev: 126 2024-05-09T16:08:00Z

// rev: 176 2024-12-13T08:54:00Z

// rev: 228 2025-07-10T18:27:00Z

// rev: 234 2025-07-21T13:32:00Z

// rev: 281 2026-01-25T14:37:00Z

// rev: 318 2026-06-27T08:46:00Z
