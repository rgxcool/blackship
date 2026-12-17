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

	want := `Legacy import has imported course "Nursing" for "Example University" from the legacy directory`
	if got := response.Items[0].Message; got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}
}

func TestActivityLogBulkImportMessage(t *testing.T) {
	for changes, want := range map[string]string{
		`{"course_name":{"old":null,"new":"MBA"}}`: `Jordan Smith has imported course "MBA"`,
		`{"tuition_fee":{"old":{},"new":{"a":1}}}`: `Jordan Smith has imported course "MBA" — changed tuition_fee`,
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
