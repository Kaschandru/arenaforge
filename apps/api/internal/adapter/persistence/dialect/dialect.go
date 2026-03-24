package dialect

// Dialect abstracts database-specific SQL syntax.
// Each method returns a raw SQL string with positional placeholders.
// PostgreSQL uses $1,$2. MySQL/SQLite use ?. The dialect handles this.
type Dialect interface {
	Name() string
	Placeholder(index int) string
	SupportsRLS() bool
	UUIDType() string
	TimestampType() string
	JSONType() string

	// Tournament queries
	InsertTournament() string
	SelectTournamentByID() string
	UpdateTournament() string
	DeleteTournament() string

	// Game queries
	InsertGame() string
	SelectGameByID() string
	SelectGameBySlug() string
	SelectGamesByTenant() string
	SelectGamesCountByTenant() string
	UpdateGame() string
	DeleteGame() string
	SetGameActiveBuild() string

	// Game build queries
	InsertGameBuild() string
	SelectGameBuildByID() string
	SelectGameBuildsByGame() string
	UpdateGameBuildStatus() string

	// Player queries
	InsertPlayer() string
	SelectPlayerByID() string
	SelectPlayerByEmail() string
	UpdatePlayer() string
	UpdatePlayerRoles() string
	SelectPlayersByTenant() string

	// Tenant queries
	InsertTenant() string
	SelectTenantByID() string
	SelectTenantBySlug() string
	UpdateTenant() string
	SelectTenantBranding() string
	UpdateTenantBranding() string

	// Tenant API key queries
	InsertTenantAPIKey() string
	SelectTenantAPIKeys() string
	RevokeTenantAPIKey() string
}
