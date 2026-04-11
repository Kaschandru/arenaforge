package handler

import (
	"fmt"
	"time"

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

// parseTime parses an RFC3339 time string.
func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid time %q: expected RFC3339 format", s)
	}
	return t, nil
}
