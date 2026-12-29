package persistent

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"common/domainerror"
	"models"
)

func day(n int) time.Time { return time.Date(2026, 12, n, 0, 0, 0, 0, time.UTC) }

// Every column a copy moves needs a rule, or a merge would silently drop it.
func TestMergeRulesCoverCopiedColumns(t *testing.T) {
	for name, tc := range map[string]struct {
		rules []mergeRule
		want  []string
	}{
		"university": {universityMergeRules, slices.Concat(refreshedUniversityShared, copiedUniversityPrivate)},
		"course":     {courseMergeRules, slices.Concat(comparedCourseShared, copiedCoursePrivate)},
	} {
		var got []string
		for _, rule := range tc.rules {
			got = append(got, rule.columns...)
		}
		slices.Sort(got)
		want := slices.Sorted(slices.Values(tc.want))
		if !slices.Equal(got, want) {
			t.Errorf("%s rules cover %v, want %v", name, got, want)
		}
	}
}

func TestMergePicksWinner(t *testing.T) {
	fee := func(owner string, amount int) map[string]any {
		return map[string]any{owner: map[string]any{"amount": amount}}
	}
	// sources: Asterconsult, KEF, KIEC; days are when each last changed the field (0 = came from a copy)
	for name, tc := range map[string]struct {
		field  string
		values [3]any
		days   [3]int
		want   any
		source int
		reason models.MergeReason
	}{
		"newest fact":               {"website", [3]any{nil, "kef", "kiec"}, [3]int{1, 20, 2}, "kef", 1, "newest"},
		"blank never wins":          {"email", [3]any{nil, " ", "a@b.c"}, [3]int{1, 20, 2}, "a@b.c", 2, "only"},
		"copied value does not win": {"website", [3]any{"old", "kef", "kiec"}, [3]int{0, 5, 2}, "kef", 1, "newest"},
		"copied value is kept":      {"website", [3]any{"old", nil, nil}, [3]int{0, 5, 2}, "old", 0, "only"},
		"team edit wins":            {"website", [3]any{"team", "kef", "kiec"}, [3]int{25, 20, 2}, "team", 0, "newest"},
		"later partner beats team":  {"website", [3]any{"team", "kef", "kiec"}, [3]int{10, 20, 2}, "kef", 1, "newest"},
		"longer old text":           {"basic_description", [3]any{nil, "short", "a much longer description"}, [3]int{1, 20, 2}, "a much longer description", 2, "more_complete"},
		"similar length is newest":  {"basic_description", [3]any{nil, "123456789", "1234567890"}, [3]int{1, 20, 2}, "123456789", 1, "newest"},
		"team text beats longer":    {"basic_description", [3]any{"team", "a much longer description", nil}, [3]int{25, 20, 2}, "team", 0, "newest"},
		"fuller list":               {"education_levels", [3]any{nil, []any{"A"}, []any{"A", "B"}}, [3]int{1, 20, 2}, []any{"A", "B"}, 2, "more_complete"},
		"private from own key":      {"key_dates", [3]any{nil, fee("kef", 1), fee("other", 2)}, [3]int{1, 5, 20}, map[string]any{"amount": 1}, 1, "only"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &mergeSources{owners: []string{"", "kef", "kiec"}, changed: changeDates{}}
			records := make([]map[string]any, 3)
			for i, id := range []string{"a", "b", "c"} {
				records[i] = map[string]any{"university_id": id, tc.field: tc.values[i]}
				s.changed[id] = map[string]time.Time{}
				if tc.days[i] > 0 {
					s.changed[id]["*"] = day(tc.days[i])
				}
			}
			got := s.merge(records, "university_id", universityMergeRules)
			if len(got) != 1 || !reflect.DeepEqual(got[0].Value, tc.want) || got[0].Source != tc.source || got[0].Reason != tc.reason {
				t.Fatalf("got %+v, want %v from %d (%s)", got, tc.want, tc.source, tc.reason)
			}
		})
	}
}

func TestMergeKeepsFeeTogetherAndFillsRequirements(t *testing.T) {
	s := &mergeSources{owners: []string{"kef", "kiec"}, changed: changeDates{"a": {"*": day(20)}, "b": {"*": day(2)}}}
	got := s.merge([]map[string]any{
		{"course_id": "a", "tuition_fee": map[string]any{"kef": 18500}},
		{"course_id": "b", "tuition_fee": map[string]any{"kiec": 19850}, "fee_currency": "GBP"},
	}, "course_id", courseMergeRules)
	if len(got) != 1 || got[0].Value != 18500 {
		t.Errorf("fee = %+v, want only KEF's amount without KIEC's currency", got)
	}

	got = s.merge([]map[string]any{
		{"university_id": "a", "requirements": map[string]any{"kef": map[string]any{"gpa": 2.8}}},
		{"university_id": "b", "requirements": map[string]any{"kiec": map[string]any{"gpa": 2.5, "gap": 5}}},
	}, "university_id", universityMergeRules)
	if len(got) != 1 || !reflect.DeepEqual(got[0].Value, map[string]any{"gpa": 2.8, "gap": 5}) || !slices.Equal(got[0].AlsoFrom, []int{1}) {
		t.Errorf("requirements = %+v, want KEF's gpa and KIEC's gap", got)
	}
}

func TestMergeIgnoresListOrder(t *testing.T) {
	s := &mergeSources{owners: []string{"", "kef"}, changed: changeDates{"a": {"*": day(1)}, "b": {"*": day(20)}}}
	got := s.merge([]map[string]any{
		{"university_id": "a", "education_levels": []any{"Bachelor", "Master"}},
		{"university_id": "b", "education_levels": []any{"Master", "Bachelor"}},
	}, "university_id", universityMergeRules)
	if len(got) != 1 || got[0].Changed {
		t.Errorf("got %+v, want no change for the same list in another order", got)
	}
}

func TestChangeDatesFollowTheLog(t *testing.T) {
	log := func(id, action string, at int, changes string) directoryLogModel {
		return directoryLogModel{EntityID: id, Action: action, ChangedAt: day(at), Changes: jsonCol[json.RawMessage]{V: json.RawMessage(changes)}}
	}
	s := &mergeSources{owners: []string{"", "kef"},
		universities: []map[string]any{
			{"university_id": "a", "created_at": day(1), "updated_at": day(28)},
			{"university_id": "b", "updated_at": day(28)},
		},
		courses: []map[string]any{
			{"course_id": "c1", "university_id": "a", "course_name": "MBA", "created_at": day(9)},
			{"course_id": "c2", "university_id": "a", "course_name": "Renamed", "created_at": day(9)},
		}}
	d := newChangeDates(s, []directoryLogModel{
		log("b", "CREATE", 3, `{"website": {"new": "x"}, "key_dates": {"new": {"kef": 1}}}`),
		log("b", "UPDATE", 8, `{"key_dates": {"old": {"kef": 1}, "new": {"kef": 1, "other": 2}}}`),
		log("a", "UPDATE", 5, `{"website": {"new": "team"}, "email": {"new": "team"}}`),
		log("a", "COPY", 9, `{"website": {"new": "kef"}, "courses_added": {"new": ["MBA"]}, "course_ids_added": {"new": ["c2"]}}`),
		log("a", "COPY", 10, `{"course MBA [x] [c1]: level": {"new": "Master"}}`),
		log("c1", "UPDATE", 12, `{"stream": {"new": "Business"}}`),
	})
	for _, tc := range []struct {
		id, column string
		want       time.Time
	}{
		{"b", "website", day(3)},
		{"b", "key_dates", day(3)}, // another enterprise's private edit does not count
		{"b", "email", day(28)},    // not in the log: the record's date
		{"a", "email", day(5)},
		{"a", "website", time.Time{}}, // the copy replaced the team's value
		{"a", "state", day(1)},
		{"c1", "level", time.Time{}},
		{"c1", "stream", day(12)},
		{"c1", "degree", time.Time{}},
		{"c2", "degree", time.Time{}},
	} {
		if got := d.of(tc.id, tc.column); !got.Equal(tc.want) {
			t.Errorf("%s.%s = %v, want %v", tc.id, tc.column, got, tc.want)
		}
	}
}

// Runs the whole flow in a transaction that is rolled back.
func TestSaveMerged(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	defer tx.Rollback()
	exec := func(sql string) {
		t.Helper()
		if err := tx.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO country (country_iso, currency_iso, name) VALUES ('ZZT', 'USD', 'Test') ON CONFLICT DO NOTHING`)
	exec(`INSERT INTO enterprise (enterprise_id, name, slug) VALUES ('zz-kef', 'ZZ KEF', 'zz-kef'), ('zz-kiec', 'ZZ KIEC', 'zz-kiec')`)
	exec(`INSERT INTO university (university_id, created_by_enterprise_id, created_by_enterprise_name, country_iso, name, slug, match_version, match_text, match_key, website, email, education_levels, contract, created_at, updated_at) VALUES
		('zz-u1', 'zz-kef', 'ZZ KEF', 'ZZT', 'ZZ Uni', 'zz-uni', 1, 'zz', 'zz', 'new.example', NULL, '{Bachelor}', '{"zz-kef": {"secret": 1}}', '2026-12-20', '2026-12-20'),
		('zz-u2', 'zz-kiec', 'ZZ KIEC', 'ZZT', 'ZZ Uni', 'zz-uni', 1, 'zz', 'zz', 'old.example', 'a@example.com', '{Bachelor,Master}', '{}', '2026-10-02', '2026-10-02')`)
	exec(`INSERT INTO course (course_id, university_id, created_by_enterprise_id, course_name, slug, fee_currency, tuition_fee, course_metadata, updated_at) VALUES
		('zz-c1', 'zz-u1', 'zz-kef', 'MBA', 'mba', 'GBP', '{"zz-kef": {"amount": 18500}}', '{"partner": "ZZ KEF"}', '2026-12-20'),
		('zz-c2', 'zz-u2', 'zz-kiec', 'MBA', 'mba', 'GBP', '{"zz-kiec": {"amount": 19850}}', '{}', '2026-10-02'),
		('zz-c3', 'zz-u2', 'zz-kiec', 'Nursing', 'nursing', 'GBP', '{}', '{}', '2026-10-02')`)

	repo := NewUniversityRepository(tx)
	ctx := t.Context()
	save := func(skip ...string) *models.UniversityCopyResult {
		t.Helper()
		seen, err := repo.Compare(ctx, "zz-u2")
		if err != nil {
			t.Fatal(err)
		}
		res, err := repo.SaveMerged(ctx, "zz-u2", seen.Version, skip)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if _, err := repo.SaveMerged(ctx, "zz-u2", "stale", nil); !errors.Is(err, domainerror.ErrUniversityChanged) {
		t.Fatalf("stale version: %v, want ErrUniversityChanged", err)
	}

	res := save("zz-c3")
	if !res.UniversityCreated || res.CoursesCopied != 1 || res.CoursesSkipped != 1 {
		t.Fatalf("first save = %+v", res)
	}
	check := func(want string) {
		t.Helper()
		var got string
		if err := tx.Raw(`SELECT concat_ws(' ', u.website, u.email, array_length(u.education_levels, 1), u.contract, u.status, c.tuition_fee -> '' ->> 'amount', c.course_metadata)
			FROM university u JOIN course c USING (university_id) WHERE u.university_id = ? AND c.slug = 'mba'`, res.UniversityID).Scan(&got).Error; err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("saved %q, want %q", got, want)
		}
	}
	check("new.example a@example.com 2 {} DRAFT 18500 {}")

	if again := save("zz-c3"); again.UniversityUpdated || again.CoursesUpdated != 0 || again.CoursesCopied != 0 {
		t.Fatalf("saving again changed something: %+v", again)
	}

	// an older partner value changes later: it is now the newest, and the saved copy must not block it
	exec(`UPDATE course SET tuition_fee = '{"zz-kiec": {"amount": 21000}}', updated_at = '2026-12-25', updated_version = 2 WHERE course_id = 'zz-c2'`)
	if later := save("zz-c3"); later.CoursesUpdated != 1 {
		t.Fatalf("later save = %+v", later)
	}
	check("new.example a@example.com 2 {} DRAFT 21000 {}")
}
