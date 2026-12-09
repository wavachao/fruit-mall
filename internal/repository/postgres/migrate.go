package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const (
	// migrationAdvisoryLockKey serializes concurrent schema migrations across
	// multiple server instances starting against the same PostgreSQL database.
	migrationAdvisoryLockKey int64 = 7269756974

	acquireMigrationLockSQL = "SELECT pg_advisory_xact_lock(7269756974)"

	ensureSchemaMigrationsSQL = `CREATE TABLE IF NOT EXISTS schema_migrations (
	version TEXT PRIMARY KEY,
	applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`

	selectAppliedMigrationsSQL = `SELECT version FROM schema_migrations ORDER BY version`

	insertAppliedMigrationSQL = `INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT (version) DO NOTHING`
)

// Migration represents a single embedded SQL migration file.
type Migration struct {
	Version string
	SQL     string
}

// ExecQuerier is the minimal query/exec interface required to execute migrations
// inside an active transaction. Both pgx.Tx and *pgxpool.Pool satisfy it.
type ExecQuerier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// MigrationDB is the minimal transactional database interface for running
// migrations. *pgxpool.Pool and *pgx.Conn satisfy MigrationDB directly.
type MigrationDB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Migrations loads and returns all embedded SQL migrations sorted
// lexicographically by filename (e.g. "001_init.sql", "002_...").
func Migrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations dir: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	slices.Sort(names)

	out := make([]Migration, 0, len(names))
	for _, name := range names {
		raw, err := migrationsFS.ReadFile(path.Join("migrations", name))
		if err != nil {
			return nil, fmt.Errorf("read embedded migration %s: %w", name, err)
		}
		sqlText := strings.TrimSpace(string(raw))
		if sqlText == "" {
			return nil, fmt.Errorf("embedded migration %s is empty", name)
		}
		out = append(out, Migration{
			Version: name,
			SQL:     sqlText,
		})
	}
	return out, nil
}

// MigratePool runs all pending embedded migrations in a single transaction on
// the provided pgxpool.Pool, returning the number of newly applied migrations.
func MigratePool(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	if pool == nil {
		return 0, errors.New("postgres migration: nil pool")
	}
	return Migrate(ctx, pool)
}

// Migrate opens a transaction on db, applies all pending embedded migrations
// under a transaction-level PostgreSQL advisory lock, and commits.
func Migrate(ctx context.Context, db MigrationDB) (int, error) {
	if db == nil {
		return 0, errors.New("postgres migration: nil db")
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin migration transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	applied, err := MigrateTx(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit migration transaction: %w", err)
	}
	return applied, nil
}

// MigrateTx applies all pending embedded migrations within an existing pgx.Tx.
func MigrateTx(ctx context.Context, tx pgx.Tx) (int, error) {
	if tx == nil {
		return 0, errors.New("postgres migration: nil tx")
	}
	return MigrateExecutor(ctx, tx)
}

// MigrateExecutor applies all pending embedded migrations using any ExecQuerier
// (typically a pgx.Tx, or a mock in unit tests).
func MigrateExecutor(ctx context.Context, q ExecQuerier) (int, error) {
	if q == nil {
		return 0, errors.New("postgres migration: nil executor")
	}

	// Acquire a transaction-level advisory lock before DDL so concurrent boots
	// never race on CREATE TABLE IF NOT EXISTS or migration execution.
	if _, err := q.Exec(ctx, acquireMigrationLockSQL); err != nil {
		return 0, fmt.Errorf("acquire migration advisory lock (%d): %w", migrationAdvisoryLockKey, err)
	}

	if _, err := q.Exec(ctx, ensureSchemaMigrationsSQL); err != nil {
		return 0, fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	applied, err := loadAppliedMigrations(ctx, q)
	if err != nil {
		return 0, err
	}

	migrations, err := Migrations()
	if err != nil {
		return 0, err
	}

	appliedCount := 0
	for _, m := range migrations {
		if applied[m.Version] {
			continue
		}
		// Pass zero arguments so pgx executes via the simple query protocol,
		// which natively supports multi-statement DDL scripts.
		if _, err := q.Exec(ctx, m.SQL); err != nil {
			return appliedCount, fmt.Errorf("apply migration %s: %w", m.Version, err)
		}
		if _, err := q.Exec(ctx, insertAppliedMigrationSQL, m.Version); err != nil {
			return appliedCount, fmt.Errorf("record migration %s: %w", m.Version, err)
		}
		applied[m.Version] = true
		appliedCount++
	}

	return appliedCount, nil
}

func loadAppliedMigrations(ctx context.Context, q ExecQuerier) (map[string]bool, error) {
	rows, err := q.Query(ctx, selectAppliedMigrationsSQL)
	if err != nil {
		return nil, fmt.Errorf("query applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan applied migration version: %w", err)
		}
		applied[version] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applied migrations: %w", err)
	}
	return applied, nil
}
