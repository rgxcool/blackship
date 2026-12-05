package courseservice

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	domain "centralize-directory/apps/app_directory/domain/course"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestBuildSearchFrontendFilters(t *testing.T) {
	viewer := domain.Viewer{EnterpriseID: "ENT1"}
	filter := domain.Filter{
		Query:              "comput",
		Sort:               domain.SortTuitionLow,
		Country:            "AUS",
		University:         "ANU",
		Level:              "Master",
		Stream:             "Technology",
		Faculty:            "Engineering",
		Specialization:     "AI",
		Duration:           domain.Duration1To2Years,
		Intake:             "January",
		Language:           "English",
		Partner:            "Asterconsult",
		MinimumTuition:     "1000",
		MaximumTuition:     "90000",
		Scholarship:        domain.ScholarshipAvailable,
		ScholarshipMode:    domain.ScholarshipModePercentage,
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
	where, args, _, err := buildSearch(domain.Viewer{IsPlatform: true}, domain.Filter{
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

func TestBuildSearchDefaults(t *testing.T) {
	where, args, orderBy, err := buildSearch(domain.Viewer{IsPlatform: true}, domain.Filter{})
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
		filter domain.Filter
		want   error
	}{
		{"duration", domain.Filter{Duration: "bogus"}, domain.ErrInvalid},
		{"tuition", domain.Filter{MinimumTuition: "abc"}, domain.ErrInvalid},
		{"scholarship", domain.Filter{Scholarship: "bogus"}, domain.ErrInvalid},
		{"scholarship mode", domain.Filter{ScholarshipMode: "bogus"}, domain.ErrInvalid},
		{"sort", domain.Filter{Sort: "bogus"}, domain.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := buildSearch(domain.Viewer{}, tt.filter)
			assertErrorIs(t, err, tt.want)
		})
	}
}

func TestPageBounds(t *testing.T) {
	limit, offset := pageBounds(domain.Filter{})
	if limit != 20 || offset != 0 {
		t.Fatalf("defaults: got limit=%d offset=%d", limit, offset)
	}

	limit, offset = pageBounds(domain.Filter{Page: 2, Limit: 10})
	if limit != 10 || offset != 10 {
		t.Fatalf("page 2: got limit=%d offset=%d", limit, offset)
	}

	limit, _ = pageBounds(domain.Filter{Limit: 1000})
	if limit != 100 {
		t.Fatalf("expected limit cap 100, got %d", limit)
	}
}

func TestPrivateInsertValues(t *testing.T) {
	course := &domain.Course{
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

	_, err = privateInsertValues(&domain.Course{CreatedByEnterpriseID: "ENT1"},
		map[string]json.RawMessage{"bogus": json.RawMessage(`1`)})
	assertErrorIs(t, err, domain.ErrUnknownField)

	_, err = privateInsertValues(&domain.Course{CreatedByEnterpriseID: "ENT1"},
		map[string]json.RawMessage{"notes": json.RawMessage(`{`)})
	assertErrorIs(t, err, domain.ErrInvalidPrivateValue)
}

func TestPrivateRowViewerValues(t *testing.T) {
	row := privateRow{
		tuitionFee:  []byte(`{"ENT1":{"amount":100},"ENT2":{"amount":200}}`),
		scholarship: []byte(`{"ENT2":null}`),
	}

	values, err := row.viewerValues(domain.Viewer{EnterpriseID: "ENT2"}, "ENT1")
	if err != nil {
		t.Fatalf("viewerValues: %v", err)
	}
	assertRawJSON(t, values["tuition_fee"], `{"amount":200}`)
	assertRawJSON(t, values["scholarship"], `null`)

	values, err = row.viewerValues(domain.Viewer{IsPlatform: true}, "ENT1")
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
		{"no rows", pgx.ErrNoRows, domain.ErrNotFound},
		{
			"slug",
			&pgconn.PgError{Code: "23505", ConstraintName: "course_university_slug_key"},
			domain.ErrSlugTaken,
		},
		{
			"university",
			&pgconn.PgError{Code: "23503", ConstraintName: "course_university_id_fkey"},
			domain.ErrUniversityNotFound,
		},
		{
			"enterprise",
			&pgconn.PgError{Code: "23503", ConstraintName: "course_created_by_enterprise_id_fkey"},
			domain.ErrEnterpriseNotFound,
		},
		{
			"status",
			&pgconn.PgError{Code: "23514", ConstraintName: "course_status_check"},
			domain.ErrInvalidStatus,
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
