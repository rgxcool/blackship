package integration

import (
	"adapter/persistent"
	"os"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"

	uhttp "directory/api_handler/private/university"
	app "directory/interactor/university_interactor"
	pg "directory/service/university_service"
	applogger "pkg/infrastructure/logger"
)

func TestUniversitySmoke(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}

	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("cannot connect to database: %v", err)
	}

	_, api := humatest.New(t)
	uhttp.RegisterRoute(api, uhttp.NewController(app.NewInteractor(pg.NewStore(persistent.NewUniversityRepository(db)), applogger.NewNop())))

	// 1. list works on any database and returns the paging wrapper
	resp := api.Get("/universities", "X-Enterprise-ID: smoketest0000001")
	if resp.Code != 200 {
		t.Fatalf("list: want 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"items"`) {
		t.Fatalf("list: unexpected body: %s", resp.Body.String())
	}

	// 2. an unknown ID is a clean 404, not a 500
	resp = api.Get("/universities/doesnotexist", "X-Enterprise-ID: smoketest0000001")
	if resp.Code != 404 {
		t.Fatalf("get missing: want 404, got %d: %s", resp.Code, resp.Body.String())
	}

	// 3. a create that breaks a foreign key is a clean 422, not a 500
	resp = api.Post("/universities", "X-Enterprise-ID: smoketest0000001",
		map[string]any{"name": "Smoke Test University", "country_iso": "ZZZ"})
	if resp.Code != 422 {
		t.Fatalf("create with unknown refs: want 422, got %d: %s", resp.Code, resp.Body.String())
	}
}
