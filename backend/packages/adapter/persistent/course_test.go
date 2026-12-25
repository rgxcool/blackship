package persistent

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"common/domainerror"
	"models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func TestBuildSearchFrontendFilters(t *testing.T) {
	viewer := models.Viewer{EnterpriseID: "ENT1"}
	filter := models.CourseFilter{
		Query:              "comput",
		Sort:               models.SortTuitionLow,
		Country:            "AUS",
		University:         "ANU",
		Level:              "Master",
		Stream:             "Technology",
		Faculty:            "Engineering",
		Specialization:     "AI",
		Duration:           models.Duration1To2Years,
		Intake:             "January",
		Language:           "English",
		Partner:            "Asterconsult",
		MinimumTuition:     "1000",
		MaximumTuition:     "90000",
		Scholarship:        models.ScholarshipAvailable,
		ScholarshipMode:    models.ScholarshipModePercentage,
		MinimumScholarship: "10",
		MaximumScholarship: "50",
		Verified:           true,
		InterviewNeeded:    true,
	}

	where, args, orderBy, err := buildSearch(viewer, filter)
	if err != nil {
		t.Fatalf("buildSearch: %v", err)
	}

	for _, want := range []string{
		"c.deleted_at IS NULL",
		"c.status = 'PUBLISHED' OR c.created_by_enterprise_id =",
		"c.course_name ILIKE",
		"u.country_iso =",
		"u.name ILIKE",
		"c.level LIKE",
		"c.stream =",
		"c.faculty =",
		"EXISTS (SELECT 1 FROM jsonb_array_elements_text(c.specialization)",
		"c.duration_months BETWEEN 12 AND 24",
		"c.course_language =",
		"c.is_verified = true",
		"c.interview_required = true",
		"c.tuition_fee",
		"c.scholarship",
		"unnest(c.intake_months)",
		"jsonb_array_elements_text",
	} {
		if !strings.Contains(where, want) {
			t.Errorf("where missing %q:\n%s", want, where)
		}
	}

	if !strings.Contains(orderBy, "ASC NULLS LAST") {
		t.Errorf("expected ascending tuition sort, got %q", orderBy)
	}
	assertPlaceholders(t, len(args), where, orderBy)

	for _, want := range []any{
		"ENT1", "%comput%", "AUS", "%ANU%", "Master", "Technology", "Engineering",
		"%AI%", "English", "Asterconsult", "1000", "90000", "10", "50", "January",
	} {
		if !containsArg(args, want) {
			t.Errorf("args missing %v", want)
		}
	}
}

func TestBuildSearchUniversityUsesCaseInsensitivePartialMatch(t *testing.T) {
	where, args, _, err := buildSearch(models.Viewer{IsPlatform: true}, models.CourseFilter{
		University: "  north coast  ",
	})
	if err != nil {
		t.Fatalf("buildSearch: %v", err)
	}
	if !strings.Contains(where, "u.name ILIKE $1") {
		t.Fatalf("expected case-insensitive university name filter, got %q", where)
	}
	if !reflect.DeepEqual(args, []any{"%north coast%"}) {
		t.Fatalf("unexpected university filter args: %#v", args)
	}
}

func TestBuildSearchKeywordAndPartnerSearch(t *testing.T) {
	where, args, _, err := buildSearch(models.Viewer{IsPlatform: true}, models.CourseFilter{
		Keyword:       "Canada",
		PartnerSearch: "Example Partner",
	})
	if err != nil {
		t.Fatalf("buildSearch: %v", err)
	}
	for _, want := range []string{
		"c.course_name ILIKE $1",
		"c.course_code ILIKE $1",
		"c.course_id ILIKE $1",
		"u.country_iso ILIKE $1",
		"co.name ILIKE $1",
		"c.created_by_enterprise_id ILIKE $2",
		"eu.created_by_enterprise_name ILIKE $2",
		"metadata",
	} {
		if !strings.Contains(where, want) {
			t.Errorf("where missing %q:\n%s", want, where)
		}
	}
	if !reflect.DeepEqual(args, []any{"%Canada%", "%Example Partner%"}) {
		t.Fatalf("unexpected search args: %#v", args)
	}
	assertPlaceholders(t, len(args), where)
}

func TestBuildSearchPartnerSearchIncludesAsterconsult(t *testing.T) {
	where, _, _, err := buildSearch(models.Viewer{IsPlatform: true}, models.CourseFilter{
		PartnerSearch: "aster",
	})
	if err != nil {
		t.Fatalf("buildSearch: %v", err)
	}
	if !strings.Contains(where, "c.is_asterconsult") {
		t.Fatalf("partner search omitted Asterconsult match:\n%s", where)
	}
}

func TestLikePatternEscapesWildcards(t *testing.T) {
	got := likePattern(`a%_\\b`)
	if want := `%a\%\_\\\\b%`; got != want {
		t.Fatalf("likePattern = %q, want %q", got, want)
	}
}

func TestBuildSearchDefaults(t *testing.T) {
	where, args, orderBy, err := buildSearch(models.Viewer{IsPlatform: true}, models.CourseFilter{})
	if err != nil {
		t.Fatalf("buildSearch: %v", err)
	}

	if strings.Contains(where, "PUBLISHED") {
		t.Errorf("platform search should not filter by status:\n%s", where)
	}
	if !strings.Contains(where, "c.deleted_at IS NULL") {
		t.Errorf("search should exclude deleted courses:\n%s", where)
	}
	if orderBy != "ORDER BY c.created_at DESC, c.course_id" {
		t.Errorf("unexpected default order: %q", orderBy)
	}
	assertPlaceholders(t, len(args), where, orderBy)
}

func TestBuildSearchInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		filter models.CourseFilter
		want   error
	}{
		{"duration", models.CourseFilter{Duration: "bogus"}, domainerror.ErrCourseInvalid},
		{"tuition", models.CourseFilter{MinimumTuition: "abc"}, domainerror.ErrCourseInvalid},
		{"scholarship", models.CourseFilter{Scholarship: "bogus"}, domainerror.ErrCourseInvalid},
		{"scholarship mode", models.CourseFilter{ScholarshipMode: "bogus"}, domainerror.ErrCourseInvalid},
		{"sort", models.CourseFilter{Sort: "bogus"}, domainerror.ErrCourseInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := buildSearch(models.Viewer{}, tt.filter)
			assertErrorIs(t, err, tt.want)
		})
	}
}

func TestPageBounds(t *testing.T) {
	limit, offset := pageBounds(models.CourseFilter{})
	if limit != 20 || offset != 0 {
		t.Fatalf("defaults: got limit=%d offset=%d", limit, offset)
	}

	limit, offset = pageBounds(models.CourseFilter{Page: 2, Limit: 10})
	if limit != 10 || offset != 10 {
		t.Fatalf("page 2: got limit=%d offset=%d", limit, offset)
	}

	limit, _ = pageBounds(models.CourseFilter{Limit: 1000})
	if limit != 100 {
		t.Fatalf("expected limit cap 100, got %d", limit)
	}
}

func TestPrivateInsertValues(t *testing.T) {
	course := &models.Course{
		CreatedByEnterpriseID: "ENT1",
		Private: map[string]json.RawMessage{
			"tuition_fee": json.RawMessage(`{"amount": 100}`),
		},
	}
	provided := map[string]json.RawMessage{
		"tuition_fee": json.RawMessage(`{"amount": 200}`),
		"notes":       json.RawMessage(`"hello"`),
	}

	values, err := privateInsertValues(course, provided)
	if err != nil {
		t.Fatalf("privateInsertValues: %v", err)
	}
	assertRawJSON(t, values["tuition_fee"], `{"ENT1":{"amount":200}}`)
	assertRawJSON(t, values["notes"], `{"ENT1":"hello"}`)

	_, err = privateInsertValues(&models.Course{CreatedByEnterpriseID: "ENT1"},
		map[string]json.RawMessage{"bogus": json.RawMessage(`1`)})
	assertErrorIs(t, err, domainerror.ErrCourseUnknownField)

	_, err = privateInsertValues(&models.Course{CreatedByEnterpriseID: "ENT1"},
		map[string]json.RawMessage{"notes": json.RawMessage(`{`)})
	assertErrorIs(t, err, domainerror.ErrCourseInvalidPrivateValue)
}

func TestPrivateRowViewerValues(t *testing.T) {
	row := privateRow{
		tuitionFee:  []byte(`{"ENT1":{"amount":100},"ENT2":{"amount":200}}`),
		scholarship: []byte(`{"ENT2":null}`),
	}

	values, err := row.viewerValues(models.Viewer{EnterpriseID: "ENT2"}, "ENT1")
	if err != nil {
		t.Fatalf("viewerValues: %v", err)
	}
	assertRawJSON(t, values["tuition_fee"], `{"amount":200}`)
	assertRawJSON(t, values["scholarship"], `null`)

	values, err = row.viewerValues(models.Viewer{IsPlatform: true}, "ENT1")
	if err != nil {
		t.Fatalf("viewerValues platform: %v", err)
	}
	assertRawJSON(t, values["tuition_fee"], `{"amount":100}`)
	if _, ok := values["scholarship"]; ok {
		t.Error("platform viewer should not see another enterprise's null scholarship")
	}
}

func TestCourseSelectColumnsMatchDest(t *testing.T) {
	var row courseRow
	columns := strings.Count(courseSelectColumns, ",") + 1
	if got := len(row.dest()); got != columns {
		t.Fatalf("select columns=%d but scan dest=%d", columns, got)
	}
}

func TestMapError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{"no rows", sql.ErrNoRows, domainerror.ErrCourseNotFound},
		{"record not found", gorm.ErrRecordNotFound, domainerror.ErrCourseNotFound},
		{
			"slug",
			&pgconn.PgError{Code: "23505", ConstraintName: "course_university_slug_key"},
			domainerror.ErrCourseSlugTaken,
		},
		{
			"university",
			&pgconn.PgError{Code: "23503", ConstraintName: "course_university_id_fkey"},
			domainerror.ErrCourseUniversityNotFound,
		},
		{
			"enterprise",
			&pgconn.PgError{Code: "23503", ConstraintName: "course_created_by_enterprise_id_fkey"},
			domainerror.ErrEnterpriseNotFound,
		},
		{
			"status",
			&pgconn.PgError{Code: "23514", ConstraintName: "course_status_check"},
			domainerror.ErrCourseInvalidStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertErrorIs(t, mapError(fmt.Errorf("query: %w", tt.err)), tt.want)
		})
	}
}

func assertPlaceholders(t *testing.T, want int, parts ...string) {
	t.Helper()

	re := regexp.MustCompile(`\$(\d+)`)
	seen := make(map[int]bool)
	for _, part := range parts {
		for _, match := range re.FindAllStringSubmatch(part, -1) {
			n, err := strconv.Atoi(match[1])
			if err != nil {
				t.Fatalf("bad placeholder %q: %v", match[0], err)
			}
			seen[n] = true
		}
	}

	for i := 1; i <= want; i++ {
		if !seen[i] {
			t.Errorf("missing placeholder $%d", i)
		}
	}
	if len(seen) != want {
		t.Errorf("got %d placeholders for %d args", len(seen), want)
	}
}

func containsArg(args []any, want any) bool {
	for _, arg := range args {
		if reflect.DeepEqual(arg, want) {
			return true
		}
	}
	return false
}

func assertRawJSON(t *testing.T, got json.RawMessage, want string) {
	t.Helper()

	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("unmarshal got %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("unmarshal want %q: %v", want, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func assertErrorIs(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
}

func TestBuildSearchOwnerAndPublishedFilters(t *testing.T) {
	where, args, _, err := buildSearch(models.Viewer{IsPlatform: true}, models.CourseFilter{
		OwnerRegistryIDs: []string{"REG1", "REG2"},
		PublishedOnly:    true,
	})
	if err != nil {
		t.Fatalf("buildSearch: %v", err)
	}
	for _, want := range []string{
		"god_registry_id IN ($1, $2)",
		"u.created_by_enterprise_id IN",
		"jsonb_exists_any(u.agreement_details",
		"c.status = 'PUBLISHED' AND u.status <> 'DRAFT'",
	} {
		if !strings.Contains(where, want) {
			t.Fatalf("where missing %q:\n%s", want, where)
		}
	}
	if !reflect.DeepEqual(args[:2], []any{"REG1", "REG2"}) {
		t.Fatalf("args = %v", args)
	}
}
