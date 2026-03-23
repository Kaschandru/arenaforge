package service

import "context"

// EventBus defines the contract for publishing domain events.
type EventBus interface {
	Publish(ctx context.Context, topic string, payload any) error
	Subscribe(topic string, handler func(payload any)) error
}
