package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"adapter/persistent"
	"mapper/rest_mapper"
	"models"
)

// Copy and re-copy to Asterconsult. Needs a migrated database in DATABASE_URL.
func TestCopyToAsterconsultAgainstPostgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := models.WithActor(context.Background(), models.Actor{Name: "Ram", IsAdmin: true})
	unis := persistent.NewUniversityRepository(db)
	courses := persistent.NewCourseRepository(db)
	logs := persistent.NewActivityLogRepository(db)

	const a, b = "copytestpartnera", "copytestpartnerb"
	name := fmt.Sprintf("Adelaide University %d", time.Now().UnixNano())
	cleanup := func() {
		mine := "SELECT university_id FROM university WHERE name ILIKE ?"
		db.Exec("DELETE FROM directory_log WHERE university_id IN ("+mine+")", name)
		db.Exec("DELETE FROM course WHERE university_id IN ("+mine+")", name)
		db.Exec("DELETE FROM university WHERE name ILIKE ?", name)
		db.Exec("DELETE FROM enterprise WHERE enterprise_id IN (?, ?)", a, b)
	}
	t.Cleanup(cleanup)
	must(db.Exec("INSERT INTO country (country_iso, name) VALUES ('AUS', 'Australia') ON CONFLICT DO NOTHING").Error)
	for _, e := range []string{a, b} {
		must(db.Exec("INSERT INTO enterprise (enterprise_id, name, slug, god_registry_id) VALUES (?, ?, ?, ?)", e, e, e, e).Error)
	}

	newUniversity := func(partner string, edit func(*models.University)) string {
		u, err := models.NewUniversity(name, "AUS", partner)
		must(err)
		u.Slug = "copytest-" + u.MatchKey[:min(len(u.MatchKey), 8)] + fmt.Sprint(time.Now().UnixNano())
		edit(u)
		must(unis.Create(ctx, u))
		return u.ID
	}
	addCourse := func(university, partner, title, slug string, edit func(*models.Course)) string {
		c := &models.Course{UniversityID: university, CreatedByEnterpriseID: partner, Name: title, Level: "Masters"}
		var private map[string]json.RawMessage
		if edit != nil {
			edit(c)
		}
		if len(c.TuitionFee) > 0 {
			private = map[string]json.RawMessage{"tuition_fee": c.TuitionFee}
		}
		must(courses.Insert(ctx, c, slug, private))
		return c.ID
	}
	copyNow := func(source string, ids []string, skip ...string) *models.UniversityCopyResult {
		res, err := unis.CopyToAsterconsult(ctx, source, ids, skip)
		must(err)
		return res
	}
	// entries returns the COPY log of one Asterconsult university, newest first.
	entries := func(target string) []rest_mapper.ActivityLogItem {
		items, total, err := logs.List(ctx, models.ActivityLogFilter{Action: "COPY", Page: 1, Limit: 100})
		must(err)
		var out []rest_mapper.ActivityLogItem
		for _, item := range rest_mapper.ToActivityLogListResponse(items, total, 1, 100).Items {
			if item.EntityID == target {
				out = append(out, item)
			}
		}
		return out
	}
	wantLog := func(target string, count int, message string) {
		t.Helper()
		got := entries(target)
		if len(got) != count {
			t.Fatalf("want %d copy entries, got %d", count, len(got))
		}
		if got[0].Message != message {
			t.Fatalf("message\n got: %s\nwant: %s", got[0].Message, message)
		}
	}
	text := func(sql string, args ...any) string {
		var s string
		must(db.Raw(sql, args...).Row().Scan(&s))
		return s
	}

	// 1. first copy: one activity entry for the university and its 231 courses
	srcA := newUniversity(a, func(u *models.University) {
		u.Website = "https://a.example"
		u.State = "SA"
		u.EducationLevels = []string{"Masters"}
		u.Campuses = []models.Campus{{Name: "North Terrace", City: "Adelaide"}, {Name: "Waite", City: "Urrbrae"}}
	})
	var idsA []string
	idsA = append(idsA, addCourse(srcA, a, "Master of Computing", "master-of-computing", func(c *models.Course) {
		c.TuitionFee = json.RawMessage(`{"amount":40000,"currency":"AUD"}`)
		c.IntakeMonths = []string{"Feb", "Jul"}
		c.Faculty = "Engineering"
	}))
	for i := 2; i <= 231; i++ {
		idsA = append(idsA, addCourse(srcA, a, fmt.Sprintf("Course %d", i), fmt.Sprintf("course-%d", i), nil))
	}
	res := copyNow(srcA, idsA)
	target := res.UniversityID
	if !res.UniversityCreated || res.CoursesCopied != 231 {
		t.Fatalf("first copy: %+v", res)
	}
	wantLog(target, 1, "Ram copied the university "+name+" with 231 courses to Asterconsult.")

	// 2. copying again with nothing new changes and logs nothing
	res = copyNow(srcA, idsA)
	if res.UniversityCreated || res.UniversityUpdated || res.CoursesCopied != 0 || res.CoursesUpdated != 0 || res.CoursesSkipped != 231 {
		t.Fatalf("unchanged copy: %+v", res)
	}
	wantLog(target, 1, "Ram copied the university "+name+" with 231 courses to Asterconsult.")

	// 3. courses added later
	for i := 232; i <= 249; i++ {
		idsA = append(idsA, addCourse(srcA, a, fmt.Sprintf("Course %d", i), fmt.Sprintf("course-%d", i), nil))
	}
	if res = copyNow(srcA, idsA); res.CoursesCopied != 18 || res.CoursesUpdated != 0 {
		t.Fatalf("additional courses: %+v", res)
	}
	wantLog(target, 2, "Ram copied 18 additional courses to "+name+" in Asterconsult.")

	// 4. same partner updates its data: the latest wins, removed list items go
	must(db.Exec(`UPDATE university SET website = 'https://a2.example', campuses = '[{"name":"North Terrace","city":"Adelaide"}]' WHERE university_id = ?`, srcA).Error)
	must(db.Exec(`UPDATE course SET tuition_fee = jsonb_set(tuition_fee, ARRAY[?], '{"amount":45000,"currency":"AUD"}'), intake_months = '{Feb}' WHERE course_id = ?`, a, idsA[0]).Error)
	// private data another enterprise keeps on the Asterconsult record must survive
	must(db.Exec(`UPDATE course SET tuition_fee = tuition_fee || '{"other":{"amount":1}}' WHERE university_id = ? AND slug = 'master-of-computing'`, target).Error)
	res = copyNow(srcA, idsA)
	if !res.UniversityUpdated || res.CoursesUpdated != 1 || res.CoursesCopied != 0 {
		t.Fatalf("update copy: %+v", res)
	}
	wantLog(target, 3, "Ram updated 1 course and the university details of "+name+" in Asterconsult.")
	master := "SELECT concat_ws('|', tuition_fee #>> '{\"\",amount}', tuition_fee #>> '{other,amount}', array_to_string(intake_months, ','), faculty) FROM course WHERE university_id = ? AND slug = 'master-of-computing' AND deleted_at IS NULL"
	if got := text(master, target); got != "45000|1|Feb|Engineering" {
		t.Fatalf("course after update: %s", got)
	}
	university := "SELECT concat_ws('|', website, state, jsonb_array_length(campuses)) FROM university WHERE university_id = ?"
	if got := text(university, target); got != "https://a2.example|SA|1" {
		t.Fatalf("university after update: %s", got)
	}

	// 5. another partner with the same university and much less data: combined
	srcB := newUniversity(b, func(u *models.University) {
		u.Email = "b@example.com"
		u.EducationLevels = []string{"Bachelors"}
		u.Campuses = []models.Campus{{Name: "Sydney", City: "Sydney"}}
	})
	idsB := []string{
		// same course under a different slug: matched by name and level
		addCourse(srcB, b, "master of  computing", "b-mcomp", func(c *models.Course) {
			c.IntakeMonths = []string{"Nov"}
			c.Stream = "IT"
		}),
		addCourse(srcB, b, "Master of Nursing", "master-of-nursing", nil),
	}
	res = copyNow(srcB, idsB)
	if res.UniversityCreated || res.UniversityID != target || res.CoursesCopied != 1 || res.CoursesUpdated != 1 {
		t.Fatalf("second partner: %+v", res)
	}
	wantLog(target, 4, "Ram copied 1 additional course to "+name+" in Asterconsult and updated 1 course and the university details.")
	if got := text(university, target); got != "https://a2.example|SA|2" {
		t.Fatalf("combined university: %s", got)
	}
	if got := text("SELECT concat_ws('|', email, array_to_string(education_levels, ',')) FROM university WHERE university_id = ?", target); got != "b@example.com|Masters,Bachelors" {
		t.Fatalf("combined university: %s", got)
	}
	if got := text(master, target); got != "45000|1|Feb,Nov|Engineering" {
		t.Fatalf("combined course: %s", got)
	}
	if got := text("SELECT count(*)::text FROM course WHERE university_id = ? AND deleted_at IS NULL", target); got != "250" {
		t.Fatalf("want 250 courses without duplicates, got %s", got)
	}

	// 6. the first partner again: what the second one added stays
	copyNow(srcA, idsA)
	if got := text(university, target); got != "https://a2.example|SA|2" {
		t.Fatalf("after re-copying partner A: %s", got)
	}
	if got := text(master, target); got != "45000|1|Feb,Nov|Engineering" {
		t.Fatalf("after re-copying partner A: %s", got)
	}

	// 7. unticked fields are not updated
	must(db.Exec("UPDATE university SET website = 'https://a3.example' WHERE university_id = ?", srcA).Error)
	if res = copyNow(srcA, nil, "website"); res.UniversityUpdated {
		t.Fatalf("skipped field was updated: %+v", res)
	}

	// the entry carries old and new values for the details drawer
	var updated []string
	for _, e := range entries(target) {
		var changes map[string]struct{ Old, New any }
		must(json.Unmarshal(e.Changes, &changes))
		if changes["website"].New == "https://a2.example" && changes["website"].Old == "https://a.example" {
			updated = append(updated, "website")
		}
	}
	if !slices.Contains(updated, "website") {
		t.Fatal("old and new website missing from the activity entry")
	}
}
