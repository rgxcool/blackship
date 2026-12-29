package integration

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"adapter/persistent"
	"common/domainerror"
	"models"
)

// Runs against the seed data (make seed): enterprise ent0000000000001 owns
// course crs0000000000001 at university uni0000000000001.
func TestCourseRepositoryAgainstPostgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo := persistent.NewCourseRepository(db)
	owner := models.Viewer{EnterpriseID: "ent0000000000001"}

	got, err := repo.Get(ctx, owner, "crs0000000000001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.IntakeMonths) == 0 || got.CreatedAt.IsZero() {
		t.Fatalf("get: text[] or timestamps not scanned: %+v", got)
	}
	if !json.Valid(got.TuitionFee) || len(got.TuitionFee) == 0 {
		t.Fatalf("get: private jsonb not scanned: %q", got.TuitionFee)
	}

	if _, err := repo.Get(ctx, owner, "doesnotexist0001"); !errors.Is(err, domainerror.ErrCourseNotFound) {
		t.Fatalf("get missing: want ErrCourseNotFound, got %v", err)
	}
	if _, err := repo.GetBySlug(ctx, owner, "master-of-computing-artificial-intelligence"); err != nil {
		t.Fatalf("get by slug: %v", err)
	}

	items, total, err := repo.Search(ctx, owner, models.CourseFilter{Intake: got.IntakeMonths[0], Sort: models.SortTuitionLow, Limit: 5})
	if err != nil || total == 0 || len(items) == 0 || items[0].UniversityName == "" {
		t.Fatalf("search: total=%d items=%d err=%v", total, len(items), err)
	}
	levels, _, err := repo.FilterOptions(ctx, owner, "")
	if err != nil || len(levels) == 0 {
		t.Fatalf("filter options: %v %v", levels, err)
	}

	c := models.Course{
		UniversityID: got.UniversityID, CreatedByEnterpriseID: owner.EnterpriseID,
		Name: "GORM Integration Course", Status: models.StatusDraft, IntakeMonths: []string{"Jan", "Sep"},
	}
	slug := "gorm-integration-course"
	t.Cleanup(func() {
		db.Exec("DELETE FROM directory_log WHERE entity_id IN (SELECT course_id FROM course WHERE slug = ?)", slug)
		db.Exec("DELETE FROM course WHERE slug = ?", slug)
	})
	if err := repo.Insert(ctx, &c, slug, nil); err != nil || c.ID == "" {
		t.Fatalf("insert: id=%q err=%v", c.ID, err)
	}
	dup := c
	dup.ID = ""
	if err := repo.Insert(ctx, &dup, slug, nil); !errors.Is(err, domainerror.ErrCourseSlugTaken) {
		t.Fatalf("insert duplicate slug: want ErrCourseSlugTaken, got %v", err)
	}

	c.Name = "GORM Integration Course v2"
	before := c.UpdatedVersion
	if err := repo.Update(ctx, owner, &c, nil); err != nil || c.UpdatedVersion <= before {
		t.Fatalf("update: version %d -> %d, err=%v", before, c.UpdatedVersion, err)
	}

	// a fee is saved for the owner, also by an admin, and other enterprises' fees stay
	fees := func(want string) {
		t.Helper()
		var same bool
		if err := db.Raw("SELECT tuition_fee = ?::jsonb FROM course WHERE course_id = ?", want, c.ID).Scan(&same).Error; err != nil || !same {
			t.Fatalf("tuition_fee is not %s (err %v)", want, err)
		}
	}
	if err := db.Exec(`UPDATE course SET tuition_fee = '{"other": {"amount": 1}}' WHERE course_id = ?`, c.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, owner, &c, map[string]json.RawMessage{"tuition_fee": json.RawMessage(`{"amount": 2}`)}); err != nil {
		t.Fatalf("update fee: %v", err)
	}
	fees(`{"other": {"amount": 1}, "ent0000000000001": {"amount": 2}}`)
	admin := models.Viewer{IsPlatform: true}
	if err := repo.Update(ctx, admin, &c, map[string]json.RawMessage{"tuition_fee": json.RawMessage(`{"amount": 3}`)}); err != nil {
		t.Fatalf("admin update fee: %v", err)
	}
	fees(`{"other": {"amount": 1}, "ent0000000000001": {"amount": 3}}`)
	if err := repo.Update(ctx, owner, &c, nil); err != nil {
		t.Fatal(err)
	}
	fees(`{"other": {"amount": 1}, "ent0000000000001": {"amount": 3}}`)

	if err := repo.SetPrivate(ctx, owner, c.ID, "notes", json.RawMessage(`"private note"`)); err != nil {
		t.Fatalf("set private: %v", err)
	}
	if err := repo.Publish(ctx, owner, c.ID); err != nil {
		t.Fatalf("publish: %v", err)
	}
	other := models.Viewer{EnterpriseID: "ent0000000000002"}
	if err := repo.Publish(ctx, other, c.ID); !errors.Is(err, domainerror.ErrCourseNotFound) {
		t.Fatalf("publish by non-owner: want ErrCourseNotFound, got %v", err)
	}
	if err := repo.SoftDelete(ctx, owner, c.ID); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	if err := repo.SoftDelete(ctx, owner, c.ID); !errors.Is(err, domainerror.ErrCourseNotFound) {
		t.Fatalf("soft delete twice: want ErrCourseNotFound, got %v", err)
	}

	logs, n, err := persistent.NewActivityLogRepository(db).List(ctx, models.ActivityLogFilter{EntityType: "course", Page: 1, Limit: 50})
	if err != nil || n == 0 {
		t.Fatalf("activity logs: n=%d err=%v", n, err)
	}
	var actions []string
	for _, l := range logs {
		if l.EntityID == c.ID {
			if !json.Valid(l.Changes) {
				t.Fatalf("activity log changes not valid JSON: %q", l.Changes)
			}
			actions = append(actions, l.Action)
		}
	}
	for _, want := range []string{"CREATE", "UPDATE", "DELETE"} {
		if !slices.Contains(actions, want) {
			t.Fatalf("activity log missing %s for new course: %v", want, actions)
		}
	}
}
