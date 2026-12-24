package persistent

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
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
	query := r.db.WithContext(ctx).Model(&directoryLogModel{})
	if filter.EntityType != "" {
		query = query.Where("entity_type = ?", filter.EntityType)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}
	if enterprise := strings.TrimSpace(filter.Enterprise); enterprise != "" {
		pattern := activityLogSearchPattern(enterprise)
		query = query.Where(`COALESCE(actor_user_name, '') ILIKE ? ESCAPE E'\\' OR COALESCE(actor_enterprise_name, '') ILIKE ? ESCAPE E'\\' OR
			COALESCE(actor_email, '') ILIKE ? ESCAPE E'\\' OR COALESCE(actor_enterprise_id, '') ILIKE ? ESCAPE E'\\'`, pattern, pattern, pattern, pattern)
	}
	if filter.StartDate != "" {
		query = query.Where("changed_at >= ?::date", filter.StartDate)
	}
	if filter.EndDate != "" {
		query = query.Where("changed_at < (?::date + INTERVAL '1 day')", filter.EndDate)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count activity logs: %w", err)
	}
	var records []directoryLogModel
	if err := query.Order("changed_at DESC").Order("log_id DESC").Limit(filter.Limit).
		Offset((filter.Page - 1) * filter.Limit).Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("list activity logs: %w", err)
	}
	items, err := r.activityLogItems(ctx, records)
	if err != nil {
		return nil, 0, fmt.Errorf("enrich activity logs: %w", err)
	}
	return items, total, nil
}

func activityLogSearchPattern(value string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
	return "%" + escaped + "%"
}

func (r *ActivityLogRepository) activityLogItems(ctx context.Context, records []directoryLogModel) ([]models.ActivityLog, error) {
	items := make([]models.ActivityLog, len(records))
	if len(records) == 0 {
		return items, nil
	}

	universityIDs, courseIDs, enterpriseIDs := map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}
	sourceUniversityIDs := make([]string, len(records))
	sourceEnterpriseIDs := make([]string, len(records))
	for i, record := range records {
		universityIDs[record.UniversityID] = struct{}{}
		if record.EntityType == "university" {
			universityIDs[record.EntityID] = struct{}{}
		} else if record.EntityType == "course" {
			courseIDs[record.EntityID] = struct{}{}
		}
		if record.OwnerEnterpriseID != nil {
			enterpriseIDs[*record.OwnerEnterpriseID] = struct{}{}
		}
		var sourceUniversity, sourceEnterprise struct {
			New string `json:"new"`
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(record.Changes.V, &fields) == nil {
			_ = json.Unmarshal(fields["source_university_id"], &sourceUniversity)
			_ = json.Unmarshal(fields["source_enterprise_id"], &sourceEnterprise)
		}
		sourceUniversityIDs[i] = sourceUniversity.New
		sourceEnterpriseIDs[i] = sourceEnterprise.New
		if sourceUniversity.New != "" {
			universityIDs[sourceUniversity.New] = struct{}{}
		}
		if sourceEnterprise.New != "" {
			enterpriseIDs[sourceEnterprise.New] = struct{}{}
		}
	}

	uniNames := make(map[string]activityUniversityName)
	if ids := sortedKeys(universityIDs); len(ids) > 0 {
		var universities []activityUniversityName
		if err := r.db.WithContext(ctx).Unscoped().Model(&universityModel{}).
			Select("university_id, name, created_by_enterprise_id, created_by_enterprise_name").
			Where("university_id IN ?", ids).Find(&universities).Error; err != nil {
			return nil, err
		}
		for _, university := range universities {
			uniNames[university.ID] = university
		}
	}
	courseNames := make(map[string]string)
	if ids := sortedKeys(courseIDs); len(ids) > 0 {
		var courses []struct {
			ID   string `gorm:"column:course_id"`
			Name string `gorm:"column:course_name"`
		}
		if err := r.db.WithContext(ctx).Table("course").Select("course_id, course_name").
			Where("course_id IN ?", ids).Find(&courses).Error; err != nil {
			return nil, err
		}
		for _, course := range courses {
			courseNames[course.ID] = course.Name
		}
	}
	enterpriseNames := make(map[string]string)
	if ids := sortedKeys(enterpriseIDs); len(ids) > 0 {
		var enterprises []struct {
			ID   string `gorm:"column:enterprise_id"`
			Name string `gorm:"column:name"`
		}
		if err := r.db.WithContext(ctx).Table("enterprise").Select("enterprise_id, name").
			Where("enterprise_id IN ?", ids).Find(&enterprises).Error; err != nil {
			return nil, err
		}
		for _, enterprise := range enterprises {
			enterpriseNames[enterprise.ID] = enterprise.Name
		}
	}

	for i, record := range records {
		item := models.ActivityLog{
			ID: record.ID, EntityType: record.EntityType, EntityID: record.EntityID, Action: record.Action,
			ActorIsPlatform: record.ActorIsPlatform, UniversityID: record.UniversityID,
			Changes: record.Changes.V, ChangedAt: record.ChangedAt,
		}
		if record.ActorEnterpriseID != nil {
			item.ActorEnterpriseID = *record.ActorEnterpriseID
		}
		item.ActorName = firstNonBlank(deref(record.ActorUserName), deref(record.ActorEnterpriseName), item.ActorEnterpriseID, "Unknown user")
		item.ActorEmail = deref(record.ActorEmail)
		item.ActorAvatar = deref(record.ActorAvatar)
		if university, ok := uniNames[record.UniversityID]; ok {
			item.UniversityName = university.Name
		}
		item.TargetName = record.EntityID
		if record.EntityType == "university" {
			if university, ok := uniNames[record.EntityID]; ok && strings.TrimSpace(university.Name) != "" {
				item.TargetName = university.Name
			}
		} else if record.EntityType == "course" {
			if name := strings.TrimSpace(courseNames[record.EntityID]); name != "" {
				item.TargetName = name
			}
		}
		if record.OwnerEnterpriseID == nil {
			item.PartnerName = "Asterconsult"
		} else {
			item.PartnerName = enterpriseNames[*record.OwnerEnterpriseID]
		}
		sourcePartnerName := ""
		if university, ok := uniNames[sourceUniversityIDs[i]]; ok {
			sourcePartnerName = strings.TrimSpace(university.CreatedByEnterpriseName)
			if sourcePartnerName == "" && university.CreatedByEnterpriseID != nil {
				sourcePartnerName = enterpriseNames[*university.CreatedByEnterpriseID]
			}
		}
		if sourcePartnerName == "" {
			sourcePartnerName = enterpriseNames[sourceEnterpriseIDs[i]]
		}
		item.Changes = withCopySourcePartner(item.Action, item.Changes, sourcePartnerName)
		items[i] = item
	}
	return items, nil
}

type activityUniversityName struct {
	ID                      string  `gorm:"column:university_id"`
	Name                    string  `gorm:"column:name"`
	CreatedByEnterpriseID   *string `gorm:"column:created_by_enterprise_id"`
	CreatedByEnterpriseName string  `gorm:"column:created_by_enterprise_name"`
}

func sortedKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		if key != "" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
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
