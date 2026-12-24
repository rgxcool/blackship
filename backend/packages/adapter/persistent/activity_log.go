package persistent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"models"
)

type ActivityLogRepository struct {
	db *gorm.DB
}

func NewActivityLogRepository(db *gorm.DB) *ActivityLogRepository {
	return &ActivityLogRepository{db: db}
}

func (r *ActivityLogRepository) List(ctx context.Context, filter models.ActivityLogFilter) ([]models.ActivityLog, int64, error) {
	where, args := activityLogWhere(filter)
	var total int64
	countErr := make(chan error, 1)
	go func(countArgs []any) {
		countErr <- r.db.WithContext(ctx).Raw("SELECT count(*) FROM directory_log l"+where, countArgs...).Row().Scan(&total)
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
       l.university_id, COALESCE(u.name, ''), l.changes, l.changed_at,
       COALESCE(NULLIF(source_u.created_by_enterprise_name, ''), source_e.name, '')
FROM directory_log l
LEFT JOIN university u ON u.university_id = l.university_id
LEFT JOIN university eu ON l.entity_type = 'university' AND eu.university_id = l.entity_id
LEFT JOIN course c ON l.entity_type = 'course' AND c.course_id = l.entity_id
LEFT JOIN enterprise pe ON pe.enterprise_id = l.owner_enterprise_id
LEFT JOIN university source_u ON source_u.university_id = l.changes #>> '{source_university_id,new}'
LEFT JOIN enterprise source_e ON source_e.enterprise_id = COALESCE(
	NULLIF(l.changes #>> '{source_enterprise_id,new}', ''), source_u.created_by_enterprise_id)` + where +
		fmt.Sprintf(" ORDER BY l.changed_at DESC, l.log_id DESC LIMIT $%d OFFSET $%d", limitPlaceholder, offsetPlaceholder)

	rows, err := r.db.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		<-countErr
		return nil, 0, fmt.Errorf("list activity logs: %w", err)
	}
	defer rows.Close()

	items := make([]models.ActivityLog, 0, filter.Limit)
	for rows.Next() {
		var item models.ActivityLog
		var sourcePartnerName string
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
			(*[]byte)(&item.Changes),
			&item.ChangedAt,
			&sourcePartnerName,
		); err != nil {
			<-countErr
			return nil, 0, fmt.Errorf("scan activity log: %w", err)
		}
		item.Changes = withCopySourcePartner(item.Action, item.Changes, sourcePartnerName)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		<-countErr
		return nil, 0, fmt.Errorf("list activity logs: %w", err)
	}
	if err := <-countErr; err != nil {
		return nil, 0, fmt.Errorf("count activity logs: %w", err)
	}
	return items, total, nil
}

func withCopySourcePartner(action string, changes json.RawMessage, partnerName string) json.RawMessage {
	partnerName = strings.TrimSpace(partnerName)
	if action != "COPY" || partnerName == "" {
		return changes
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(changes, &fields); err != nil || fields == nil {
		return changes
	}
	var partnerChange map[string]json.RawMessage
	if raw, ok := fields["source_partner"]; ok {
		if err := json.Unmarshal(raw, &partnerChange); err != nil {
			return changes
		}
	}
	var existing string
	if err := json.Unmarshal(partnerChange["new"], &existing); err == nil && strings.TrimSpace(existing) != "" {
		return changes
	}
	if partnerChange == nil {
		partnerChange = map[string]json.RawMessage{}
	}
	encodedName, err := json.Marshal(partnerName)
	if err != nil {
		return changes
	}
	partnerChange["new"] = encodedName
	encodedChange, err := json.Marshal(partnerChange)
	if err != nil {
		return changes
	}
	fields["source_partner"] = encodedChange
	updated, err := json.Marshal(fields)
	if err != nil {
		return changes
	}
	return updated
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
