package entity

import (
	"time"

	"github.com/google/uuid"
)

type GameStatus string

const (
	GameStatusDraft     GameStatus = "draft"
	GameStatusPublished GameStatus = "published"
	GameStatusArchived  GameStatus = "archived"
)

type BuildStatus string

const (
	BuildStatusUploading  BuildStatus = "uploading"
	BuildStatusProcessing BuildStatus = "processing"
	BuildStatusReady      BuildStatus = "ready"
	BuildStatusFailed     BuildStatus = "failed"
)

// ValidPlatformTags lists accepted platform tag values.
var ValidPlatformTags = map[string]bool{
	"threejs": true, "unity_webgl": true, "babylon": true,
	"godot": true, "playcanvas": true, "aframe": true,
	"webxr": true, "html5_2d": true,
}

// ValidGenreTags lists accepted genre tag values.
var ValidGenreTags = map[string]bool{
	"action": true, "puzzle": true, "strategy": true, "racing": true,
	"shooter": true, "sports": true, "rhythm": true, "casual": true,
	"arcade": true, "vr": true,
}

type Game struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	Title         string
	Slug          string
	Description   string
	Genre         []string
	PlatformTags  []string
	Status        GameStatus
	ThumbnailURL  string
	Screenshots   []string
	ActiveBuildID *uuid.UUID
	Settings      map[string]any
	CreatedBy     uuid.UUID
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type GameBuild struct {
	ID         uuid.UUID
	GameID     uuid.UUID
	Version    string
	BuildURL   string
	SizeBytes  int64
	Checksum   string
	EntryPoint string
	Status     BuildStatus
	UploadedAt time.Time
}