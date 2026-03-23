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
		(id, tenant_id, name, description, genre, platform_tags, build_url,
		 thumbnail_url, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
}

func (d *PostgresDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = $1 AND id = $2`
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
