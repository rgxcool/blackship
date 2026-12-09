package rest_mapper

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"models"
)

func TestActivityLogListRequestToFilterIncludesSearchFilters(t *testing.T) {
	request := ActivityLogListRequest{
		Page:       2,
		Limit:      10,
		EntityType: "university",
		Action:     "DELETE",
		Enterprise: "North College",
		StartDate:  "2026-12-01",
		EndDate:    "2026-12-09",
	}

	want := models.ActivityLogFilter{
		Page:       2,
		Limit:      10,
		EntityType: "university",
		Action:     "DELETE",
		Enterprise: "North College",
		StartDate:  "2026-12-01",
		EndDate:    "2026-12-09",
	}
	if got := request.ToFilter(); got != want {
		t.Fatalf("request filter = %#v; want %#v", got, want)
	}
}

func TestActivityLogMessageIncludesActorAndPastTenseAction(t *testing.T) {
	changes := json.RawMessage(`{"name":{"old":"Old","new":"New"},"status":{"old":"DRAFT","new":"PUBLISHED"}}`)
	tests := []struct {
		name  string
		entry models.ActivityLog
		want  string
	}{
		{
			name: "creates a course",
			entry: models.ActivityLog{
				Action:     "CREATE",
				EntityType: "course",
				ActorName:  "Kaplan",
				TargetName: "Master of Data Science",
			},
			want: `Kaplan has created course "Master of Data Science"`,
		},
		{
			name: "updates a course",
			entry: models.ActivityLog{
				Action:     "UPDATE",
				EntityType: "course",
				ActorName:  "Kaplan",
				TargetName: "Master of Data Science",
				Changes:    changes,
			},
			want: `Kaplan has updated course "Master of Data Science" — changed name, status`,
		},
		{
			name: "deletes a course",
			entry: models.ActivityLog{
				Action:     "DELETE",
				EntityType: "course",
				ActorName:  "Kaplan",
				TargetName: "Master of Data Science",
			},
			want: `Kaplan has deleted course "Master of Data Science"`,
		},
		{
			name: "creates a university",
			entry: models.ActivityLog{
				Action:     "CREATE",
				EntityType: "university",
				ActorName:  "IDP Education",
				TargetName: "Harbour City Test University",
			},
			want: `IDP Education has created university "Harbour City Test University"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := activityLogMessage(test.entry); got != test.want {
				t.Errorf("activityLogMessage() = %q; want %q", got, test.want)
			}
		})
	}
}

func TestActivityLogListResponseIncludesReadableChangeSummary(t *testing.T) {
	changes := json.RawMessage(`{"name":{"old":"Old","new":"New"},"status":{"old":"DRAFT","new":"PUBLISHED"}}`)
	entry := models.ActivityLog{
		ID:         17,
		EntityType: "course",
		EntityID:   "course-id",
		Action:     "UPDATE",
		ActorName:  "Example user",
		TargetName: "Example course",
		Changes:    changes,
		ChangedAt:  time.Date(2026, 12, 9, 12, 13, 0, 0, time.UTC),
	}

	result := ToActivityLogListResponse([]models.ActivityLog{entry}, 21, 2, 10)
	if !result.HasNext || !result.HasPrevious {
		t.Fatalf("pagination flags = has_next %v, has_previous %v; want both true", result.HasNext, result.HasPrevious)
	}
	if len(result.Items) != 1 || !strings.Contains(result.Items[0].Message, "changed name, status") {
		t.Fatalf("activity message = %#v; want sorted changed fields", result.Items)
	}
	if result.Items[0].TargetName != "Example course" || string(result.Items[0].Changes) != string(changes) {
		t.Fatalf("mapped activity entry lost target or changes: %#v", result.Items[0])
	}
}
