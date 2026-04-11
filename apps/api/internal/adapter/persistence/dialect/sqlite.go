package dialect

type SQLiteDialect struct{}

func NewSQLite() *SQLiteDialect { return &SQLiteDialect{} }

func (d *SQLiteDialect) Name() string            { return "sqlite" }
func (d *SQLiteDialect) Placeholder(_ int) string { return "?" }
func (d *SQLiteDialect) SupportsRLS() bool        { return false }
func (d *SQLiteDialect) UUIDType() string         { return "TEXT" }
func (d *SQLiteDialect) TimestampType() string    { return "DATETIME" }
func (d *SQLiteDialect) JSONType() string         { return "TEXT" }

func (d *SQLiteDialect) InsertTournament() string {
	return `INSERT INTO tournaments
		(id, tenant_id, game_id, name, description, status, bracket_type,
		 max_players, entry_fee, prize_pool, start_at, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectTournamentByID() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) UpdateTournament() string {
	return `UPDATE tournaments SET name=?, description=?, status=?,
		bracket_type=?, max_players=?, entry_fee=?, prize_pool=?,
		start_at=?, updated_at=?
		WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) DeleteTournament() string {
	return `DELETE FROM tournaments WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectTournamentBySlug() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? AND slug = ?`
}

func (d *SQLiteDialect) SelectTournamentsByTenant() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *SQLiteDialect) SelectTournamentsCountByTenant() string {
	return `SELECT COUNT(*) FROM tournaments WHERE tenant_id = ?`
}

func (d *SQLiteDialect) InsertRegistration() string {
	return `INSERT INTO tournament_registrations (id, tournament_id, player_id, status, seed, registered_at) VALUES (?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectRegistrationByTournamentAndPlayer() string {
	return `SELECT * FROM tournament_registrations WHERE tournament_id = ? AND player_id = ?`
}

func (d *SQLiteDialect) SelectRegistrationsByTournament() string {
	return `SELECT * FROM tournament_registrations WHERE tournament_id = ? ORDER BY seed ASC, registered_at ASC`
}

func (d *SQLiteDialect) DeleteRegistration() string {
	return `DELETE FROM tournament_registrations WHERE tournament_id = ? AND player_id = ?`
}

func (d *SQLiteDialect) UpdateRegistrationSeed() string {
	return `UPDATE tournament_registrations SET seed = ? WHERE id = ?`
}

func (d *SQLiteDialect) CountRegistrations() string {
	return `SELECT COUNT(*) FROM tournament_registrations WHERE tournament_id = ?`
}

func (d *SQLiteDialect) InsertMatch() string {
	return `INSERT INTO matches (id, tenant_id, tournament_id, round, position, bracket_side, player1_id, player2_id, status, next_match_id, metadata, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectMatchByID() string {
	return `SELECT * FROM matches WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectMatchesByTournament() string {
	return `SELECT * FROM matches WHERE tenant_id = ? AND tournament_id = ? ORDER BY round, position`
}

func (d *SQLiteDialect) UpdateMatch() string {
	return `UPDATE matches SET player1_id=?, player2_id=?, winner_id=?, score1=?, score2=?, status=?, started_at=?, completed_at=?, metadata=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) InsertGame() string {
	return `INSERT INTO games
		(id, tenant_id, title, slug, description, genre, platform_tags, status,
		 thumbnail_url, screenshots, settings, created_by, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectGameBySlug() string {
	return `SELECT * FROM games WHERE tenant_id = ? AND slug = ?`
}

func (d *SQLiteDialect) SelectGamesByTenant() string {
	return `SELECT * FROM games WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *SQLiteDialect) SelectGamesCountByTenant() string {
	return `SELECT COUNT(*) FROM games WHERE tenant_id = ?`
}

func (d *SQLiteDialect) UpdateGame() string {
	return `UPDATE games SET title=?, slug=?, description=?, genre=?, platform_tags=?,
		status=?, thumbnail_url=?, screenshots=?, settings=?, updated_at=?
		WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) DeleteGame() string {
	return `DELETE FROM games WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SetGameActiveBuild() string {
	return `UPDATE games SET active_build_id=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) InsertGameBuild() string {
	return `INSERT INTO game_builds
		(id, game_id, version, build_url, size_bytes, checksum, entry_point, status, uploaded_at)
		VALUES (?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectGameBuildByID() string {
	return `SELECT * FROM game_builds WHERE game_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectGameBuildsByGame() string {
	return `SELECT * FROM game_builds WHERE game_id = ? ORDER BY uploaded_at DESC`
}

func (d *SQLiteDialect) UpdateGameBuildStatus() string {
	return `UPDATE game_builds SET status = ? WHERE id = ?`
}

func (d *SQLiteDialect) InsertPlayer() string {
	return `INSERT INTO players
		(id, tenant_id, email, username, password_hash, roles, avatar_url, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectPlayerByID() string {
	return `SELECT * FROM players WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectPlayerByEmail() string {
	return `SELECT * FROM players WHERE tenant_id = ? AND email = ?`
}

func (d *SQLiteDialect) UpdatePlayer() string {
	return `UPDATE players SET username=?, avatar_url=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) UpdatePlayerRoles() string {
	return `UPDATE players SET roles=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) SelectPlayersByTenant() string {
	return `SELECT * FROM players WHERE tenant_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

// Team queries

func (d *SQLiteDialect) InsertTeam() string {
	return `INSERT INTO teams (id, tenant_id, name, slug, logo_url, captain_id, game_id, max_members, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectTeamByID() string {
	return `SELECT * FROM teams WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectTeamsByTenant() string {
	return `SELECT * FROM teams WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *SQLiteDialect) UpdateTeam() string {
	return `UPDATE teams SET name=?, slug=?, logo_url=?, max_members=?, updated_at=? WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) InsertTeamMember() string {
	return `INSERT INTO team_members (team_id, player_id, role, joined_at) VALUES (?,?,?,?)`
}

func (d *SQLiteDialect) DeleteTeamMember() string {
	return `DELETE FROM team_members WHERE team_id = ? AND player_id = ?`
}

func (d *SQLiteDialect) SelectTeamMembers() string {
	return `SELECT * FROM team_members WHERE team_id = ? ORDER BY joined_at ASC`
}

// Player profile

func (d *SQLiteDialect) UpdatePlayerProfile() string {
	return `UPDATE players SET display_name=?, bio=?, avatar_url=?, updated_at=? WHERE tenant_id=? AND id=?`
}

// Leaderboard queries

func (d *SQLiteDialect) UpsertLeaderboard() string {
	return `INSERT INTO leaderboard_entries (id, tenant_id, game_id, player_id, score, rank, updated_at) VALUES (?,?,?,?,?,?,?)
            ON CONFLICT(tenant_id, game_id, player_id) DO UPDATE SET score=excluded.score, rank=excluded.rank, updated_at=excluded.updated_at`
}

func (d *SQLiteDialect) SelectLeaderboardByGame() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = ? AND game_id = ? ORDER BY score DESC LIMIT ?`
}

func (d *SQLiteDialect) SelectLeaderboardPlayerRank() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = ? AND game_id = ? AND player_id = ?`
}

func (d *SQLiteDialect) SelectLeaderboardByTournament() string {
	return `SELECT le.* FROM leaderboard_entries le WHERE le.tenant_id = ? AND le.game_id = ? ORDER BY le.score DESC LIMIT ?`
}

func (d *SQLiteDialect) SelectLeaderboardPlayerRankByTournament() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = ? AND game_id = ? AND player_id = ?`
}

func (d *SQLiteDialect) InsertTenant() string {
	return `INSERT INTO tenants (id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectTenantByID() string {
	return `SELECT id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at FROM tenants WHERE id=?`
}

func (d *SQLiteDialect) SelectTenantBySlug() string {
	return `SELECT id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at FROM tenants WHERE slug=?`
}

func (d *SQLiteDialect) UpdateTenant() string {
	return `UPDATE tenants SET name=?, slug=?, domain=?, updated_at=? WHERE id=?`
}

func (d *SQLiteDialect) SelectTenantBranding() string {
	return `SELECT branding FROM tenants WHERE id=?`
}

func (d *SQLiteDialect) UpdateTenantBranding() string {
	return `UPDATE tenants SET branding=?, updated_at=? WHERE id=?`
}

func (d *SQLiteDialect) InsertTenantAPIKey() string {
	return `INSERT INTO tenant_api_keys (id, tenant_id, name, key_prefix, key_hash, created_at) VALUES (?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectTenantAPIKeys() string {
	return `SELECT id, tenant_id, name, key_prefix, key_hash, created_at, revoked_at FROM tenant_api_keys WHERE tenant_id=? AND revoked_at IS NULL ORDER BY created_at DESC`
}

func (d *SQLiteDialect) RevokeTenantAPIKey() string {
	return `UPDATE tenant_api_keys SET revoked_at=? WHERE id=? AND tenant_id=?`
}

// ── Jam queries (extended) ──────────────────────────────────────────────────

func (d *SQLiteDialect) InsertJam() string {
	return `INSERT INTO jams
		(id, tenant_id, name, slug, theme, description, rules, status,
		 submission_start, submission_end, voting_start, voting_end,
		 max_submissions, created_by, start_at, end_at, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectJamByID() string {
	return `SELECT * FROM jams WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectJamsByTenant() string {
	return `SELECT * FROM jams WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *SQLiteDialect) SelectJamsCountByTenant() string {
	return `SELECT COUNT(*) FROM jams WHERE tenant_id = ?`
}

func (d *SQLiteDialect) UpdateJam() string {
	return `UPDATE jams SET name=?, slug=?, theme=?, description=?, rules=?, status=?,
		submission_start=?, submission_end=?, voting_start=?, voting_end=?,
		max_submissions=?, start_at=?, end_at=?, updated_at=?
		WHERE tenant_id=? AND id=?`
}

func (d *SQLiteDialect) DeleteJam() string {
	return `DELETE FROM jams WHERE tenant_id = ? AND id = ?`
}

// ── Jam submission queries ──────────────────────────────────────────────────

func (d *SQLiteDialect) InsertJamSubmission() string {
	return `INSERT INTO jam_submissions (id, jam_id, game_id, developer_id, title, description, submitted_at) VALUES (?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectJamSubmission() string {
	return `SELECT * FROM jam_submissions WHERE id = ?`
}

func (d *SQLiteDialect) SelectJamSubmissions() string {
	return `SELECT * FROM jam_submissions WHERE jam_id = ? ORDER BY submitted_at ASC`
}

// ── Jam vote queries ────────────────────────────────────────────────────────

func (d *SQLiteDialect) InsertJamVote() string {
	return `INSERT INTO jam_votes (id, submission_id, voter_id, overall, fun, creativity, technical, theme_fit, comment, voted_at) VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectJamVoteByVoterAndSubmission() string {
	return `SELECT * FROM jam_votes WHERE submission_id = ? AND voter_id = ?`
}

func (d *SQLiteDialect) SelectJamVotesBySubmission() string {
	return `SELECT * FROM jam_votes WHERE submission_id = ? ORDER BY voted_at ASC`
}

// ── Jam result queries ──────────────────────────────────────────────────────

func (d *SQLiteDialect) UpsertJamResult() string {
	return `INSERT INTO jam_results (submission_id, rank, bayesian_score, vote_count, avg_overall, avg_fun, avg_creativity, avg_technical, avg_theme_fit)
		VALUES (?,?,?,?,?,?,?,?,?)
		ON CONFLICT(submission_id) DO UPDATE SET
			rank=excluded.rank, bayesian_score=excluded.bayesian_score,
			vote_count=excluded.vote_count, avg_overall=excluded.avg_overall,
			avg_fun=excluded.avg_fun, avg_creativity=excluded.avg_creativity,
			avg_technical=excluded.avg_technical, avg_theme_fit=excluded.avg_theme_fit`
}

func (d *SQLiteDialect) SelectJamResults() string {
	return `SELECT jr.* FROM jam_results jr
		JOIN jam_submissions js ON js.id = jr.submission_id
		WHERE js.jam_id = ?
		ORDER BY jr.rank ASC`
}

// ── Transaction queries ─────────────────────────────────────────────────────

func (d *SQLiteDialect) InsertTransaction() string {
	return `INSERT INTO transactions
		(id, tenant_id, type, amount, currency, status, gateway, gateway_ref, gateway_payload, player_id, tournament_id, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectTransactionByID() string {
	return `SELECT * FROM transactions WHERE tenant_id = ? AND id = ?`
}

func (d *SQLiteDialect) SelectTransactionsByTenant() string {
	return `SELECT * FROM transactions WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
}

func (d *SQLiteDialect) SelectTransactionByGatewayRef() string {
	return `SELECT * FROM transactions WHERE gateway_ref = ?`
}

func (d *SQLiteDialect) UpdateTransactionStatus() string {
	return `UPDATE transactions SET status = ?, updated_at = ? WHERE id = ?`
}
