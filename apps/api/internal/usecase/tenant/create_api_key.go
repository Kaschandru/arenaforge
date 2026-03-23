package tenant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type CreateAPIKeyInput struct {
	Name string `json:"name"`
}

type CreateAPIKeyOutput struct {
	Key    *entity.TenantAPIKey `json:"key"`
	RawKey string               `json:"raw_key"` // shown once; not stored
}

type CreateAPIKeyUseCase struct {
	tenantRepo portrepo.TenantRepository
}

func NewCreateAPIKeyUseCase(tenantRepo portrepo.TenantRepository) *CreateAPIKeyUseCase {
	return &CreateAPIKeyUseCase{tenantRepo: tenantRepo}
}

func (uc *CreateAPIKeyUseCase) Execute(ctx context.Context, input CreateAPIKeyInput) (*CreateAPIKeyOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("create_api_key: tenant ID missing from context")
	}
	if input.Name == "" {
		return nil, fmt.Errorf("key name is required")
	}

	// Generate a 32-byte random key and hex-encode it (64 char string)
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	rawKey := "af_" + hex.EncodeToString(raw)
	prefix := rawKey[:8]

	hash, err := bcrypt.GenerateFromPassword([]byte(rawKey), 12)
	if err != nil {
		return nil, fmt.Errorf("hash key: %w", err)
	}

	key := &entity.TenantAPIKey{
		ID:        uuid.New(),
		TenantID:  tenantID,
		Name:      input.Name,
		KeyPrefix: prefix,
		KeyHash:   string(hash),
		CreatedAt: time.Now().UTC(),
	}
	if err := uc.tenantRepo.CreateAPIKey(ctx, key); err != nil {
		return nil, fmt.Errorf("store api key: %w", err)
	}

	return &CreateAPIKeyOutput{Key: key, RawKey: rawKey}, nil
}
