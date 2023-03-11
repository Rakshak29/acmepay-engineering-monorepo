package settlement

import (
	"errors"
)

type BankReconciliationEngine struct{}

func (r *BankReconciliationEngine) ReconcileBankStatements(internalTotal, bankTotal int64) error {
	if internalTotal != bankTotal {
		return errors.New("bank settlement imbalance: internal clearing total does not match bank deposit statement")
	}
	return nil
}

// rev: 10 2023-03-11T14:37:00Z
