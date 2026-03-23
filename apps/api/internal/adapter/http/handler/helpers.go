package handler

import (
	"fmt"

	"github.com/google/uuid"
)

// parseUUID parses a UUID string and returns a descriptive error on failure.
func parseUUID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid UUID %q", s)
	}
	return id, nil
}
