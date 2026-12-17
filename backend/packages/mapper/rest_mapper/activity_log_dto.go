package rest_mapper

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"models"
)

type ActivityLogListRequest struct {
	Page       int    `query:"page" default:"1" minimum:"1" doc:"Page number, starting at 1"`
	Limit      int    `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Number of log entries per page"`
	EntityType string `query:"entity_type" enum:"university,course" doc:"Filter by logged section"`
	Action     string `query:"action" enum:"CREATE,UPDATE,DELETE,IMPORT" doc:"Filter by database action"`
	Enterprise string `query:"enterprise" doc:"Filter by enterprise name or ID"`
	StartDate  string `query:"start_date" format:"date" doc:"Include entries from this date"`
	EndDate    string `query:"end_date" format:"date" doc:"Include entries through this date"`
}

func (r ActivityLogListRequest) ToFilter() models.ActivityLogFilter {
	return models.ActivityLogFilter{
		Page:       r.Page,
		Limit:      r.Limit,
		EntityType: r.EntityType,
		Action:     r.Action,
		Enterprise: r.Enterprise,
		StartDate:  r.StartDate,
		EndDate:    r.EndDate,
	}
}

type ActivityLogItem struct {
	ID                int64           `json:"id"`
	EntityType        string          `json:"entity_type"`
	EntityID          string          `json:"entity_id"`
	Action            string          `json:"action"`
	ActorEnterpriseID string          `json:"actor_enterprise_id,omitempty"`
	ActorName         string          `json:"actor_name"`
	ActorIsPlatform   bool            `json:"actor_is_platform"`
	ActorEmail        string          `json:"actor_email,omitempty"`
	ActorAvatar       string          `json:"actor_avatar,omitempty"`
	TargetName        string          `json:"target_name"`
	PartnerName       string          `json:"partner_name,omitempty"`
	UniversityID      string          `json:"university_id"`
	UniversityName    string          `json:"university_name,omitempty"`
	Message           string          `json:"message"`
	Changes           json.RawMessage `json:"changes"`
	ChangedAt         time.Time       `json:"changed_at"`
}

type ActivityLogListResponse struct {
	Items       []ActivityLogItem `json:"items"`
	Total       int64             `json:"total"`
	Page        int               `json:"page"`
	Limit       int               `json:"limit"`
	HasNext     bool              `json:"has_next"`
	HasPrevious bool              `json:"has_previous"`
}

func ToActivityLogListResponse(entries []models.ActivityLog, total int64, page, limit int) ActivityLogListResponse {
	items := make([]ActivityLogItem, 0, len(entries))
	for _, entry := range entries {
		items = append(items, ActivityLogItem{
			ID:                entry.ID,
			EntityType:        entry.EntityType,
			EntityID:          entry.EntityID,
			Action:            entry.Action,
			ActorEnterpriseID: entry.ActorEnterpriseID,
			ActorName:         entry.ActorName,
			ActorIsPlatform:   entry.ActorIsPlatform,
			ActorEmail:        entry.ActorEmail,
			ActorAvatar:       entry.ActorAvatar,
			TargetName:        entry.TargetName,
			PartnerName:       entry.PartnerName,
			UniversityID:      entry.UniversityID,
			UniversityName:    entry.UniversityName,
			Message:           activityLogMessage(entry),
			Changes:           entry.Changes,
			ChangedAt:         entry.ChangedAt.UTC(),
		})
	}
	return ActivityLogListResponse{
		Items:       items,
		Total:       total,
		Page:        page,
		Limit:       limit,
		HasNext:     int64(page*limit) < total,
		HasPrevious: page > 1 && total > 0,
	}
}

// legacyImporter is the user name written by the legacy SQL import.
const legacyImporter = "Legacy import"

func activityLogMessage(entry models.ActivityLog) string {
	action := strings.ToUpper(strings.TrimSpace(entry.Action))
	var verb string
	switch action {
	case "CREATE":
		verb = "created"
	case "UPDATE":
		verb = "updated"
	case "DELETE":
		verb = "deleted"
	case "IMPORT":
		verb = "imported"
	default:
		verb = strings.ToLower(strings.TrimSpace(entry.Action))
	}
	actorName := strings.TrimSpace(entry.ActorName)
	if actorName == "" {
		actorName = "Unknown user"
	}
	message := fmt.Sprintf("%s has %s %s %q", actorName, verb, entry.EntityType, entry.TargetName)
	if action == "IMPORT" && entry.EntityType == "course" && entry.UniversityName != "" {
		message = fmt.Sprintf("%s for %q", message, entry.UniversityName)
	}
	if action == "IMPORT" && actorName == legacyImporter {
		return message + " from the legacy directory"
	}
	if action != "UPDATE" && action != "IMPORT" {
		return message
	}
	var changes map[string]struct {
		Old any `json:"old"`
	}
	if json.Unmarshal(entry.Changes, &changes) != nil || len(changes) == 0 {
		return message
	}
	updated := false
	fields := make([]string, 0, len(changes))
	for field, change := range changes {
		fields = append(fields, field)
		updated = updated || change.Old != nil
	}
	// An imported new record has no old values, so there is nothing to list.
	if action == "IMPORT" && !updated {
		return message
	}
	sort.Strings(fields)
	return fmt.Sprintf("%s — changed %s", message, strings.Join(fields, ", "))
}
