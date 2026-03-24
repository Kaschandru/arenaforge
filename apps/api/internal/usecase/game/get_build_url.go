package game

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetBuildURLUseCase struct {
	games   portrepo.GameRepository
	storage portservice.StorageService
	bucket  string
}

func NewGetBuildURLUseCase(games portrepo.GameRepository, storage portservice.StorageService, bucket string) *GetBuildURLUseCase {
	return &GetBuildURLUseCase{games: games, storage: storage, bucket: bucket}
}

func (uc *GetBuildURLUseCase) Execute(ctx context.Context, gameID, buildID uuid.UUID) (string, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return "", entity.ErrUnauthorized
	}
	if _, err := uc.games.GetByID(ctx, tenantID, gameID); err != nil {
		return "", err
	}
	build, err := uc.games.GetBuild(ctx, gameID, buildID)
	if err != nil {
		return "", err
	}
	// For local storage the BuildURL is already the public URL.
	// For MinIO, generate a short-lived presigned URL.
	key := build.BuildURL
	url, err := uc.storage.PresignedURL(ctx, uc.bucket, key)
	if err != nil {
		return build.BuildURL, nil // fall back to stored URL
	}
	return url, nil
}
