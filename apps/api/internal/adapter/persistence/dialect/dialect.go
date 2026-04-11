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
	SelectTournamentBySlug() string
	SelectTournamentsByTenant() string
	SelectTournamentsCountByTenant() string

	// Tournament registration queries
	InsertRegistration() string
	SelectRegistrationByTournamentAndPlayer() string
	SelectRegistrationsByTournament() string
	DeleteRegistration() string
	UpdateRegistrationSeed() string
	CountRegistrations() string

	// Match queries
	InsertMatch() string
	SelectMatchByID() string
	SelectMatchesByTournament() string
	UpdateMatch() string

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
	UpdatePlayerProfile() string

	// Team queries
	InsertTeam() string
	SelectTeamByID() string
	SelectTeamsByTenant() string
	UpdateTeam() string
	InsertTeamMember() string
	DeleteTeamMember() string
	SelectTeamMembers() string

	// Leaderboard queries
	UpsertLeaderboard() string
	SelectLeaderboardByGame() string
	SelectLeaderboardPlayerRank() string
	SelectLeaderboardByTournament() string
	SelectLeaderboardPlayerRankByTournament() string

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

	// Jam queries
	InsertJam() string
	SelectJamByID() string
	SelectJamsByTenant() string
	SelectJamsCountByTenant() string
	UpdateJam() string
	DeleteJam() string
	InsertJamSubmission() string
	SelectJamSubmission() string
	SelectJamSubmissions() string
	InsertJamVote() string
	SelectJamVoteByVoterAndSubmission() string
	SelectJamVotesBySubmission() string
	UpsertJamResult() string
	SelectJamResults() string

	// Transaction queries
	InsertTransaction() string
	SelectTransactionByID() string
	SelectTransactionByGatewayRef() string
	SelectTransactionsByTenant() string
	UpdateTransactionStatus() string
}
