package dialect

type MySQLDialect struct{}

func NewMySQL() *MySQLDialect { return &MySQLDialect{} }

func (d *MySQLDialect) Name() string            { return "mysql" }
func (d *MySQLDialect) Placeholder(_ int) string { return "?" }
func (d *MySQLDialect) SupportsRLS() bool        { return false }
func (d *MySQLDialect) UUIDType() string         { return "CHAR(36)" }
func (d *MySQLDialect) TimestampType() string    { return "DATETIME(6)" }
func (d *MySQLDialect) JSONType() string         { return "JSON" }

func (d *MySQLDialect) InsertTournament() string {
	return `INSERT INTO tournaments
		(id, tenant_id, game_id, name, description, status, bracket_type,
		 max_players, entry_fee, prize_pool, start_at, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectTournamentByID() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) UpdateTournament() string {
	return `UPDATE tournaments SET name=?, description=?, status=?,
		bracket_type=?, max_players=?, entry_fee=?, prize_pool=?,
		start_at=?, updated_at=?
		WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) DeleteTournament() string {
	return `DELETE FROM tournaments WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectTournamentBySlug() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? AND slug = ?`
}

func (d *MySQLDialect) SelectTournamentsByTenant() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *MySQLDialect) SelectTournamentsCountByTenant() string {
	return `SELECT COUNT(*) FROM tournaments WHERE tenant_id = ?`
}

func (d *MySQLDialect) InsertRegistration() string {
	return `INSERT INTO tournament_registrations (id, tournament_id, player_id, status, seed, registered_at) VALUES (?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectRegistrationByTournamentAndPlayer() string {
	return `SELECT * FROM tournament_registrations WHERE tournament_id = ? AND player_id = ?`
}

func (d *MySQLDialect) SelectRegistrationsByTournament() string {
	return `SELECT * FROM tournament_registrations WHERE tournament_id = ? ORDER BY seed ASC, registered_at ASC`
}

func (d *MySQLDialect) DeleteRegistration() string {
	return `DELETE FROM tournament_registrations WHERE tournament_id = ? AND player_id = ?`
}

func (d *MySQLDialect) UpdateRegistrationSeed() string {
	return `UPDATE tournament_registrations SET seed = ? WHERE id = ?`
}

func (d *MySQLDialect) CountRegistrations() string {
	return `SELECT COUNT(*) FROM tournament_registrations WHERE tournament_id = ?`
}

func (d *MySQLDialect) InsertMatch() string {
	return `INSERT INTO matches (id, tenant_id, tournament_id, round, position, bracket_side, player1_id, player2_id, status, next_match_id, metadata, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectMatchByID() string {
	return `SELECT * FROM matches WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectMatchesByTournament() string {
	return `SELECT * FROM matches WHERE tenant_id = ? AND tournament_id = ? ORDER BY round, position`
}

func (d *MySQLDialect) UpdateMatch() string {
	return `UPDATE matches SET player1_id=?, player2_id=?, winner_id=?, score1=?, score2=?, status=?, started_at=?, completed_at=?, metadata=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) InsertGame() string {
	return `INSERT INTO games
		(id, tenant_id, title, slug, description, genre, platform_tags, status,
		 thumbnail_url, screenshots, settings, created_by, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectGameBySlug() string {
	return `SELECT * FROM games WHERE tenant_id = ? AND slug = ?`
}

func (d *MySQLDialect) SelectGamesByTenant() string {
	return `SELECT * FROM games WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *MySQLDialect) SelectGamesCountByTenant() string {
	return `SELECT COUNT(*) FROM games WHERE tenant_id = ?`
}

func (d *MySQLDialect) UpdateGame() string {
	return `UPDATE games SET title=?, slug=?, description=?, genre=?, platform_tags=?,
		status=?, thumbnail_url=?, screenshots=?, settings=?, updated_at=?
		WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) DeleteGame() string {
	return `DELETE FROM games WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SetGameActiveBuild() string {
	return `UPDATE games SET active_build_id=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) InsertGameBuild() string {
	return `INSERT INTO game_builds
		(id, game_id, version, build_url, size_bytes, checksum, entry_point, status, uploaded_at)
		VALUES (?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectGameBuildByID() string {
	return `SELECT * FROM game_builds WHERE game_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectGameBuildsByGame() string {
	return `SELECT * FROM game_builds WHERE game_id = ? ORDER BY uploaded_at DESC`
}

func (d *MySQLDialect) UpdateGameBuildStatus() string {
	return `UPDATE game_builds SET status = ? WHERE id = ?`
}

func (d *MySQLDialect) InsertPlayer() string {
	return `INSERT INTO players
		(id, tenant_id, email, username, password_hash, roles, avatar_url, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectPlayerByID() string {
	return `SELECT * FROM players WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectPlayerByEmail() string {
	return `SELECT * FROM players WHERE tenant_id = ? AND email = ?`
}

func (d *MySQLDialect) UpdatePlayer() string {
	return `UPDATE players SET username=?, avatar_url=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) UpdatePlayerRoles() string {
	return `UPDATE players SET roles=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) SelectPlayersByTenant() string {
	return `SELECT * FROM players WHERE tenant_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

// Team queries

func (d *MySQLDialect) InsertTeam() string {
	return `INSERT INTO teams (id, tenant_id, name, slug, logo_url, captain_id, game_id, max_members, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectTeamByID() string {
	return `SELECT * FROM teams WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectTeamsByTenant() string {
	return `SELECT * FROM teams WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *MySQLDialect) UpdateTeam() string {
	return `UPDATE teams SET name=?, slug=?, logo_url=?, max_members=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) InsertTeamMember() string {
	return `INSERT INTO team_members (team_id, player_id, role, joined_at) VALUES (?,?,?,?)`
}

func (d *MySQLDialect) DeleteTeamMember() string {
	return `DELETE FROM team_members WHERE team_id = ? AND player_id = ?`
}

func (d *MySQLDialect) SelectTeamMembers() string {
	return `SELECT * FROM team_members WHERE team_id = ? ORDER BY joined_at ASC`
}

// Player profile

func (d *MySQLDialect) UpdatePlayerProfile() string {
	return `UPDATE players SET display_name=?, bio=?, avatar_url=?, updated_at=? WHERE tenant_id=? AND id=?`
}

// Leaderboard queries

func (d *MySQLDialect) UpsertLeaderboard() string {
	return `INSERT INTO leaderboard_entries (id, tenant_id, game_id, player_id, score, rank, updated_at) VALUES (?,?,?,?,?,?,?)
            ON DUPLICATE KEY UPDATE score=VALUES(score), rank=VALUES(rank), updated_at=VALUES(updated_at)`
}

func (d *MySQLDialect) SelectLeaderboardByGame() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = ? AND game_id = ? ORDER BY score DESC LIMIT ?`
}

func (d *MySQLDialect) SelectLeaderboardPlayerRank() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = ? AND game_id = ? AND player_id = ?`
}

func (d *MySQLDialect) SelectLeaderboardByTournament() string {
	return `SELECT le.* FROM leaderboard_entries le WHERE le.tenant_id = ? AND le.game_id = ? ORDER BY le.score DESC LIMIT ?`
}

func (d *MySQLDialect) SelectLeaderboardPlayerRankByTournament() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = ? AND game_id = ? AND player_id = ?`
}

func (d *MySQLDialect) InsertTenant() string {
	return `INSERT INTO tenants (id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectTenantByID() string {
	return `SELECT id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at FROM tenants WHERE id=?`
}

func (d *MySQLDialect) SelectTenantBySlug() string {
	return `SELECT id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at FROM tenants WHERE slug=?`
}

func (d *MySQLDialect) UpdateTenant() string {
	return `UPDATE tenants SET name=?, slug=?, domain=?, updated_at=? WHERE id=?`
}

func (d *MySQLDialect) SelectTenantBranding() string {
	return `SELECT branding FROM tenants WHERE id=?`
}

func (d *MySQLDialect) UpdateTenantBranding() string {
	return `UPDATE tenants SET branding=?, updated_at=? WHERE id=?`
}

func (d *MySQLDialect) InsertTenantAPIKey() string {
	return `INSERT INTO tenant_api_keys (id, tenant_id, name, key_prefix, key_hash, created_at) VALUES (?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectTenantAPIKeys() string {
	return `SELECT id, tenant_id, name, key_prefix, key_hash, created_at, revoked_at FROM tenant_api_keys WHERE tenant_id=? AND revoked_at IS NULL ORDER BY created_at DESC`
}

func (d *MySQLDialect) RevokeTenantAPIKey() string {
	return `UPDATE tenant_api_keys SET revoked_at=? WHERE id=? AND tenant_id=?`
}

// ── Jam queries (extended) ──────────────────────────────────────────────────

func (d *MySQLDialect) InsertJam() string {
	return `INSERT INTO jams
		(id, tenant_id, name, slug, theme, description, rules, status,
		 submission_start, submission_end, voting_start, voting_end,
		 max_submissions, created_by, start_at, end_at, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectJamByID() string {
	return `SELECT * FROM jams WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectJamsByTenant() string {
	return `SELECT * FROM jams WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *MySQLDialect) SelectJamsCountByTenant() string {
	return `SELECT COUNT(*) FROM jams WHERE tenant_id = ?`
}

func (d *MySQLDialect) UpdateJam() string {
	return `UPDATE jams SET name=?, slug=?, theme=?, description=?, rules=?, status=?,
		submission_start=?, submission_end=?, voting_start=?, voting_end=?,
		max_submissions=?, start_at=?, end_at=?, updated_at=?
		WHERE tenant_id=? AND id=?`
}

func (d *MySQLDialect) DeleteJam() string {
	return `DELETE FROM jams WHERE tenant_id = ? AND id = ?`
}

// ── Jam submission queries ──────────────────────────────────────────────────

func (d *MySQLDialect) InsertJamSubmission() string {
	return `INSERT INTO jam_submissions (id, jam_id, game_id, developer_id, title, description, submitted_at) VALUES (?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectJamSubmission() string {
	return `SELECT * FROM jam_submissions WHERE id = ?`
}

func (d *MySQLDialect) SelectJamSubmissions() string {
	return `SELECT * FROM jam_submissions WHERE jam_id = ? ORDER BY submitted_at ASC`
}

// ── Jam vote queries ────────────────────────────────────────────────────────

func (d *MySQLDialect) InsertJamVote() string {
	return `INSERT INTO jam_votes (id, submission_id, voter_id, overall, fun, creativity, technical, theme_fit, comment, voted_at) VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectJamVoteByVoterAndSubmission() string {
	return `SELECT * FROM jam_votes WHERE submission_id = ? AND voter_id = ?`
}

func (d *MySQLDialect) SelectJamVotesBySubmission() string {
	return `SELECT * FROM jam_votes WHERE submission_id = ? ORDER BY voted_at ASC`
}

// ── Jam result queries ──────────────────────────────────────────────────────

func (d *MySQLDialect) UpsertJamResult() string {
	return `INSERT INTO jam_results (submission_id, rank, bayesian_score, vote_count, avg_overall, avg_fun, avg_creativity, avg_technical, avg_theme_fit)
		VALUES (?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			rank=VALUES(rank), bayesian_score=VALUES(bayesian_score),
			vote_count=VALUES(vote_count), avg_overall=VALUES(avg_overall),
			avg_fun=VALUES(avg_fun), avg_creativity=VALUES(avg_creativity),
			avg_technical=VALUES(avg_technical), avg_theme_fit=VALUES(avg_theme_fit)`
}

func (d *MySQLDialect) SelectJamResults() string {
	return `SELECT jr.* FROM jam_results jr
		JOIN jam_submissions js ON js.id = jr.submission_id
		WHERE js.jam_id = ?
		ORDER BY jr.rank ASC`
}

// ── Transaction queries ─────────────────────────────────────────────────────

func (d *MySQLDialect) InsertTransaction() string {
	return `INSERT INTO transactions
		(id, tenant_id, type, amount, currency, status, gateway, gateway_ref, gateway_payload, player_id, tournament_id, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectTransactionByID() string {
	return `SELECT * FROM transactions WHERE tenant_id = ? AND id = ?`
}

func (d *MySQLDialect) SelectTransactionsByTenant() string {
	return `SELECT * FROM transactions WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *MySQLDialect) SelectTransactionByGatewayRef() string {
	return `SELECT * FROM transactions WHERE gateway_ref = ?`
}

func (d *MySQLDialect) UpdateTransactionStatus() string {
	return `UPDATE transactions SET status = ?, updated_at = ? WHERE id = ?`
}
