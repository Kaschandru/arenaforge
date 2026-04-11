package jam

import (
	"context"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type GetResultsUseCase struct {
	jamRepo repository.JamRepository
}

func NewGetResultsUseCase(jamRepo repository.JamRepository) *GetResultsUseCase {
	return &GetResultsUseCase{jamRepo: jamRepo}
}

func (uc *GetResultsUseCase) Execute(ctx context.Context, jamID uuid.UUID) ([]*entity.JamResult, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, jamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	results, err := uc.jamRepo.ListResults(ctx, jamID)
	if err != nil {
		return nil, fmt.Errorf("list results: %w", err)
	}

	return results, nil
}
