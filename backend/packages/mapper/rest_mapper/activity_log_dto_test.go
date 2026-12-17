package rest_mapper

import (
	"testing"

	"models"
)

func TestActivityLogResponseIncludesPartnerName(t *testing.T) {
	response := ToActivityLogListResponse([]models.ActivityLog{{
		ActorName:   "Jordan Smith",
		PartnerName: "Example Partner",
	}}, 1, 1, 20)

	if got := response.Items[0].PartnerName; got != "Example Partner" {
		t.Fatalf("partner name = %q, want Example Partner", got)
	}
}

func TestActivityLogImportMessage(t *testing.T) {
	response := ToActivityLogListResponse([]models.ActivityLog{{
		Action:         "IMPORT",
		ActorName:      "Legacy import",
		EntityType:     "course",
		TargetName:     "Nursing",
		UniversityName: "Example University",
	}}, 1, 1, 20)

	want := `The legacy directory imported the course "Nursing" (at the university "Example University").`
	if got := response.Items[0].Message; got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}
}

func TestActivityLogBulkImportMessage(t *testing.T) {
	for changes, want := range map[string]string{
		`{"course_name":{"old":null,"new":"MBA"}}`: `Jordan Smith imported the course "MBA".`,
		`{"tuition_fee":{"old":{},"new":{"a":1}}}`: `Jordan Smith imported changes to the course "MBA" (fields changed: tuition fee).`,
	} {
		response := ToActivityLogListResponse([]models.ActivityLog{{
			Action: "IMPORT", ActorName: "Jordan Smith", EntityType: "course",
			TargetName: "MBA", Changes: []byte(changes),
		}}, 1, 1, 20)
		if got := response.Items[0].Message; got != want {
			t.Fatalf("message = %q, want %q", got, want)
		}
	}
}

func TestActivityLogActionMessages(t *testing.T) {
	for _, test := range []struct {
		name  string
		entry models.ActivityLog
		want  string
	}{
		{
			name:  "create",
			entry: models.ActivityLog{Action: "CREATE", ActorName: "Jordan Smith", EntityType: "course", TargetName: "MBA"},
			want:  `Jordan Smith created the course "MBA".`,
		},
		{
			name:  "update",
			entry: models.ActivityLog{Action: "UPDATE", ActorName: "Jordan Smith", EntityType: "course", TargetName: "MBA", Changes: []byte(`{"course_name":{"old":"MBA","new":"Executive MBA"}}`)},
			want:  `Jordan Smith updated the course "MBA" (fields changed: course name).`,
		},
		{
			name:  "status update",
			entry: models.ActivityLog{Action: "UPDATE", ActorName: "Jordan Smith", EntityType: "university", TargetName: "Example University", Changes: []byte(`{"status":{"old":"Draft","new":"Published"}}`)},
			want:  `Jordan Smith changed the status of the university "Example University" from Draft to Published.`,
		},
		{
			name:  "delete",
			entry: models.ActivityLog{Action: "DELETE", ActorName: "Jordan Smith", EntityType: "course", TargetName: "MBA"},
			want:  `Jordan Smith deleted the course "MBA".`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := ToActivityLogListResponse([]models.ActivityLog{test.entry}, 1, 1, 20)
			if got := response.Items[0].Message; got != test.want {
				t.Fatalf("message = %q, want %q", got, test.want)
			}
		})
	}
}
