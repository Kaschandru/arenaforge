package service

import "context"

// NotificationService defines the contract for sending notifications.
type NotificationService interface {
	SendEmail(ctx context.Context, to, subject, body string) error
}
