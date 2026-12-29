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
	Action     string `query:"action" enum:"CREATE,UPDATE,DELETE,IMPORT,COPY" doc:"Filter by database action"`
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
	verb := strings.ToLower(strings.TrimSpace(entry.Action))
	switch action {
	case "CREATE":
		verb = "created"
	case "UPDATE":
		verb = "updated"
	case "DELETE":
		verb = "deleted"
	case "IMPORT":
		verb = "imported"
	}
	actorName := strings.TrimSpace(entry.ActorName)
	if actorName == "" {
		actorName = "Unknown user"
	}
	legacyImport := action == "IMPORT" && actorName == legacyImporter
	if legacyImport {
		actorName = "The legacy directory"
	}
	if action == "COPY" {
		return copyMessage(actorName, entry)
	}
	entity := strings.ToLower(strings.TrimSpace(entry.EntityType))
	targetName := entry.TargetName
	if strings.TrimSpace(targetName) == "" {
		targetName = "Untitled"
	}
	message := fmt.Sprintf("%s %s the %s %q", actorName, verb, entity, targetName)
	if action == "IMPORT" && !legacyImport {
		var changes map[string]struct {
			Old any `json:"old"`
		}
		if json.Unmarshal(entry.Changes, &changes) == nil && len(changes) > 0 {
			updated := false
			fields := make([]string, 0, len(changes))
			for field, change := range changes {
				fields = append(fields, strings.ReplaceAll(field, "_", " "))
				updated = updated || change.Old != nil
			}
			if updated {
				message = fmt.Sprintf("%s imported changes to the %s %q", actorName, entity, targetName)
				sort.Strings(fields)
				message += fmt.Sprintf(" (fields changed: %s)", strings.Join(fields, ", "))
			}
		}
	}
	if action == "UPDATE" {
		var changes map[string]struct {
			Old any `json:"old"`
			New any `json:"new"`
		}
		if json.Unmarshal(entry.Changes, &changes) == nil {
			if change, ok := changes["status"]; len(changes) == 1 && ok {
				message = fmt.Sprintf("%s changed the status of the %s %q from %s to %s", actorName, entity, targetName, displayActivityValue(change.Old), displayActivityValue(change.New))
			} else if len(changes) > 0 {
				fields := make([]string, 0, len(changes))
				for field := range changes {
					fields = append(fields, strings.ReplaceAll(field, "_", " "))
				}
				sort.Strings(fields)
				message += fmt.Sprintf(" (fields changed: %s)", strings.Join(fields, ", "))
			}
		}
	}
	if entity == "course" && entry.UniversityName != "" {
		message += fmt.Sprintf(" (at the university %q)", entry.UniversityName)
	}
	return message + "."
}

// copyMessage describes one copy of a university to Asterconsult.
func copyMessage(actor string, entry models.ActivityLog) string {
	var changes map[string]struct {
		New json.RawMessage `json:"new"`
	}
	_ = json.Unmarshal(entry.Changes, &changes) // unreadable changes read as "nothing listed"
	count := func(field string) int {
		var names []string
		_ = json.Unmarshal(changes[field].New, &names)
		return len(names)
	}
	courses := func(n int, kind string) string {
		if n == 1 {
			return fmt.Sprintf("1 %scourse", kind)
		}
		return fmt.Sprintf("%d %scourses", n, kind)
	}
	name := strings.TrimSpace(entry.TargetName)
	if name == "" {
		name = "Untitled"
	}
	var partner string
	_ = json.Unmarshal(changes["source_partner"].New, &partner)
	partner = strings.TrimSpace(partner)
	withPartner := func(message string) string {
		if partner != "" {
			message += " from " + partner
		}
		return message + "."
	}
	added, updated := count("courses_added"), count("courses_updated")

	if _, created := changes["university_created"]; created {
		if added == 0 {
			return withPartner(fmt.Sprintf("%s copied the university %s to Asterconsult", actor, name))
		}
		return withPartner(fmt.Sprintf("%s copied the university %s with %s to Asterconsult", actor, name, courses(added, "")))
	}

	universityChanged := false
	for field := range changes {
		if !strings.HasPrefix(field, "course") && !strings.HasPrefix(field, "source_") {
			universityChanged = true
		}
	}
	var what []string
	if updated > 0 {
		what = append(what, courses(updated, ""))
	}
	if universityChanged {
		what = append(what, "the university details")
	}
	switch {
	case added == 0 && len(what) == 0: // the admin only confirmed values
		return fmt.Sprintf("%s confirmed the details of %s in Asterconsult.", actor, name)
	case added == 0:
		return withPartner(fmt.Sprintf("%s updated %s of %s in Asterconsult", actor, strings.Join(what, " and "), name))
	case len(what) == 0:
		return withPartner(fmt.Sprintf("%s copied %s to %s in Asterconsult", actor, courses(added, "additional "), name))
	}
	return withPartner(fmt.Sprintf("%s copied %s to %s in Asterconsult and updated %s", actor, courses(added, "additional "), name, strings.Join(what, " and ")))
}

func displayActivityValue(value any) string {
	if value == nil || value == "" {
		return "empty"
	}
	return fmt.Sprint(value)
}
