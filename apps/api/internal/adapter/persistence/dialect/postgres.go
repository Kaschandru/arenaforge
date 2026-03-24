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
