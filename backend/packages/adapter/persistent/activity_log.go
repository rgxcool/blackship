package persistent

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"models"
)

type ActivityLogRepository struct {
	pool *pgxpool.Pool
}

func NewActivityLogRepository(pool *pgxpool.Pool) *ActivityLogRepository {
	return &ActivityLogRepository{pool: pool}
}

func (r *ActivityLogRepository) List(ctx context.Context, filter models.ActivityLogFilter) ([]models.ActivityLog, int64, error) {
	where, args := activityLogWhere(filter)
	var total int64
	countErr := make(chan error, 1)
	go func(countArgs []any) {
		countErr <- r.pool.QueryRow(ctx, "SELECT count(*) FROM directory_log l"+where, countArgs...).Scan(&total)
	}(args)

	args = append(args, filter.Limit, (filter.Page-1)*filter.Limit)
	limitPlaceholder := len(args) - 1
	offsetPlaceholder := len(args)
	query := `SELECT l.log_id, l.entity_type, l.entity_id, l.action,
       COALESCE(l.actor_enterprise_id, ''),
              COALESCE(NULLIF(l.actor_user_name, ''), NULLIF(l.actor_enterprise_name, ''), NULLIF(l.actor_enterprise_id, ''), 'Unknown user'),
       l.actor_is_platform, COALESCE(l.actor_email, ''), COALESCE(l.actor_avatar, ''),
       COALESCE(NULLIF(eu.name, ''), NULLIF(c.course_name, ''), l.entity_id),
       COALESCE(pe.name, CASE WHEN l.owner_enterprise_id IS NULL THEN 'Asterconsult' ELSE '' END),
       l.university_id, COALESCE(u.name, ''), l.changes, l.changed_at
FROM directory_log l
LEFT JOIN university u ON u.university_id = l.university_id
LEFT JOIN university eu ON l.entity_type = 'university' AND eu.university_id = l.entity_id
LEFT JOIN course c ON l.entity_type = 'course' AND c.course_id = l.entity_id
LEFT JOIN enterprise pe ON pe.enterprise_id = l.owner_enterprise_id` + where +
		fmt.Sprintf(" ORDER BY l.changed_at DESC, l.log_id DESC LIMIT $%d OFFSET $%d", limitPlaceholder, offsetPlaceholder)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.ActivityLog, 0, filter.Limit)
	for rows.Next() {
		var item models.ActivityLog
		if err := rows.Scan(
			&item.ID,
			&item.EntityType,
			&item.EntityID,
			&item.Action,
			&item.ActorEnterpriseID,
			&item.ActorName,
			&item.ActorIsPlatform,
			&item.ActorEmail,
			&item.ActorAvatar,
			&item.TargetName,
			&item.PartnerName,
			&item.UniversityID,
			&item.UniversityName,
			&item.Changes,
			&item.ChangedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := <-countErr; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func activityLogWhere(filter models.ActivityLogFilter) (string, []any) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if filter.EntityType != "" {
		args = append(args, filter.EntityType)
		conditions = append(conditions, fmt.Sprintf("l.entity_type = $%d", len(args)))
	}
	if filter.Action != "" {
		args = append(args, filter.Action)
		conditions = append(conditions, fmt.Sprintf("l.action = $%d", len(args)))
	}
	if enterprise := strings.TrimSpace(filter.Enterprise); enterprise != "" {
		args = append(args, enterprise)
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf(
			"(strpos(lower(COALESCE(l.actor_user_name, '')), lower($%[1]d)) > 0 OR strpos(lower(COALESCE(l.actor_enterprise_name, '')), lower($%[1]d)) > 0 OR strpos(lower(COALESCE(l.actor_email, '')), lower($%[1]d)) > 0 OR strpos(lower(COALESCE(l.actor_enterprise_id, '')), lower($%[1]d)) > 0)",
			placeholder,
		))
	}
	if filter.StartDate != "" {
		args = append(args, filter.StartDate)
		conditions = append(conditions, fmt.Sprintf("l.changed_at >= $%d::date", len(args)))
	}
	if filter.EndDate != "" {
		args = append(args, filter.EndDate)
		conditions = append(conditions, fmt.Sprintf("l.changed_at < ($%d::date + INTERVAL '1 day')", len(args)))
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}
