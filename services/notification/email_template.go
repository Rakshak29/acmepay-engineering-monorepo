package notification

import (
	"fmt"
)

func BuildReceiptEmailTemplate(merchantName string, amountFormatted string) string {
	return fmt.Sprintf("Thank you for your payment to %s of %s. Your transaction has succeeded.", merchantName, amountFormatted)
}

// rev: 16 2023-04-06T14:47:00Z

// rev: 41 2023-06-09T18:14:00Z

// rev: 154 2024-07-30T17:03:00Z

// rev: 199 2025-03-18T14:49:00Z
