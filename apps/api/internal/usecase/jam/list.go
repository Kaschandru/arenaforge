package jam

import (
	"context"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ListOutput struct {
	Result *pagination.Result[entity.Jam] `json:"result"`
}

type ListUseCase struct {
	jamRepo repository.JamRepository
}

func NewListUseCase(jamRepo repository.JamRepository) *ListUseCase {
	return &ListUseCase{jamRepo: jamRepo}
}

func (uc *ListUseCase) Execute(ctx context.Context, page pagination.Params) (*ListOutput, error) {
	tenantID := tenant.FromContext(ctx)

	result, err := uc.jamRepo.List(ctx, tenantID, page)
	if err != nil {
		return nil, fmt.Errorf("list jams: %w", err)
	}

	return &ListOutput{Result: result}, nil
}
