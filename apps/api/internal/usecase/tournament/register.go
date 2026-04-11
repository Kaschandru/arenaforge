package tournament

import (
	"context"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type RegisterInput struct {
	TournamentID uuid.UUID
	PlayerID     uuid.UUID
}

type RegisterOutput struct {
	Registration *entity.TournamentRegistration
}

type RegisterUseCase struct {
	tournamentRepo   repository.TournamentRepository
	registrationRepo repository.TournamentRegistrationRepository
}

func NewRegisterUseCase(
	tournamentRepo repository.TournamentRepository,
	registrationRepo repository.TournamentRegistrationRepository,
) *RegisterUseCase {
	return &RegisterUseCase{
		tournamentRepo:   tournamentRepo,
		registrationRepo: registrationRepo,
	}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, input.TournamentID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	if !t.CanAcceptRegistration() {
		return nil, entity.ErrTournamentNotOpen
	}

	// Check if already registered
	existing, err := uc.registrationRepo.GetByTournamentAndPlayer(ctx, input.TournamentID, input.PlayerID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, entity.ErrPlayerAlreadyRegistered
	}

	// Check capacity
	count, err := uc.tournamentRepo.CountRegistrations(ctx, input.TournamentID)
	if err != nil {
		return nil, err
	}
	if count >= t.MaxPlayers {
		return nil, entity.ErrTournamentFull
	}

	reg := &entity.TournamentRegistration{
		ID:           uuid.New(),
		TournamentID: input.TournamentID,
		PlayerID:     input.PlayerID,
		Status:       "registered",
		RegisteredAt: time.Now(),
	}

	if err := uc.registrationRepo.Create(ctx, reg); err != nil {
		return nil, err
	}

	return &RegisterOutput{Registration: reg}, nil
}
