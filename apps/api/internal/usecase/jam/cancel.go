package jam

import (
	"context"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CancelUseCase struct {
	jamRepo  repository.JamRepository
	eventBus portservice.EventBus
}

func NewCancelUseCase(jamRepo repository.JamRepository, eventBus portservice.EventBus) *CancelUseCase {
	return &CancelUseCase{jamRepo: jamRepo, eventBus: eventBus}
}

func (uc *CancelUseCase) Execute(ctx context.Context, jamID uuid.UUID) (*entity.Jam, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, jamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	if jam.Status == entity.JamStatusCancelled {
		return nil, ErrInvalidJamTransition
	}

	jam.Status = entity.JamStatusCancelled
	jam.UpdatedAt = time.Now()

	if err := uc.jamRepo.Update(ctx, jam); err != nil {
		return nil, fmt.Errorf("cancel jam: %w", err)
	}

	_ = uc.eventBus.Publish(ctx, "jam.cancelled", jam)

	return jam, nil
}
