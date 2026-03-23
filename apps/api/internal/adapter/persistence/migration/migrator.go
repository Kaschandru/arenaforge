package migration

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// Embed all migration SQL files at compile time.
// This means the binary is self-contained — no external files needed.
//
//go:embed migrations/postgres migrations/sqlite
var migrationsFS embed.FS

// Migrator applies and rolls back SQL migrations for a specific dialect.
// Migrations are stored in migrations/<dialect>/<N>_<name>.sql files.
// State is tracked in a schema_migrations table so only new files are applied.
type Migrator struct {
	db      *sqlx.DB
	dialect string // "postgres" | "mysql" | "sqlite"
}

// NewMigrator creates a Migrator for the given database and dialect.
func NewMigrator(db *sqlx.DB, dialect string) *Migrator {
	return &Migrator{db: db, dialect: normaliseDialect(dialect)}
}

// normaliseDialect maps dialect aliases to the migration directory name.
func normaliseDialect(d string) string {
	switch d {
	case "mysql":
		// MySQL uses the postgres migrations when a mysql/ dir is not present;
		// add a migrations/mysql/ directory to override.
		return "postgres"
	default:
		return d // "postgres", "sqlite"
	}
}

// Up applies all pending migrations in ascending order.
func (m *Migrator) Up() error {
	if err := m.ensureMigrationsTable(); err != nil {
		return fmt.Errorf("ensure migrations table: %w", err)
	}

	files, err := m.pendingFiles()
	if err != nil {
		return err
	}

	if len(files) == 0 {
		log.Info().Msg("migrations: nothing to apply")
		return nil
	}

	for _, f := range files {
		if err := m.applyFile(f); err != nil {
			return fmt.Errorf("apply migration %s: %w", f, err)
		}
	}
	return nil
}

// Down rolls back the most recently applied migration.
func (m *Migrator) Down() error {
	if err := m.ensureMigrationsTable(); err != nil {
		return fmt.Errorf("ensure migrations table: %w", err)
	}

	last, err := m.lastApplied()
	if err != nil {
		return err
	}
	if last == "" {
		log.Info().Msg("migrations: nothing to roll back")
		return nil
	}

	if err := m.rollbackFile(last); err != nil {
		return fmt.Errorf("rollback migration %s: %w", last, err)
	}

	_, err = m.db.Exec(`DELETE FROM schema_migrations WHERE version = ?`, last)
	if err != nil {
		// Postgres uses $1
		_, err = m.db.Exec(`DELETE FROM schema_migrations WHERE version = $1`, last)
	}
	return err
}

// ─── Internals ────────────────────────────────────────────────────────────────

func (m *Migrator) ensureMigrationsTable() error {
	// SQLite and Postgres both support this syntax
	_, err := m.db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func (m *Migrator) appliedVersions() (map[string]bool, error) {
	rows, err := m.db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

func (m *Migrator) lastApplied() (string, error) {
	var version sql.NullString
	err := m.db.QueryRow(
		`SELECT version FROM schema_migrations ORDER BY applied_at DESC, version DESC LIMIT 1`,
	).Scan(&version)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return version.String, err
}

func (m *Migrator) migrationDir() string {
	return filepath.Join("migrations", m.dialect)
}

func (m *Migrator) allFiles() ([]string, error) {
	dir := m.migrationDir()
	entries, err := fs.ReadDir(migrationsFS, dir)
	if err != nil {
		return nil, fmt.Errorf("read migration dir %s: %w", dir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	return files, nil
}

func (m *Migrator) pendingFiles() ([]string, error) {
	all, err := m.allFiles()
	if err != nil {
		return nil, err
	}

	applied, err := m.appliedVersions()
	if err != nil {
		return nil, err
	}

	var pending []string
	for _, f := range all {
		version := strings.TrimSuffix(f, ".sql")
		if !applied[version] {
			pending = append(pending, f)
		}
	}
	return pending, nil
}

func (m *Migrator) readSQL(filename string) (string, error) {
	path := filepath.Join(m.migrationDir(), filename)
	data, err := migrationsFS.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// extractSection returns the SQL between two migration markers.
// It looks for lines starting with "-- +migrate Up" or "-- +migrate Down".
func extractSection(content, section string) string {
	marker := "-- +migrate " + section
	lines := strings.Split(content, "\n")

	inSection := false
	var out []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- +migrate ") {
			inSection = trimmed == marker
			continue
		}
		if inSection {
			out = append(out, line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func (m *Migrator) applyFile(filename string) error {
	content, err := m.readSQL(filename)
	if err != nil {
		return err
	}

	upSQL := extractSection(content, "Up")
	if upSQL == "" {
		return fmt.Errorf("no '-- +migrate Up' section found in %s", filename)
	}

	version := strings.TrimSuffix(filename, ".sql")
	log.Info().Str("migration", version).Str("dialect", m.dialect).Msg("applying migration")

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// SQLite requires PRAGMA inside the same connection; execute each statement
	for _, stmt := range splitStatements(upSQL) {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("exec statement in %s: %w\nSQL: %s", filename, err, stmt)
		}
	}

	// Record applied version
	if _, err := tx.Exec(
		`INSERT INTO schema_migrations (version) VALUES (?)`, version,
	); err != nil {
		// Postgres placeholder fallback
		if _, err2 := tx.Exec(
			`INSERT INTO schema_migrations (version) VALUES ($1)`, version,
		); err2 != nil {
			return fmt.Errorf("record migration version: %w", err2)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Info().Str("migration", version).Msg("migration applied")
	return nil
}

func (m *Migrator) rollbackFile(version string) error {
	filename := version + ".sql"
	content, err := m.readSQL(filename)
	if err != nil {
		return err
	}

	downSQL := extractSection(content, "Down")
	if downSQL == "" {
		log.Warn().Str("migration", version).Msg("no Down section — skipping rollback")
		return nil
	}

	log.Info().Str("migration", version).Str("dialect", m.dialect).Msg("rolling back migration")

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range splitStatements(downSQL) {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("exec rollback statement: %w\nSQL: %s", err, stmt)
		}
	}

	return tx.Commit()
}

// splitStatements splits a multi-statement SQL block by semicolons,
// filtering out empty statements and comment-only lines.
func splitStatements(sql string) []string {
	parts := strings.Split(sql, ";")
	var stmts []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		// Skip pure comment blocks
		allComment := true
		for _, line := range strings.Split(trimmed, "\n") {
			l := strings.TrimSpace(line)
			if l != "" && !strings.HasPrefix(l, "--") {
				allComment = false
				break
			}
		}
		if !allComment {
			stmts = append(stmts, trimmed)
		}
	}
	return stmts
}
