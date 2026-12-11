package persistent

import (
	"testing"

	"models"
)

func TestUniversityVersionStartsAtOneAndIncrements(t *testing.T) {
	created := toModel(&models.University{
		ID: "university-id", CreatedByEnterpriseName: "Example Partner",
	}, universityModel{}, "enterprise-id")
	if created.CreatedByEnterpriseName != "Example Partner" {
		t.Fatalf("created enterprise name = %q, want Example Partner", created.CreatedByEnterpriseName)
	}
	if created.UpdatedVersion != 1 {
		t.Fatalf("created version = %d, want 1", created.UpdatedVersion)
	}

	updated := toModel(&models.University{ID: "university-id"}, universityModel{ID: "university-id", UpdatedVersion: 4}, "enterprise-id")
	if updated.UpdatedVersion != 5 {
		t.Fatalf("updated version = %d, want 5", updated.UpdatedVersion)
	}
	if got := toDomain(updated, "enterprise-id").UpdatedVersion; got != 5 {
		t.Fatalf("mapped version = %d, want 5", got)
	}
}

func TestUniversityUpdatePreservesAsterconsultFlag(t *testing.T) {
	tests := []struct {
		name    string
		version int64
		old     bool
		new     bool
	}{
		{name: "false remains false", version: 1, old: false, new: true},
		{name: "true remains true", version: 1, old: true, new: false},
		{name: "zero-version record remains unchanged", old: false, new: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated := toModel(
				&models.University{ID: "university-id", IsAsterconsult: tt.new},
				universityModel{ID: "university-id", UpdatedVersion: tt.version, IsAsterconsult: tt.old},
				"enterprise-id",
			)
			if updated.IsAsterconsult != tt.old {
				t.Fatalf("updated is_asterconsult = %t, want existing value %t", updated.IsAsterconsult, tt.old)
			}
		})
	}
}
