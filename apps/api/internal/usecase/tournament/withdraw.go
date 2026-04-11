package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type WithdrawInput struct {
	TournamentID uuid.UUID
	PlayerID     uuid.UUID
}

type WithdrawUseCase struct {
	tournamentRepo   repository.TournamentRepository
	registrationRepo repository.TournamentRegistrationRepository
}

func NewWithdrawUseCase(
	tournamentRepo repository.TournamentRepository,
	registrationRepo repository.TournamentRegistrationRepository,
) *WithdrawUseCase {
	return &WithdrawUseCase{
		tournamentRepo:   tournamentRepo,
		registrationRepo: registrationRepo,
	}
}

func (uc *WithdrawUseCase) Execute(ctx context.Context, input WithdrawInput) error {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, input.TournamentID)
	if err != nil {
		return err
	}
	if t == nil {
		return entity.ErrTournamentNotFound
	}

	if !t.CanAcceptRegistration() {
		return entity.ErrTournamentNotOpen
	}

	return uc.registrationRepo.Delete(ctx, input.TournamentID, input.PlayerID)
}
