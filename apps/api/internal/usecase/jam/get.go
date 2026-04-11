package jam

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type GetUseCase struct {
	jamRepo repository.JamRepository
}

func NewGetUseCase(jamRepo repository.JamRepository) *GetUseCase {
	return &GetUseCase{jamRepo: jamRepo}
}

func (uc *GetUseCase) Execute(ctx context.Context, id uuid.UUID) (*entity.Jam, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	return jam, nil
}
