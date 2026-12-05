package universityservice

import (
	"testing"

	domain "centralize-directory/apps/app_directory/domain/university"
)

func TestUniversityVersionStartsAtOneAndIncrements(t *testing.T) {
	created := toModel(&domain.University{
		ID: "university-id", CreatedByEnterpriseName: "Example Partner",
	}, universityModel{}, "enterprise-id")
	if created.CreatedByEnterpriseName != "Example Partner" {
		t.Fatalf("created enterprise name = %q, want Example Partner", created.CreatedByEnterpriseName)
	}
	if created.UpdatedVersion != 1 {
		t.Fatalf("created version = %d, want 1", created.UpdatedVersion)
	}

	updated := toModel(&domain.University{ID: "university-id"}, universityModel{ID: "university-id", UpdatedVersion: 4}, "enterprise-id")
	if updated.UpdatedVersion != 5 {
		t.Fatalf("updated version = %d, want 5", updated.UpdatedVersion)
	}
	if got := toDomain(updated, "enterprise-id").UpdatedVersion; got != 5 {
		t.Fatalf("mapped version = %d, want 5", got)
	}
}
