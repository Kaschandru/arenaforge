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

func (d *MySQLDialect) InsertGame() string {
	return `INSERT INTO games
		(id, tenant_id, name, description, genre, platform_tags, build_url,
		 thumbnail_url, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = ? AND id = ?`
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
