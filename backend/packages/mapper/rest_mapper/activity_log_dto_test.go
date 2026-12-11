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
