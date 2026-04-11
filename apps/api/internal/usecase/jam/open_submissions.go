package jam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

var ErrInvalidJamTransition = errors.New("invalid jam status transition")

type OpenSubmissionsUseCase struct {
	jamRepo  repository.JamRepository
	eventBus portservice.EventBus
}

func NewOpenSubmissionsUseCase(jamRepo repository.JamRepository, eventBus portservice.EventBus) *OpenSubmissionsUseCase {
	return &OpenSubmissionsUseCase{jamRepo: jamRepo, eventBus: eventBus}
}

func (uc *OpenSubmissionsUseCase) Execute(ctx context.Context, jamID uuid.UUID) (*entity.Jam, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, jamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	if jam.Status != entity.JamStatusDraft {
		return nil, ErrInvalidJamTransition
	}

	jam.Status = entity.JamStatusSubmissionsOpen
	jam.UpdatedAt = time.Now()

	if err := uc.jamRepo.Update(ctx, jam); err != nil {
		return nil, fmt.Errorf("update jam status: %w", err)
	}

	_ = uc.eventBus.Publish(ctx, "jam.submissions_opened", jam)

	return jam, nil
}
