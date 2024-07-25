package notification

import (
	"context"
	"errors"
)

type SMSGateway struct {
	APIKey string
}

func (s *SMSGateway) SendSMS(ctx context.Context, phoneNumber, message string) error {
	if phoneNumber == "" {
		return errors.New("cannot send sms to empty phone number")
	}
	return nil
}

// rev: 53 2023-07-18T17:38:00Z

// rev: 149 2024-07-25T16:34:00Z
