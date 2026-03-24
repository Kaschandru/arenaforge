// Package seed populates the database with minimal development data.
// It is idempotent — running it multiple times is safe (uses INSERT OR IGNORE
// for SQLite and INSERT ... ON CONFLICT DO NOTHING for Postgres).
package seed

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

const (
	defaultTenantID = "a0000000-0000-0000-0000-000000000001"
	defaultGameID   = "b0000000-0000-0000-0000-000000000001"
	defaultPlayerID = "c0000000-0000-0000-0000-000000000001"

	// bcrypt hash of "admin123" (cost 10) — for dev login only
	adminPasswordHash = `$2b$10$SlKYZy44WF74eZf9z3G1guA5Pwvd2Zpq6/ZsXe7k7LRTHi9pH/mKm`
)

// Run inserts seed data appropriate for the given dialect.
func Run(db *sqlx.DB, dialect string) error {
	log.Info().Str("dialect", dialect).Msg("seeding development data")

	now := time.Now().UTC().Format(time.RFC3339)

	// Build dialect-specific INSERT statements
	insert := insertFn(dialect)

	stmts := []string{
		insert("tenants",
			"id, name, slug, created_at, updated_at",
			fmt.Sprintf("'%s', 'ArenaForge Demo', 'demo', '%s', '%s'", defaultTenantID, now, now),
		),
		insert("games",
			"id, tenant_id, title, slug, description, genre, platform_tags, status, screenshots, settings, created_by, created_at, updated_at",
			fmt.Sprintf("'%s', '%s', 'Demo Browser Game', 'demo-browser-game', 'A WebGL game for dev/testing', '[]', '[]', 'draft', '[]', '{}', '%s', '%s', '%s'",
				defaultGameID, defaultTenantID, defaultPlayerID, now, now),
		),
		insert("players",
			"id, tenant_id, email, username, password_hash, roles, created_at, updated_at",
			fmt.Sprintf("'%s', '%s', 'admin@arenaforge.local', 'admin', '%s', '[\"player\",\"admin\"]', '%s', '%s'",
				defaultPlayerID, defaultTenantID, adminPasswordHash, now, now),
		),
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("seed exec: %w\nSQL: %s", err, stmt)
		}
	}

	log.Info().
		Str("tenant_id", defaultTenantID).
		Str("game_id", defaultGameID).
		Str("player_id", defaultPlayerID).
		Str("admin_email", "admin@arenaforge.local").
		Str("admin_password", "admin123").
		Msg("seed data inserted — use admin@arenaforge.local / admin123 to login")

	return nil
}

// insertFn returns a dialect-appropriate idempotent INSERT builder.
func insertFn(dialect string) func(table, cols, vals string) string {
	switch dialect {
	case "sqlite":
		return func(table, cols, vals string) string {
			return fmt.Sprintf("INSERT OR IGNORE INTO %s (%s) VALUES (%s)", table, cols, vals)
		}
	default: // postgres, mysql
		return func(table, cols, vals string) string {
			return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT DO NOTHING", table, cols, vals)
		}
	}
}
