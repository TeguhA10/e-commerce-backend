package entity

import "time"

type NotificationDelivery struct {
	ID string

	NotificationID string

	Channel   string
	Recipient string

	Status string

	Provider *string

	ProviderMessageID *string

	ErrorMessage *string

	RetryCount int

	SentAt      *time.Time
	DeliveredAt *time.Time
	FailedAt    *time.Time

	CreatedAt time.Time
}
