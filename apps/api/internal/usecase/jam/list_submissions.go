package jam

import (
	"context"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type ListSubmissionsUseCase struct {
	jamRepo repository.JamRepository
}

func NewListSubmissionsUseCase(jamRepo repository.JamRepository) *ListSubmissionsUseCase {
	return &ListSubmissionsUseCase{jamRepo: jamRepo}
}

func (uc *ListSubmissionsUseCase) Execute(ctx context.Context, jamID uuid.UUID) ([]*entity.JamSubmission, error) {
	tenantID := tenant.FromContext(ctx)

	// Verify jam exists and belongs to tenant
	jam, err := uc.jamRepo.GetByID(ctx, tenantID, jamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	subs, err := uc.jamRepo.ListSubmissions(ctx, jamID)
	if err != nil {
		return nil, fmt.Errorf("list submissions: %w", err)
	}

	return subs, nil
}
