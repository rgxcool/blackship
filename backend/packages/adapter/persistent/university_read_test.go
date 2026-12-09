package persistent

import (
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDirectoryVisibilityDoesNotFilterDrafts(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: "host=localhost user=postgres dbname=postgres sslmode=disable",
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}

	var university universityModel
	query := db.Model(&universityModel{}).
		Scopes(directoryVisible).
		Where("university_id = ?", "draft-university").
		Take(&university)
	if query.Error != nil {
		t.Fatalf("build university read query: %v", query.Error)
	}
	if strings.Contains(strings.ToLower(query.Statement.SQL.String()), "status") {
		t.Fatalf("platform directory read still filters draft status: %s", query.Statement.SQL.String())
	}
}

func TestUniversityWriteVisibilityStillScopesDrafts(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: "host=localhost user=postgres dbname=postgres sslmode=disable",
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}

	var university universityModel
	query := db.Model(&universityModel{}).
		Scopes(writableBy("enterprise-id")).
		Where("university_id = ?", "draft-university").
		Take(&university)
	if query.Error != nil {
		t.Fatalf("build university write query: %v", query.Error)
	}
	where := strings.ToLower(query.Statement.SQL.String())
	if !strings.Contains(where, "created_by_enterprise_id") || !strings.Contains(where, "status") {
		t.Fatalf("university write query lost creator/draft scope: %s", query.Statement.SQL.String())
	}
}
