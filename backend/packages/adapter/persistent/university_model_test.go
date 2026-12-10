package persistent

import (
	"encoding/json"
	"testing"
)

func TestDirectoryDomainIncludesAllEnterpriseDetails(t *testing.T) {
	row := universityModel{
		CreatedByEnterpriseID: "owner",
		OwnershipType: jsonMap{
			"owner":   json.RawMessage(`"direct"`),
			"partner": json.RawMessage(`"dependent"`),
		},
		AgreementType: jsonMap{
			"owner":   json.RawMessage(`"owner-agreement"`),
			"partner": json.RawMessage(`"partner-agreement"`),
		},
	}

	university := toDirectoryDomain(row, "")
	if university.Details.OwnershipType != "direct" {
		t.Fatalf("default details ownership type = %q; want creator's direct slice", university.Details.OwnershipType)
	}
	if len(university.DetailsByEnterprise) != 2 {
		t.Fatalf("enterprise detail slices = %d; want 2", len(university.DetailsByEnterprise))
	}
	if got := university.DetailsByEnterprise["partner"].AgreementType; got != "partner-agreement" {
		t.Fatalf("partner agreement type = %q; want partner-agreement", got)
	}
}
