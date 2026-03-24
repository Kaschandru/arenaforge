package game

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type UploadBuildInput struct {
	GameID  uuid.UUID
	Version string
	Data    []byte // raw zip content
}

type UploadBuildOutput struct {
	Build *entity.GameBuild
}

type UploadBuildUseCase struct {
	games   portrepo.GameRepository
	storage portservice.StorageService
	bucket  string
}

func NewUploadBuildUseCase(games portrepo.GameRepository, storage portservice.StorageService, bucket string) *UploadBuildUseCase {
	return &UploadBuildUseCase{games: games, storage: storage, bucket: bucket}
}

func (uc *UploadBuildUseCase) Execute(ctx context.Context, in UploadBuildInput) (UploadBuildOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return UploadBuildOutput{}, entity.ErrUnauthorized
	}

	game, err := uc.games.GetByID(ctx, tenantID, in.GameID)
	if err != nil {
		return UploadBuildOutput{}, err
	}

	// Validate zip: must contain index.html at root or one directory level deep.
	if err := validateBuildZip(in.Data); err != nil {
		return UploadBuildOutput{}, fmt.Errorf("%w: %s", entity.ErrInvalidScore, err.Error())
	}

	// Compute SHA-256 checksum.
	sum := sha256.Sum256(in.Data)
	checksum := fmt.Sprintf("%x", sum)

	buildID := uuid.New()
	key := fmt.Sprintf("%s/%s/%s/build.zip", tenantID, game.ID, buildID)

	buildURL, err := uc.storage.Upload(ctx, uc.bucket, key, bytes.NewReader(in.Data), int64(len(in.Data)))
	if err != nil {
		return UploadBuildOutput{}, fmt.Errorf("upload build: %w", err)
	}

	build := &entity.GameBuild{
		ID:         buildID,
		GameID:     game.ID,
		Version:    in.Version,
		BuildURL:   buildURL,
		SizeBytes:  int64(len(in.Data)),
		Checksum:   checksum,
		EntryPoint: "index.html",
		Status:     entity.BuildStatusReady,
		UploadedAt: time.Now().UTC(),
	}

	if err := uc.games.CreateBuild(ctx, build); err != nil {
		return UploadBuildOutput{}, err
	}
	return UploadBuildOutput{Build: build}, nil
}

// validateBuildZip checks that the zip contains an index.html at root or one level deep.
func validateBuildZip(data []byte) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("invalid zip: %w", err)
	}
	for _, f := range r.File {
		name := strings.ToLower(f.Name)
		// root level: "index.html"
		if name == "index.html" {
			return nil
		}
		// one directory deep: "subdir/index.html"
		parts := strings.SplitN(name, "/", 2)
		if len(parts) == 2 && parts[1] == "index.html" {
			return nil
		}
	}
	return io.EOF // sentinel — caller wraps with meaningful message
}
