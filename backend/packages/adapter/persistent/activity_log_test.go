package persistent

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"models"
)

func TestActivityLogWhereAppliesFilters(t *testing.T) {
	where, args := activityLogWhere(models.ActivityLogFilter{
		EntityType: "course",
		Action:     "UPDATE",
		Enterprise: "  North College  ",
		StartDate:  "2026-12-01",
		EndDate:    "2026-12-09",
	})

	wantWhere := " WHERE l.entity_type = $1 AND l.action = $2 AND (strpos(lower(COALESCE(l.actor_enterprise_name, '')), lower($3)) > 0 OR strpos(lower(COALESCE(l.actor_enterprise_id, '')), lower($3)) > 0) AND l.changed_at >= $4::date AND l.changed_at < ($5::date + INTERVAL '1 day')"
	if where != wantWhere {
		t.Fatalf("activity log where = %q; want %q", where, wantWhere)
	}
	if len(args) != 5 || args[0] != "course" || args[1] != "UPDATE" || args[2] != "North College" || args[3] != "2026-12-01" || args[4] != "2026-12-09" {
		t.Fatalf("activity log filter args = %#v; want section, action, trimmed enterprise, and date bounds", args)
	}
}

func TestActivityLogListsUniversityCRUD(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}

	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse database URL: %v", err)
	}
	config.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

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
		`CREATE TEMP TABLE course (course_id varchar(16), course_name text, faculty text, stream text);`,
		`CREATE TEMP TABLE directory_log (
    log_id bigserial PRIMARY KEY,
    entity_type text NOT NULL,
    entity_id varchar(16) NOT NULL,
    university_id varchar(16) NOT NULL,
    action text NOT NULL,
    version bigint NOT NULL,
    owner_enterprise_id varchar(16),
    actor_enterprise_id varchar(16),
    actor_enterprise_name text,
    actor_is_platform boolean NOT NULL DEFAULT false,
    changes jsonb NOT NULL DEFAULT '{}',
    changed_at timestamptz NOT NULL DEFAULT now()
);`,
		`INSERT INTO enterprise (enterprise_id, name) VALUES ('actor001', 'Audit Test Actor');`,
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("create activity-log test fixture: %v", err)
		}
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin create transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `INSERT INTO university (university_id, created_by_enterprise_id, updated_version, name)
VALUES ('audit001', 'actor001', 1, 'Created University')`); err != nil {
		t.Fatalf("create university fixture: %v", err)
	}
	if err := pgxLog(ctx, tx, "university", "audit001", actionCreate, nil, "actor001", false); err != nil {
		t.Fatalf("write CREATE audit event: %v", err)
	}
	old, err := pgxSnapshot(ctx, tx, "university", "audit001")
	if err != nil {
		t.Fatalf("snapshot before update: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE university SET name = 'Updated University', updated_version = 2
WHERE university_id = 'audit001'`); err != nil {
		t.Fatalf("update university fixture: %v", err)
	}
	if err := pgxLog(ctx, tx, "university", "audit001", actionUpdate, old, "actor001", false); err != nil {
		t.Fatalf("write UPDATE audit event: %v", err)
	}
	old, err = pgxSnapshot(ctx, tx, "university", "audit001")
	if err != nil {
		t.Fatalf("snapshot before delete: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE university SET deleted_at = now(), updated_version = 3
WHERE university_id = 'audit001'`); err != nil {
		t.Fatalf("soft delete university fixture: %v", err)
	}
	if err := pgxLog(ctx, tx, "university", "audit001", actionDelete, old, "actor001", false); err != nil {
		t.Fatalf("write DELETE audit event: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit CRUD transaction: %v", err)
	}

	items, total, err := NewActivityLogRepository(pool).List(ctx, models.ActivityLogFilter{
		EntityType: "university",
		Page:       1,
		Limit:      20,
	})
	if err != nil {
		t.Fatalf("list activity logs: %v", err)
	}
	if total != 3 || len(items) != 3 {
		t.Fatalf("activity log result = %d item(s), total %d; want 3 items and total 3", len(items), total)
	}

	entries := make(map[string]models.ActivityLog, len(items))
	for _, entry := range items {
		if entry.EntityType != "university" || entry.EntityID != "audit001" {
			t.Errorf("activity identity = section %q, entity %q", entry.EntityType, entry.EntityID)
		}
		if entry.ActorEnterpriseID != "actor001" || entry.ActorName != "Audit Test Actor" {
			t.Errorf("activity actor = %q (%q); want Audit Test Actor (actor001)", entry.ActorName, entry.ActorEnterpriseID)
		}
		if entry.TargetName != "Updated University" || entry.UniversityID != "audit001" || entry.UniversityName != "Updated University" {
			t.Errorf("activity target = %q, university = %q (%q); want Updated University (audit001)", entry.TargetName, entry.UniversityID, entry.UniversityName)
		}
		if entry.ChangedAt.IsZero() {
			t.Errorf("%s activity timestamp is zero", entry.Action)
		}
		entries[entry.Action] = entry
		t.Logf("retrieved activity log: %+v", entry)
	}

	for _, action := range []string{actionCreate, actionUpdate, actionDelete} {
		if _, ok := entries[action]; !ok {
			t.Errorf("activity log is missing %s action", action)
		}
	}
	assertActivityChanges(t, entries[actionCreate], "name", nil, "Created University")
	assertActivityChanges(t, entries[actionUpdate], "name", "Created University", "Updated University")
	assertActivityChanges(t, entries[actionDelete], "deleted_at", nil, nil)
}

func assertActivityChanges(t *testing.T, entry models.ActivityLog, field string, oldValue, newValue any) {
	t.Helper()
	var changes map[string]map[string]any
	if err := json.Unmarshal(entry.Changes, &changes); err != nil {
		t.Fatalf("decode %s activity changes: %v", entry.Action, err)
	}
	change, ok := changes[field]
	if !ok {
		t.Fatalf("%s changes are missing field %q: %#v", entry.Action, field, changes)
	}
	if oldValue != nil && change["old"] != oldValue {
		t.Errorf("%s changes for %s old value = %#v; want %#v", entry.Action, field, change["old"], oldValue)
	}
	if oldValue == nil && change["old"] != nil {
		t.Errorf("%s changes for %s old value = %#v; want nil", entry.Action, field, change["old"])
	}
	if newValue != nil && change["new"] != newValue {
		t.Errorf("%s changes for %s new value = %#v; want %#v", entry.Action, field, change["new"], newValue)
	}
	if newValue == nil && field == "deleted_at" && change["new"] == nil {
		t.Errorf("%s changes for %s should include the soft-delete timestamp", entry.Action, field)
	}
}
