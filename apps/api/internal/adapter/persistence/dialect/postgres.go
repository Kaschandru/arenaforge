package dialect

import "fmt"

type PostgresDialect struct{}

func NewPostgres() *PostgresDialect { return &PostgresDialect{} }

func (d *PostgresDialect) Name() string            { return "postgres" }
func (d *PostgresDialect) Placeholder(i int) string { return fmt.Sprintf("$%d", i) }
func (d *PostgresDialect) SupportsRLS() bool        { return true }
func (d *PostgresDialect) UUIDType() string         { return "UUID" }
func (d *PostgresDialect) TimestampType() string    { return "TIMESTAMPTZ" }
func (d *PostgresDialect) JSONType() string         { return "JSONB" }

func (d *PostgresDialect) InsertTournament() string {
	return `INSERT INTO tournaments
		(id, tenant_id, game_id, name, description, status, bracket_type,
		 max_players, entry_fee, prize_pool, start_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`
}

func (d *PostgresDialect) SelectTournamentByID() string {
	return `SELECT * FROM tournaments WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) UpdateTournament() string {
	return `UPDATE tournaments SET name=$3, description=$4, status=$5,
		bracket_type=$6, max_players=$7, entry_fee=$8, prize_pool=$9,
		start_at=$10, updated_at=$11
		WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) DeleteTournament() string {
	return `DELETE FROM tournaments WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectTournamentBySlug() string {
	return `SELECT * FROM tournaments WHERE tenant_id = $1 AND slug = $2`
}

func (d *PostgresDialect) SelectTournamentsByTenant() string {
	return `SELECT * FROM tournaments WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
}

func (d *PostgresDialect) SelectTournamentsCountByTenant() string {
	return `SELECT COUNT(*) FROM tournaments WHERE tenant_id = $1`
}

func (d *PostgresDialect) InsertRegistration() string {
	return `INSERT INTO tournament_registrations (id, tournament_id, player_id, status, seed, registered_at) VALUES ($1,$2,$3,$4,$5,$6)`
}

func (d *PostgresDialect) SelectRegistrationByTournamentAndPlayer() string {
	return `SELECT * FROM tournament_registrations WHERE tournament_id = $1 AND player_id = $2`
}

func (d *PostgresDialect) SelectRegistrationsByTournament() string {
	return `SELECT * FROM tournament_registrations WHERE tournament_id = $1 ORDER BY seed ASC, registered_at ASC`
}

func (d *PostgresDialect) DeleteRegistration() string {
	return `DELETE FROM tournament_registrations WHERE tournament_id = $1 AND player_id = $2`
}

func (d *PostgresDialect) UpdateRegistrationSeed() string {
	return `UPDATE tournament_registrations SET seed = $1 WHERE id = $2`
}

func (d *PostgresDialect) CountRegistrations() string {
	return `SELECT COUNT(*) FROM tournament_registrations WHERE tournament_id = $1`
}

func (d *PostgresDialect) InsertMatch() string {
	return `INSERT INTO matches (id, tenant_id, tournament_id, round, position, bracket_side, player1_id, player2_id, status, next_match_id, metadata, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`
}

func (d *PostgresDialect) SelectMatchByID() string {
	return `SELECT * FROM matches WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectMatchesByTournament() string {
	return `SELECT * FROM matches WHERE tenant_id = $1 AND tournament_id = $2 ORDER BY round, position`
}

func (d *PostgresDialect) UpdateMatch() string {
	return `UPDATE matches SET player1_id=$3, player2_id=$4, winner_id=$5, score1=$6, score2=$7, status=$8, started_at=$9, completed_at=$10, metadata=$11, updated_at=$12 WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) InsertGame() string {
	return `INSERT INTO games
		(id, tenant_id, title, slug, description, genre, platform_tags, status,
		 thumbnail_url, screenshots, settings, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`
}

func (d *PostgresDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectGameBySlug() string {
	return `SELECT * FROM games WHERE tenant_id = $1 AND slug = $2`
}

func (d *PostgresDialect) SelectGamesByTenant() string {
	return `SELECT * FROM games WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
}

func (d *PostgresDialect) SelectGamesCountByTenant() string {
	return `SELECT COUNT(*) FROM games WHERE tenant_id = $1`
}

func (d *PostgresDialect) UpdateGame() string {
	return `UPDATE games SET title=$3, slug=$4, description=$5, genre=$6, platform_tags=$7,
		status=$8, thumbnail_url=$9, screenshots=$10, settings=$11, updated_at=$12
		WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) DeleteGame() string {
	return `DELETE FROM games WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SetGameActiveBuild() string {
	return `UPDATE games SET active_build_id=$1, updated_at=$2 WHERE tenant_id=$3 AND id=$4`
}

func (d *PostgresDialect) InsertGameBuild() string {
	return `INSERT INTO game_builds
		(id, game_id, version, build_url, size_bytes, checksum, entry_point, status, uploaded_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
}

func (d *PostgresDialect) SelectGameBuildByID() string {
	return `SELECT * FROM game_builds WHERE game_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectGameBuildsByGame() string {
	return `SELECT * FROM game_builds WHERE game_id = $1 ORDER BY uploaded_at DESC`
}

func (d *PostgresDialect) UpdateGameBuildStatus() string {
	return `UPDATE game_builds SET status = $1 WHERE id = $2`
}

func (d *PostgresDialect) InsertPlayer() string {
	return `INSERT INTO players
		(id, tenant_id, email, username, password_hash, roles, avatar_url, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
}

func (d *PostgresDialect) SelectPlayerByID() string {
	return `SELECT * FROM players WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectPlayerByEmail() string {
	return `SELECT * FROM players WHERE tenant_id = $1 AND email = $2`
}

func (d *PostgresDialect) UpdatePlayer() string {
	return `UPDATE players SET username=$3, avatar_url=$4, updated_at=$5 WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) UpdatePlayerRoles() string {
	return `UPDATE players SET roles=$1, updated_at=$2 WHERE tenant_id=$3 AND id=$4`
}

func (d *PostgresDialect) SelectPlayersByTenant() string {
	return `SELECT * FROM players WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
}

// Team queries

func (d *PostgresDialect) InsertTeam() string {
	return `INSERT INTO teams (id, tenant_id, name, slug, logo_url, captain_id, game_id, max_members, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
}

func (d *PostgresDialect) SelectTeamByID() string {
	return `SELECT * FROM teams WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectTeamsByTenant() string {
	return `SELECT * FROM teams WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
}

func (d *PostgresDialect) UpdateTeam() string {
	return `UPDATE teams SET name=$3, slug=$4, logo_url=$5, max_members=$6, updated_at=$7 WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) InsertTeamMember() string {
	return `INSERT INTO team_members (team_id, player_id, role, joined_at) VALUES ($1,$2,$3,$4)`
}

func (d *PostgresDialect) DeleteTeamMember() string {
	return `DELETE FROM team_members WHERE team_id = $1 AND player_id = $2`
}

func (d *PostgresDialect) SelectTeamMembers() string {
	return `SELECT * FROM team_members WHERE team_id = $1 ORDER BY joined_at ASC`
}

// Player profile

func (d *PostgresDialect) UpdatePlayerProfile() string {
	return `UPDATE players SET display_name=$3, bio=$4, avatar_url=$5, updated_at=$6 WHERE tenant_id=$1 AND id=$2`
}

// Leaderboard queries

func (d *PostgresDialect) UpsertLeaderboard() string {
	return `INSERT INTO leaderboard_entries (id, tenant_id, game_id, player_id, score, rank, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)
            ON CONFLICT(tenant_id, game_id, player_id) DO UPDATE SET score=EXCLUDED.score, rank=EXCLUDED.rank, updated_at=EXCLUDED.updated_at`
}

func (d *PostgresDialect) SelectLeaderboardByGame() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = $1 AND game_id = $2 ORDER BY score DESC LIMIT $3`
}

func (d *PostgresDialect) SelectLeaderboardPlayerRank() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = $1 AND game_id = $2 AND player_id = $3`
}

func (d *PostgresDialect) SelectLeaderboardByTournament() string {
	return `SELECT le.* FROM leaderboard_entries le WHERE le.tenant_id = $1 AND le.game_id = $2 ORDER BY le.score DESC LIMIT $3`
}

func (d *PostgresDialect) SelectLeaderboardPlayerRankByTournament() string {
	return `SELECT * FROM leaderboard_entries WHERE tenant_id = $1 AND game_id = $2 AND player_id = $3`
}

func (d *PostgresDialect) InsertTenant() string {
	return `INSERT INTO tenants (id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
}

func (d *PostgresDialect) SelectTenantByID() string {
	return `SELECT id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at FROM tenants WHERE id=$1`
}

func (d *PostgresDialect) SelectTenantBySlug() string {
	return `SELECT id, name, slug, domain, plan_tier, branding, settings, is_active, created_at, updated_at FROM tenants WHERE slug=$1`
}

func (d *PostgresDialect) UpdateTenant() string {
	return `UPDATE tenants SET name=$2, slug=$3, domain=$4, updated_at=$5 WHERE id=$1`
}

func (d *PostgresDialect) SelectTenantBranding() string {
	return `SELECT branding FROM tenants WHERE id=$1`
}

func (d *PostgresDialect) UpdateTenantBranding() string {
	return `UPDATE tenants SET branding=$2, updated_at=$3 WHERE id=$1`
}

func (d *PostgresDialect) InsertTenantAPIKey() string {
	return `INSERT INTO tenant_api_keys (id, tenant_id, name, key_prefix, key_hash, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
}

func (d *PostgresDialect) SelectTenantAPIKeys() string {
	return `SELECT id, tenant_id, name, key_prefix, key_hash, created_at, revoked_at FROM tenant_api_keys WHERE tenant_id=$1 AND revoked_at IS NULL ORDER BY created_at DESC`
}

func (d *PostgresDialect) RevokeTenantAPIKey() string {
	return `UPDATE tenant_api_keys SET revoked_at=$1 WHERE id=$2 AND tenant_id=$3`
}

// ── Jam queries (extended) ──────────────────────────────────────────────────

func (d *PostgresDialect) InsertJam() string {
	return `INSERT INTO jams
		(id, tenant_id, name, slug, theme, description, rules, status,
		 submission_start, submission_end, voting_start, voting_end,
		 max_submissions, created_by, start_at, end_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`
}

func (d *PostgresDialect) SelectJamByID() string {
	return `SELECT * FROM jams WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectJamsByTenant() string {
	return `SELECT * FROM jams WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
}

func (d *PostgresDialect) SelectJamsCountByTenant() string {
	return `SELECT COUNT(*) FROM jams WHERE tenant_id = $1`
}

func (d *PostgresDialect) UpdateJam() string {
	return `UPDATE jams SET name=$3, slug=$4, theme=$5, description=$6, rules=$7, status=$8,
		submission_start=$9, submission_end=$10, voting_start=$11, voting_end=$12,
		max_submissions=$13, start_at=$14, end_at=$15, updated_at=$16
		WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) DeleteJam() string {
	return `DELETE FROM jams WHERE tenant_id = $1 AND id = $2`
}

// ── Jam submission queries ──────────────────────────────────────────────────

func (d *PostgresDialect) InsertJamSubmission() string {
	return `INSERT INTO jam_submissions (id, jam_id, game_id, developer_id, title, description, submitted_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`
}

func (d *PostgresDialect) SelectJamSubmission() string {
	return `SELECT * FROM jam_submissions WHERE id = $1`
}

func (d *PostgresDialect) SelectJamSubmissions() string {
	return `SELECT * FROM jam_submissions WHERE jam_id = $1 ORDER BY submitted_at ASC`
}

// ── Jam vote queries ────────────────────────────────────────────────────────

func (d *PostgresDialect) InsertJamVote() string {
	return `INSERT INTO jam_votes (id, submission_id, voter_id, overall, fun, creativity, technical, theme_fit, comment, voted_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
}

func (d *PostgresDialect) SelectJamVoteByVoterAndSubmission() string {
	return `SELECT * FROM jam_votes WHERE submission_id = $1 AND voter_id = $2`
}

func (d *PostgresDialect) SelectJamVotesBySubmission() string {
	return `SELECT * FROM jam_votes WHERE submission_id = $1 ORDER BY voted_at ASC`
}

// ── Jam result queries ──────────────────────────────────────────────────────

func (d *PostgresDialect) UpsertJamResult() string {
	return `INSERT INTO jam_results (submission_id, rank, bayesian_score, vote_count, avg_overall, avg_fun, avg_creativity, avg_technical, avg_theme_fit)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT(submission_id) DO UPDATE SET
			rank=EXCLUDED.rank, bayesian_score=EXCLUDED.bayesian_score,
			vote_count=EXCLUDED.vote_count, avg_overall=EXCLUDED.avg_overall,
			avg_fun=EXCLUDED.avg_fun, avg_creativity=EXCLUDED.avg_creativity,
			avg_technical=EXCLUDED.avg_technical, avg_theme_fit=EXCLUDED.avg_theme_fit`
}

func (d *PostgresDialect) SelectJamResults() string {
	return `SELECT jr.* FROM jam_results jr
		JOIN jam_submissions js ON js.id = jr.submission_id
		WHERE js.jam_id = $1
		ORDER BY jr.rank ASC`
}

// ── Transaction queries ─────────────────────────────────────────────────────

func (d *PostgresDialect) InsertTransaction() string {
	return `INSERT INTO transactions
		(id, tenant_id, type, amount, currency, status, gateway, gateway_ref, gateway_payload, player_id, tournament_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`
}

func (d *PostgresDialect) SelectTransactionByID() string {
	return `SELECT * FROM transactions WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) SelectTransactionsByTenant() string {
	return `SELECT * FROM transactions WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
}

func (d *PostgresDialect) SelectTransactionByGatewayRef() string {
	return `SELECT * FROM transactions WHERE gateway_ref = $1`
}

func (d *PostgresDialect) UpdateTransactionStatus() string {
	return `UPDATE transactions SET status = $1, updated_at = $2 WHERE id = $3`
}
