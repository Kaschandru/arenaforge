package tenant

import (
	"context"

	"github.com/google/uuid"
)

type contextKey struct{}

// WithTenant adds tenant ID to context.
func WithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, contextKey{}, tenantID)
}

// FromContext extracts tenant ID from context. Panics if missing.
func FromContext(ctx context.Context) uuid.UUID {
	id, ok := ctx.Value(contextKey{}).(uuid.UUID)
	if !ok {
		panic("tenant ID not found in context — tenant middleware missing?")
	}
	return id
}

// FromContextSafe extracts tenant ID, returning false if missing.
func FromContextSafe(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(contextKey{}).(uuid.UUID)
	return id, ok
}
