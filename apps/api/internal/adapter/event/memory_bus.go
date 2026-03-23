package event

import (
	"context"
	"sync"
)

// MemoryBus is an in-process event bus for development and testing.
type MemoryBus struct {
	mu       sync.RWMutex
	handlers map[string][]func(payload any)
}

func NewMemoryBus() *MemoryBus {
	return &MemoryBus{
		handlers: make(map[string][]func(payload any)),
	}
}

func (b *MemoryBus) Publish(_ context.Context, topic string, payload any) error {
	b.mu.RLock()
	handlers := b.handlers[topic]
	b.mu.RUnlock()

	for _, h := range handlers {
		go h(payload)
	}
	return nil
}

func (b *MemoryBus) Subscribe(topic string, handler func(payload any)) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], handler)
	return nil
}
