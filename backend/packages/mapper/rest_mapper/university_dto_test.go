package rest_mapper

import (
	"testing"

	"models"
)

func TestUniversityResponseIncludesAllEnterpriseDetails(t *testing.T) {
	var response UniversityResponse
	response.FromModel(&models.University{
		ID: "university-id",
		DetailsByEnterprise: map[string]models.EnterpriseDetails{
			"enterprise-a": {AgreementType: "direct"},
			"enterprise-b": {AgreementType: "partner"},
		},
	})

	if len(response.DetailsByEnterprise) != 2 {
		t.Fatalf("response detail slices = %d; want 2", len(response.DetailsByEnterprise))
	}
	if got := response.DetailsByEnterprise["enterprise-b"].AgreementType; got != "partner" {
		t.Fatalf("enterprise-b agreement type = %q; want partner", got)
	}
}
