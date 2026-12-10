package postgres

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestMigrationsDiscovery(t *testing.T) {
	migrations, err := Migrations()
	if err != nil {
		t.Fatalf("Migrations() error = %v", err)
	}
	if len(migrations) == 0 {
		t.Fatal("Migrations() returned empty list")
	}
	if migrations[0].Version != "001_init.sql" {
		t.Fatalf("first migration = %q, want %q", migrations[0].Version, "001_init.sql")
	}
	for i, m := range migrations {
		if strings.TrimSpace(m.SQL) == "" {
			t.Fatalf("migration %q has empty SQL", m.Version)
		}
		if i > 0 && migrations[i-1].Version >= m.Version {
			t.Fatalf("migrations not strictly sorted: %q before %q", migrations[i-1].Version, m.Version)
		}
	}
}

func TestInitSchemaTablesColumnsAndIndexes(t *testing.T) {
	migrations, err := Migrations()
	if err != nil {
		t.Fatalf("Migrations() error = %v", err)
	}
	var initSQL string
	for _, m := range migrations {
		if m.Version == "001_init.sql" {
			initSQL = m.SQL
			break
		}
	}
	if initSQL == "" {
		t.Fatal("001_init.sql not found")
	}

	// Verify balanced parentheses outside SQL single-quoted literals and comments.
	if err := checkBalancedParens(initSQL); err != nil {
		t.Fatalf("001_init.sql syntax check failed: %v", err)
	}

	expectedTables := []string{
		"store_meta",
		"store_profile",
		"categories",
		"products",
		"sku_stock",
		"campaigns",
		"rewards",
		"group_sessions",
		"merchants",
		"merchant_sessions",
		"users",
		"customer_sessions",
		"orders",
		"inquiries",
		"reviews",
		"monthly_net_profit",
	}

	tableRe := regexp.MustCompile(`(?i)CREATE\s+TABLE\s+IF\s+NOT\s+EXISTS\s+([a-z_]+)`)
	matches := tableRe.FindAllStringSubmatch(initSQL, -1)
	foundTables := make(map[string]bool, len(matches))
	for _, m := range matches {
		foundTables[strings.ToLower(m[1])] = true
	}
	if len(foundTables) != len(expectedTables) {
		t.Fatalf("found %d tables (%v), want %d", len(foundTables), foundTables, len(expectedTables))
	}
	for _, tbl := range expectedTables {
		if !foundTables[tbl] {
			t.Errorf("missing CREATE TABLE IF NOT EXISTS %s", tbl)
		}
	}

	// Verify key constraints, seed row, and indexes required by Wave 2 codec.
	requiredSnippets := []string{
		"INSERT INTO store_meta (id, revision)",
		"ON CONFLICT (id) DO NOTHING",
		"CHECK (id = 1)",
		"idx_categories_sort_order",
		"idx_products_category_onsale",
		"idx_campaigns_active_kind",
		"idx_group_sessions_status_created",
		"idx_merchants_bound_user",
		"idx_merchant_sessions_merchant",
		"idx_merchant_sessions_expires",
		"idx_users_phone_unique",
		"idx_customer_sessions_user",
		"idx_customer_sessions_expires",
		"idx_orders_user_request",
		"idx_orders_user_created",
		"idx_orders_status_created",
		"idx_inquiries_created",
		"idx_reviews_product_status",
		"idx_reviews_order_sku",
		"idx_reviews_user",
		"WHERE bound_user_id <> ''",
		"WHERE phone <> ''",
		"WHERE request_id <> ''",
		"append_review JSONB",
		"merchant_reply JSONB",
		"rating_avg DOUBLE PRECISION",
		"password_hash TEXT",
		"monthly_net_profit",
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("001_init.sql missing expected snippet %q", snippet)
		}
	}
}

func checkBalancedParens(sql string) error {
	depth := 0
	inSingleQuote := false
	inLineComment := false
	for i := 0; i < len(sql); i++ {
		ch := sql[i]
		if inLineComment {
			if ch == '\n' {
				inLineComment = false
			}
			continue
		}
		if inSingleQuote {
			if ch == '\'' {
				if i+1 < len(sql) && sql[i+1] == '\'' {
					i++
					continue
				}
				inSingleQuote = false
			}
			continue
		}
		if ch == '-' && i+1 < len(sql) && sql[i+1] == '-' {
			inLineComment = true
			i++
			continue
		}
		if ch == '\'' {
			inSingleQuote = true
			continue
		}
		switch ch {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return fmt.Errorf("unexpected closing parenthesis at byte %d", i)
			}
		}
	}
	if inSingleQuote {
		return errors.New("unterminated single-quoted string")
	}
	if depth != 0 {
		return fmt.Errorf("unbalanced parentheses: remaining depth %d", depth)
	}
	return nil
}

// --- Mock MigrationDB / pgx.Tx / pgx.Rows for offline unit testing ---

type mockStringRows struct {
	values []string
	idx    int
	closed bool
	err    error
}

func (r *mockStringRows) Close()                                       { r.closed = true }
func (r *mockStringRows) Err() error                                   { return r.err }
func (r *mockStringRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *mockStringRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *mockStringRows) Next() bool {
	if r.closed || r.idx >= len(r.values) {
		return false
	}
	r.idx++
	return true
}
func (r *mockStringRows) Scan(dest ...any) error {
	if len(dest) != 1 {
		return fmt.Errorf("expected 1 scan dest, got %d", len(dest))
	}
	ptr, ok := dest[0].(*string)
	if !ok {
		return fmt.Errorf("expected *string scan dest, got %T", dest[0])
	}
	*ptr = r.values[r.idx-1]
	return nil
}
func (r *mockStringRows) Values() ([]any, error) { return []any{r.values[r.idx-1]}, nil }
func (r *mockStringRows) RawValues() [][]byte    { return nil }
func (r *mockStringRows) Conn() *pgx.Conn        { return nil }
func (r *mockStringRows) TypeMap() *pgtype.Map   { return nil }

type mockMigrationStore struct {
	applied       []string
	appliedSet    map[string]bool
	execCalls     []string
	lockCalls     int
	ddlCalls      int
	commits       int
	rollbacks     int
	failOnSQLPart string
}

func newMockMigrationStore() *mockMigrationStore {
	return &mockMigrationStore{
		appliedSet: make(map[string]bool),
	}
}

func (m *mockMigrationStore) Begin(ctx context.Context) (pgx.Tx, error) {
	return &mockTx{store: m}, nil
}

type mockTx struct {
	store     *mockMigrationStore
	committed bool
}

func (t *mockTx) Begin(ctx context.Context) (pgx.Tx, error) { return nil, errors.New("unsupported") }
func (t *mockTx) Commit(ctx context.Context) error {
	t.committed = true
	t.store.commits++
	return nil
}
func (t *mockTx) Rollback(ctx context.Context) error {
	if !t.committed {
		t.store.rollbacks++
	}
	return nil
}
func (t *mockTx) CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error) {
	return 0, errors.New("unsupported")
}
func (t *mockTx) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults { return nil }
func (t *mockTx) LargeObjects() pgx.LargeObjects                               { return pgx.LargeObjects{} }
func (t *mockTx) Prepare(ctx context.Context, name, sql string) (*pgconn.StatementDescription, error) {
	return nil, errors.New("unsupported")
}
func (t *mockTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row { return nil }
func (t *mockTx) Conn() *pgx.Conn                                               { return nil }

func (t *mockTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.store.execCalls = append(t.store.execCalls, sql)
	if t.store.failOnSQLPart != "" && strings.Contains(sql, t.store.failOnSQLPart) {
		return pgconn.CommandTag{}, errors.New("injected exec failure")
	}
	switch {
	case strings.Contains(sql, "pg_advisory_xact_lock(7269756974)"):
		t.store.lockCalls++
	case strings.Contains(sql, "INSERT INTO schema_migrations"):
		if len(args) != 1 {
			return pgconn.CommandTag{}, fmt.Errorf("expected 1 version arg, got %d", len(args))
		}
		v, ok := args[0].(string)
		if !ok {
			return pgconn.CommandTag{}, fmt.Errorf("expected string version arg, got %T", args[0])
		}
		if !t.store.appliedSet[v] {
			t.store.appliedSet[v] = true
			t.store.applied = append(t.store.applied, v)
		}
	case strings.Contains(sql, "CREATE TABLE IF NOT EXISTS store_meta"), strings.Contains(sql, "ALTER TABLE store_profile"):
		if len(args) != 0 {
			return pgconn.CommandTag{}, fmt.Errorf("migration DDL must run with 0 args for simple protocol, got %d", len(args))
		}
		t.store.ddlCalls++
	}
	return pgconn.CommandTag{}, nil
}

func (t *mockTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.Contains(sql, "FROM schema_migrations") {
		cp := append([]string(nil), t.store.applied...)
		return &mockStringRows{values: cp}, nil
	}
	return nil, fmt.Errorf("unexpected query: %s", sql)
}

func TestMigrateRunnerIdempotent(t *testing.T) {
	ctx := context.Background()
	store := newMockMigrationStore()
	allMigrations, err := Migrations()
	if err != nil {
		t.Fatalf("Migrations() error = %v", err)
	}
	wantCount := len(allMigrations)

	// First run: applies all migrations and records them in schema_migrations.
	applied, err := Migrate(ctx, store)
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if applied != wantCount {
		t.Fatalf("first Migrate() applied = %d, want %d", applied, wantCount)
	}
	if store.lockCalls != 1 {
		t.Fatalf("lockCalls = %d, want 1", store.lockCalls)
	}
	if store.ddlCalls != wantCount {
		t.Fatalf("ddlCalls = %d, want %d", store.ddlCalls, wantCount)
	}
	if store.commits != 1 || store.rollbacks != 0 {
		t.Fatalf("commits=%d rollbacks=%d, want 1/0", store.commits, store.rollbacks)
	}
	if !store.appliedSet["001_init.sql"] || !store.appliedSet["002_delivery.sql"] || !store.appliedSet["003_storefront.sql"] {
		t.Fatal("expected 001_init.sql, 002_delivery.sql, and 003_storefront.sql to be recorded in schema_migrations")
	}

	// Second run: skips already-applied migrations.
	applied, err = Migrate(ctx, store)
	if err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}
	if applied != 0 {
		t.Fatalf("second Migrate() applied = %d, want 0", applied)
	}
	if store.lockCalls != 2 {
		t.Fatalf("lockCalls = %d, want 2", store.lockCalls)
	}
	if store.ddlCalls != wantCount {
		t.Fatalf("ddlCalls = %d, want %d (should not re-run applied migrations)", store.ddlCalls, wantCount)
	}
	if store.commits != 2 || store.rollbacks != 0 {
		t.Fatalf("commits=%d rollbacks=%d, want 2/0", store.commits, store.rollbacks)
	}
}

func TestMigrateRunnerRollbackOnError(t *testing.T) {
	ctx := context.Background()
	store := newMockMigrationStore()
	store.failOnSQLPart = "CREATE TABLE IF NOT EXISTS store_meta"

	applied, err := Migrate(ctx, store)
	if err == nil {
		t.Fatal("expected error from Migrate(), got nil")
	}
	if applied != 0 {
		t.Fatalf("applied = %d, want 0", applied)
	}
	if store.commits != 0 || store.rollbacks != 1 {
		t.Fatalf("commits=%d rollbacks=%d, want 0/1", store.commits, store.rollbacks)
	}
	if store.appliedSet["001_init.sql"] {
		t.Fatal("failed migration must not be recorded in schema_migrations")
	}
}

func TestMigrateNilGuards(t *testing.T) {
	ctx := context.Background()
	if _, err := MigratePool(ctx, nil); err == nil {
		t.Error("MigratePool(nil) expected error")
	}
	if _, err := Migrate(ctx, nil); err == nil {
		t.Error("Migrate(nil) expected error")
	}
	if _, err := MigrateTx(ctx, nil); err == nil {
		t.Error("MigrateTx(nil) expected error")
	}
	if _, err := MigrateExecutor(ctx, nil); err == nil {
		t.Error("MigrateExecutor(nil) expected error")
	}
}
