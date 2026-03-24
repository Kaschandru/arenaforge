package entity

import "errors"

var (
	ErrTournamentNotOpen       = errors.New("tournament is not open for registration")
	ErrTournamentNotInProgress = errors.New("tournament is not in progress")
	ErrTournamentFull          = errors.New("tournament has reached maximum players")
	ErrPlayerAlreadyRegistered = errors.New("player is already registered")
	ErrInvalidScore            = errors.New("invalid score submission")
	ErrTenantNotFound          = errors.New("tenant not found")
	ErrTenantSlugTaken         = errors.New("tenant slug already in use")
	ErrAPIKeyNotFound          = errors.New("api key not found")
	ErrGameNotFound            = errors.New("game not found")
	ErrGameSlugTaken           = errors.New("game slug already in use")
	ErrBuildNotFound           = errors.New("game build not found")
	ErrUnauthorized            = errors.New("unauthorized")
	ErrForbidden               = errors.New("forbidden")
	ErrPlayerNotFound          = errors.New("player not found")
	ErrEmailAlreadyExists      = errors.New("email already registered")
	ErrInvalidCredentials      = errors.New("invalid email or password")
	ErrInvalidRefreshToken     = errors.New("invalid or expired refresh token")
)
