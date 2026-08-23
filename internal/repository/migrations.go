package repository

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/sirupsen/logrus"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// migration represents a single numbered migration with its up/down statements.
type migration struct {
	version int
	name    string
	upSQL   string
	downSQL string
}

// Migrator applies embedded SQL migrations against a SQLite database,
// tracking applied versions in a schema_migrations table.
type Migrator struct {
	db  *sql.DB
	log *logrus.Logger
}

func NewMigrator(db *sql.DB, log *logrus.Logger) *Migrator {
	return &Migrator{db: db, log: log}
}

// Up applies all migrations with a version greater than the currently
// applied version, in order, each inside its own transaction.
func (m *Migrator) Up(ctx context.Context) error {
	if err := m.ensureMigrationsTable(ctx); err != nil {
		return fmt.Errorf("ensure migrations table: %w", err)
	}

	current, err := m.currentVersion(ctx)
	if err != nil {
		return fmt.Errorf("get current version: %w", err)
	}

	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	applied := 0
	for _, mig := range migrations {
		if mig.version <= current {
			continue
		}
		if err := m.applyUp(ctx, mig); err != nil {
			return fmt.Errorf("apply migration %d_%s: %w", mig.version, mig.name, err)
		}
		m.log.WithFields(logrus.Fields{
			"version": mig.version,
			"name":    mig.name,
		}).Info("migration applied")
		applied++
	}

	if applied == 0 {
		m.log.Info("no pending migrations")
	}
	return nil
}

// Down rolls back the single most recently applied migration.
func (m *Migrator) Down(ctx context.Context) error {
	if err := m.ensureMigrationsTable(ctx); err != nil {
		return fmt.Errorf("ensure migrations table: %w", err)
	}

	current, err := m.currentVersion(ctx)
	if err != nil {
		return fmt.Errorf("get current version: %w", err)
	}
	if current == 0 {
		m.log.Info("no migrations to roll back")
		return nil
	}

	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	var target *migration
	for i := range migrations {
		if migrations[i].version == current {
			target = &migrations[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("no migration file found for applied version %d", current)
	}

	if err := m.applyDown(ctx, *target); err != nil {
		return fmt.Errorf("roll back migration %d_%s: %w", target.version, target.name, err)
	}
	m.log.WithFields(logrus.Fields{
		"version": target.version,
		"name":    target.name,
	}).Info("migration rolled back")
	return nil
}

func (m *Migrator) ensureMigrationsTable(ctx context.Context) error {
	const stmt = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INTEGER PRIMARY KEY,
			name       TEXT NOT NULL,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`
	_, err := m.db.ExecContext(ctx, stmt)
	return err
}

func (m *Migrator) currentVersion(ctx context.Context) (int, error) {
	var version sql.NullInt64
	row := m.db.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`)
	if err := row.Scan(&version); err != nil {
		return 0, err
	}
	if !version.Valid {
		return 0, nil
	}
	return int(version.Int64), nil
}

func (m *Migrator) applyUp(ctx context.Context, mig migration) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			m.log.WithError(err).Warn("tx rollback after failed migration")
		}
	}()

	if _, err := tx.ExecContext(ctx, mig.upSQL); err != nil {
		return fmt.Errorf("exec up sql: %w", err)
	}

	const insert = `INSERT INTO schema_migrations (version, name) VALUES (?, ?)`
	if _, err := tx.ExecContext(ctx, insert, mig.version, mig.name); err != nil {
		return fmt.Errorf("record migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (m *Migrator) applyDown(ctx context.Context, mig migration) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			m.log.WithError(err).Warn("tx rollback after failed rollback")
		}
	}()

	if _, err := tx.ExecContext(ctx, mig.downSQL); err != nil {
		return fmt.Errorf("exec down sql: %w", err)
	}

	const del = `DELETE FROM schema_migrations WHERE version = ?`
	if _, err := tx.ExecContext(ctx, del, mig.version); err != nil {
		return fmt.Errorf("unrecord migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// loadMigrations reads all embedded *.up.sql / *.down.sql pairs and returns
// them sorted by version ascending. It fails loudly on any naming or pairing
// inconsistency rather than silently skipping a malformed file.
func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations dir: %w", err)
	}

	byVersion := make(map[int]*migration)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := entry.Name()
		isUp := strings.HasSuffix(filename, ".up.sql")
		isDown := strings.HasSuffix(filename, ".down.sql")
		if !isUp && !isDown {
			continue
		}

		version, name, err := parseFilename(filename)
		if err != nil {
			return nil, fmt.Errorf("parse filename %q: %w", filename, err)
		}

		content, err := migrationsFS.ReadFile("migrations/" + filename)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", filename, err)
		}

		mig, ok := byVersion[version]
		if !ok {
			mig = &migration{version: version, name: name}
			byVersion[version] = mig
		}
		if isUp {
			mig.upSQL = string(content)
		} else {
			mig.downSQL = string(content)
		}
	}

	migrations := make([]migration, 0, len(byVersion))
	for _, mig := range byVersion {
		if mig.upSQL == "" {
			return nil, fmt.Errorf("migration %d_%s missing .up.sql file", mig.version, mig.name)
		}
		if mig.downSQL == "" {
			return nil, fmt.Errorf("migration %d_%s missing .down.sql file", mig.version, mig.name)
		}
		migrations = append(migrations, *mig)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].version < migrations[j].version
	})

	return migrations, nil
}

// parseFilename extracts the version and name from a golang-migrate-style
// filename: {version}_{name}.{up,down}.sql
func parseFilename(filename string) (version int, name string, err error) {
	base := strings.TrimSuffix(strings.TrimSuffix(filename, ".up.sql"), ".down.sql")
	parts := strings.SplitN(base, "_", 2)
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("expected format {version}_{name}, got %q", filename)
	}

	version, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", fmt.Errorf("version prefix %q is not numeric: %w", parts[0], err)
	}

	return version, parts[1], nil
}
