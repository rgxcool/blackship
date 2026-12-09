package persistent

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAuditLogStoresCreateSnapshotAndUpdateDiff(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	statements := []string{
		`CREATE TEMP TABLE university (
    university_id varchar(16) PRIMARY KEY,
    created_by_enterprise_id varchar(16),
    updated_version bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    name text NOT NULL
);`,
		`CREATE TEMP TABLE enterprise (enterprise_id varchar(16), name text);`,
		`CREATE TEMP TABLE directory_log (
    log_id bigserial,
    entity_type text,
    entity_id varchar(16),
    university_id varchar(16),
    action text,
    version bigint,
    owner_enterprise_id varchar(16),
    actor_enterprise_id varchar(16),
    actor_enterprise_name text,
    actor_is_platform boolean,
    changes jsonb,
    changed_at timestamptz DEFAULT now()
	);`,
		`INSERT INTO enterprise VALUES ('actor001', 'Audit Test Actor');`,
		`INSERT INTO university (university_id, created_by_enterprise_id, updated_version, name)
VALUES ('audit001', 'actor001', 1, 'Original Name');`,
	}
	for _, statement := range statements {
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatalf("create audit test fixtures: %v", err)
		}
	}

	if err := pgxLog(ctx, tx, "university", "audit001", actionCreate, nil, "actor001", false); err != nil {
		t.Fatalf("log create: %v", err)
	}
	createChanges := readAuditChanges(t, ctx, tx, actionCreate)
	if createChanges["name"]["old"] != nil || createChanges["name"]["new"] != "Original Name" {
		t.Fatalf("create log should capture the initial field value, got %#v", createChanges["name"])
	}

	old, err := pgxSnapshot(ctx, tx, "university", "audit001")
	if err != nil {
		t.Fatalf("snapshot before update: %v", err)
	}
	if _, err := tx.Exec(ctx, "UPDATE university SET name = 'Updated Name', updated_version = 2 WHERE university_id = 'audit001'"); err != nil {
		t.Fatalf("update fixture: %v", err)
	}
	if err := pgxLog(ctx, tx, "university", "audit001", actionUpdate, old, "actor001", false); err != nil {
		t.Fatalf("log update: %v", err)
	}
	updateChanges := readAuditChanges(t, ctx, tx, actionUpdate)
	if updateChanges["name"]["old"] != "Original Name" || updateChanges["name"]["new"] != "Updated Name" {
		t.Fatalf("update log should capture old and new field values, got %#v", updateChanges["name"])
	}
	if len(updateChanges) != 1 {
		t.Fatalf("update log should exclude unchanged and system fields, got %#v", updateChanges)
	}
}

func readAuditChanges(t *testing.T, ctx context.Context, tx pgx.Tx, action string) map[string]map[string]any {
	t.Helper()
	var section string
	var changesJSON []byte
	if err := tx.QueryRow(ctx, "SELECT entity_type, changes FROM directory_log WHERE action = $1 ORDER BY log_id DESC LIMIT 1", action).Scan(&section, &changesJSON); err != nil {
		t.Fatalf("read %s audit log: %v", action, err)
	}
	if section != "university" {
		t.Fatalf("audit section = %q, want university", section)
	}
	var changes map[string]map[string]any
	if err := json.Unmarshal(changesJSON, &changes); err != nil {
		t.Fatalf("decode %s changes: %v", action, err)
	}
	return changes
}
