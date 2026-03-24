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
