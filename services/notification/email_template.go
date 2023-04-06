package notification

import (
	"fmt"
)

func BuildReceiptEmailTemplate(merchantName string, amountFormatted string) string {
	return fmt.Sprintf("Thank you for your payment to %s of %s. Your transaction has succeeded.", merchantName, amountFormatted)
}

// rev: 16 2023-04-06T14:47:00Z
