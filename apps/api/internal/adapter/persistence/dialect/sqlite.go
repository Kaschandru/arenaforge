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
		(id, tenant_id, name, description, genre, platform_tags, build_url,
		 thumbnail_url, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *SQLiteDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = ? AND id = ?`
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
