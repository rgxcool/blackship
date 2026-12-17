package persistent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"models"

	"github.com/jackc/pgx/v5"
	"gorm.io/gorm"
)

const (
	actionCreate = "CREATE"
	actionUpdate = "UPDATE"
	actionDelete = "DELETE"
)

// snapshotSQL reads and locks the row before it is changed.
// table is always a constant from this package ("university" or "course").
func snapshotSQL(table string) string {
	return fmt.Sprintf("SELECT to_jsonb(t)::text FROM %[1]s t WHERE %[1]s_id = $1 FOR UPDATE", table)
}

func logSQL(table string) string {
	return fmt.Sprintf(`
WITH cur AS (
    SELECT to_jsonb(t) AS n FROM %[1]s t WHERE %[1]s_id = $1
), d AS (
    SELECT n, coalesce((
        SELECT jsonb_object_agg(k, jsonb_build_object('old', $3::jsonb->k, 'new', n->k))
        FROM jsonb_object_keys(n) AS k
        WHERE k NOT IN ('created_at', 'updated_at', 'updated_version', 'match_key', 'match_text')
          AND (($2::text = 'CREATE' AND $3::jsonb IS NULL)
               OR ($3::jsonb IS NOT NULL AND ($3::jsonb->k) IS DISTINCT FROM (n->k)))), '{}') AS diff
    FROM cur
)
INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
    owner_enterprise_id, actor_enterprise_id, actor_enterprise_name, actor_is_platform, actor_user_name, actor_email, actor_avatar, changes)
SELECT '%[1]s', $1, n->>'university_id', CASE WHEN $9::boolean AND $2::text <> 'DELETE' THEN 'IMPORT' ELSE $2::text END, (n->>'updated_version')::bigint,
    n->>'created_by_enterprise_id', nullif($4::text, ''),
    (SELECT name FROM enterprise WHERE enterprise_id = $4::text), $5::boolean, nullif($6::text, ''),
    nullif($7::text, ''), nullif($8::text, ''), diff
FROM d
WHERE $2::text <> 'UPDATE' OR diff <> '{}'`, table)
}

// For GORM. Call these only with a transaction.
func gormSnapshot(tx *gorm.DB, table, id string) (*string, error) {
	var old string
	err := tx.Statement.ConnPool.QueryRowContext(tx.Statement.Context, snapshotSQL(table), id).Scan(&old)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // the write itself reports "not found"
	}
	if err != nil {
		return nil, err
	}
	return &old, nil
}

func gormLog(tx *gorm.DB, table, id, action string, old *string, actor string, platform bool) error {
	who := models.ActorFrom(tx.Statement.Context)
	if who.IsAdmin {
		actor, platform = "", true
	}
	_, err := tx.Statement.ConnPool.ExecContext(tx.Statement.Context, logSQL(table), id, action, old, actor, platform,
		who.Name, who.Email, who.Avatar, who.BulkImport)
	return err
}

// For pgx.
func pgxSnapshot(ctx context.Context, tx pgx.Tx, table, id string) (*string, error) {
	var old string
	err := tx.QueryRow(ctx, snapshotSQL(table), id).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &old, nil
}

func pgxLog(ctx context.Context, tx pgx.Tx, table, id, action string, old *string, actor string, platform bool) error {
	who := models.ActorFrom(ctx)
	if who.IsAdmin {
		actor, platform = "", true
	}
	_, err := tx.Exec(ctx, logSQL(table), id, action, old, actor, platform, who.Name, who.Email, who.Avatar, who.BulkImport)
	return err
}
