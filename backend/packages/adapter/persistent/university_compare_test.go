package persistent

import (
	"encoding/json"
	"os"
	"testing"

	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"models"
)

func TestCompareField(t *testing.T) {
	campus := func(name, state string) map[string]any { return map[string]any{"name": name, "state": state} }
	fee := func(amount any) map[string]any { return map[string]any{"amount": amount, "currency": "USD"} }
	for name, tc := range map[string]struct {
		field  string
		values []any
		want   map[string]models.ComparisonResult
	}{
		"blank everywhere":      {"email", []any{nil, " "}, map[string]models.ComparisonResult{}},
		"same ignoring case":    {"location", []any{"Oxford", "oxford "}, map[string]models.ComparisonResult{"location": "same"}},
		"text and number":       {"fee", []any{"20000", json.Number("20000")}, map[string]models.ComparisonResult{"fee": "same"}},
		"only one":              {"email", []any{nil, "a@b.c"}, map[string]models.ComparisonResult{"email": "single"}},
		"different":             {"website", []any{"a.com", "b.com", "a.com"}, map[string]models.ComparisonResult{"website": "different"}},
		"descriptions combine":  {"basic_description", []any{"Old", "Lively"}, map[string]models.ComparisonResult{"basic_description": "combine"}},
		"object key by key":     {"tuition_fee", []any{fee(1), fee(2)}, map[string]models.ComparisonResult{"tuition_fee.amount": "different", "tuition_fee.currency": "same"}},
		"list order ignored":    {"levels", []any{[]any{"A", "B"}, []any{"b", "a"}}, map[string]models.ComparisonResult{"levels": "same"}},
		"lists combine":         {"campuses", []any{[]any{campus("Main", "X")}, []any{campus("City", "Y")}}, map[string]models.ComparisonResult{"campuses": "combine"}},
		"same campus conflicts": {"campuses", []any{[]any{campus("Main", "X")}, []any{campus("Main", "Y")}}, map[string]models.ComparisonResult{"campuses": "different"}},
		"same unnamed fees":     {"fees", []any{[]any{fee(1), fee(2)}, []any{fee(1), fee(2)}}, map[string]models.ComparisonResult{"fees": "same"}},
		"missing unnamed fee":   {"fees", []any{[]any{fee(1), fee(2)}, []any{fee(1)}}, map[string]models.ComparisonResult{"fees": "different"}},
		"unnamed fees conflict": {"fees", []any{[]any{fee(1)}, []any{fee(2)}}, map[string]models.ComparisonResult{"fees": "different"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := compareField(tc.field, tc.values)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for _, f := range got {
				if f.Result != tc.want[f.Field] || len(f.Values) != len(tc.values) {
					t.Errorf("%s = %s with %d values, want %s with %d", f.Field, f.Result, len(f.Values), tc.want[f.Field], len(tc.values))
				}
			}
		})
	}
}

func TestCompareUniversities(t *testing.T) {
	course := func(id, university, name, owner string, amount int) map[string]any {
		return map[string]any{"course_id": id, "university_id": university, "slug": name, "course_name": name,
			"tuition_fee": map[string]any{owner: map[string]any{"amount": amount}, "other": map[string]any{"amount": 999}}}
	}
	got := compareUniversities(&mergeSources{owners: []string{"kef", ""}, universities: []map[string]any{
		{"university_id": "u1", "created_by_enterprise_id": "kef", "created_by_enterprise_name": "KEF", "website": "a.com"},
		{"university_id": "u2", "website": "b.com"},
	}, courses: []map[string]any{
		course("c1", "u1", "mba", "kef", 20000), course("c2", "u1", "law", "kef", 1),
		course("c3", "u2", "mba", "", 22000), course("c4", "u2", "art", "", 1),
	}})

	if len(got.Sources) != 2 || got.Sources[0].Partner != "KEF" || got.Sources[1].Partner != "Asterconsult" || got.Sources[1].CourseCount != 2 {
		t.Fatalf("sources = %+v", got.Sources)
	}
	if got.Disagreements != 2 {
		t.Errorf("disagreements = %d, want 2 (website, MBA fee)", got.Disagreements)
	}
	if len(got.Courses) != 3 {
		t.Fatalf("courses = %+v, want mba, law, art", got.Courses)
	}
	mba := got.Courses[0]
	if len(mba.Sources) != 2 || len(mba.Fields) != 1 || mba.Fields[0].Field != "tuition_fee.amount" ||
		mba.Fields[0].Values[0] != 20000 || mba.Fields[0].Values[1] != 22000 {
		t.Errorf("mba = %+v, want each owner's own fee", mba)
	}
}

func TestCompareReadsDatabase(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var id string
	if err := db.Raw(`SELECT university_id FROM university WHERE deleted_at IS NULL
		ORDER BY count(*) OVER (PARTITION BY country_iso, match_key) DESC LIMIT 1`).Scan(&id).Error; err != nil || id == "" {
		t.Skipf("no university to compare: %v", err)
	}
	got, err := NewUniversityRepository(db).Compare(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Sources) == 0 || len(got.Fields) == 0 || got.Sources[0].UpdatedAt.IsZero() {
		t.Fatalf("comparison is empty: %+v", got)
	}
	t.Logf("%d sources, %d courses, %d disagreements", len(got.Sources), len(got.Courses), got.Disagreements)
	for _, f := range got.Fields {
		t.Logf("%s: %s", f.Field, f.Result)
	}
}

func TestMatchCourses(t *testing.T) {
	course := func(slug, name, level string) map[string]any {
		return map[string]any{"course_id": slug + level, "slug": slug, "course_name": name, "level": level}
	}
	type courses = []map[string]any
	for name, tc := range map[string]struct {
		src, dst courses
		want     []int // index in dst, -1 for a new course
	}{
		"slug separators":         {courses{course("a_b", "Old name", "")}, courses{course("a-b", "New name", "Master")}, []int{0}},
		"both spellings":          {courses{course("a_b", "X", ""), course("a-b", "Y", "")}, courses{course("a-b", "Y", "")}, []int{-1, 0}},
		"plural level":            {courses{course("a", "MBA", "Master's")}, courses{course("b", " mba ", "Masters")}, []int{0}},
		"missing level":           {courses{course("a", "MBA", "")}, courses{course("b", "MBA", "Master")}, []int{0}},
		"different level":         {courses{course("a", "MBA", "Diploma")}, courses{course("b", "MBA", "Master")}, []int{-1}},
		"exact level picks one":   {courses{course("a", "MBA", "Master"), course("b", "MBA", "Diploma")}, courses{course("c", "MBA", "Master")}, []int{0, -1}},
		"two are not guessed":     {courses{course("a", "MBA", "Master"), course("b", "MBA", "Master")}, courses{course("c", "MBA", "Master")}, []int{-1, -1}},
		"missing level ambiguous": {courses{course("a", "MBA", "")}, courses{course("b", "MBA", "Master"), course("c", "MBA", "Diploma")}, []int{-1}},
		"no slug or name":         {courses{course("", "", "")}, courses{course("", "", "Master")}, []int{-1}},
	} {
		for i, got := range matchCourses(tc.src, tc.dst) {
			var want map[string]any
			if tc.want[i] >= 0 {
				want = tc.dst[tc.want[i]]
			}
			if got["course_id"] != want["course_id"] {
				t.Errorf("%s: course %d matched %v, want %v", name, i, got["course_id"], want["course_id"])
			}
		}
	}
}
