package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"centralize-directory/internal/course/domain"
	"centralize-directory/internal/course/port"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// Compile-time check that Repo fulfils the port.
var _ port.Repository = (*Repo)(nil)

// insertColumns are the writable columns, in courseValues order.
var insertColumns = []string{
	"course_id", "university_id", "created_by_enterprise_id", "is_asterconsult",
	"course_name", "course_code", "slug", "status", "is_online", "is_verified",
	"level", "level_code", "degree", "stream", "faculty", "faculty_code",
	"course_language", "duration", "duration_unit", "duration_months", "course_period",
	"interview_required", "intake_months", "fee_currency", "start_date", "next_start_date",
	"deadline", "waiver_valid_until", "country_service_id", "basic_course_details", "info",
	"specialization", "campus_location", "tags", "pathway", "course_metadata",
	"is_feature", "is_publish_to_provider_hub", "marquee", "intakes", "tuition_fee",
	"application_fee_waiver", "scholarship", "requirement_overrides", "proficiency_test_score",
	"notes", "commission", "admission", "contacts", "document_checklist",
}

// updateColumns are the shared (non-private) mutable columns.
var updateColumns = []string{
	"is_asterconsult", "course_name", "course_code", "slug", "status", "is_online", "is_verified",
	"level", "level_code", "degree", "stream", "faculty", "faculty_code", "course_language",
	"duration", "duration_unit", "duration_months", "course_period", "interview_required",
	"intake_months", "fee_currency", "start_date", "next_start_date", "deadline",
	"waiver_valid_until", "country_service_id", "basic_course_details", "info",
	"specialization", "campus_location", "tags", "pathway", "course_metadata",
}

func rawOr(b json.RawMessage, def string) []byte {
	if len(b) == 0 {
		return []byte(def)
	}
	return []byte(b)
}

func courseValues(c *domain.Course, priv map[string]json.RawMessage) []any {
	get := func(field string) []byte {
		if v, ok := priv[field]; ok {
			return []byte(v)
		}
		return []byte("{}")
	}
	intakes := c.IntakeMonths
	if intakes == nil {
		intakes = []string{}
	}
	status := string(c.Status)
	if status == "" {
		status = string(domain.StatusDraft)
	}
	return []any{
		c.ID, c.UniversityID, c.CreatedByEnterpriseID,
		c.IsAsterconsult, c.Name, nilIfEmpty(c.Code), c.Slug, status, c.IsOnline,
		c.IsVerified, nilIfEmpty(c.Level), nilIfEmpty(c.LevelCode), nilIfEmpty(c.Degree), nilIfEmpty(c.Stream), nilIfEmpty(c.Faculty), nilIfEmpty(c.FacultyCode),
		nilIfEmpty(c.Language), c.Duration, nilIfEmpty(c.DurationUnit), c.DurationMonths, nilIfEmpty(c.CoursePeriod),
		c.InterviewRequired, intakes, nilIfEmpty(c.FeeCurrency), c.StartDate, c.NextStartDate,
		c.Deadline, c.WaiverValidUntil, nilIfEmpty(c.CountryServiceID), rawOr(c.BasicCourseDetails, "{}"), rawOr(c.Info, "{}"),
		rawOr(c.Specialization, "[]"), rawOr(c.CampusLocation, "[]"), rawOr(c.Tags, "[]"), rawOr(c.Pathway, "{}"), rawOr(c.CourseMetadata, "{}"),
		get("is_feature"), get("is_publish_to_provider_hub"), get("marquee"), get("intakes"),
		get("tuition_fee"), get("application_fee_waiver"), get("scholarship"), get("requirement_overrides"),
		get("proficiency_test_score"), get("notes"), get("commission"), get("admission"),
		get("contacts"), get("document_checklist"),
	}
}

func updateValues(c *domain.Course) []any {
	intakes := c.IntakeMonths
	if intakes == nil {
		intakes = []string{}
	}
	return []any{
		c.IsAsterconsult, c.Name, nilIfEmpty(c.Code), c.Slug, string(c.Status), c.IsOnline, c.IsVerified,
		nilIfEmpty(c.Level), nilIfEmpty(c.LevelCode), nilIfEmpty(c.Degree), nilIfEmpty(c.Stream), nilIfEmpty(c.Faculty), nilIfEmpty(c.FacultyCode), nilIfEmpty(c.Language),
		c.Duration, nilIfEmpty(c.DurationUnit), c.DurationMonths, nilIfEmpty(c.CoursePeriod), c.InterviewRequired,
		intakes, nilIfEmpty(c.FeeCurrency), c.StartDate, c.NextStartDate, c.Deadline,
		c.WaiverValidUntil, nilIfEmpty(c.CountryServiceID), rawOr(c.BasicCourseDetails, "{}"), rawOr(c.Info, "{}"),
		rawOr(c.Specialization, "[]"), rawOr(c.CampusLocation, "[]"), rawOr(c.Tags, "[]"), rawOr(c.Pathway, "{}"), rawOr(c.CourseMetadata, "{}"),
	}
}

// ---------- search ----------

// buildSearch turns a filter into a WHERE clause, its args and an ORDER BY.
func buildSearch(v domain.Viewer, f domain.Filter) (string, []any, string, error) {
	var args []any
	clauses := []string{"c.deleted_at IS NULL"}
	add := func(val any) string {
		args = append(args, val)
		return fmt.Sprintf("$%d", len(args))
	}

	if !v.IsPlatform {
		p := add(v.EnterpriseID)
		clauses = append(clauses, fmt.Sprintf("(c.status = 'PUBLISHED' OR c.created_by_enterprise_id = %s)", p))
	}
	if f.Query != "" {
		p := add("%" + f.Query + "%")
		clauses = append(clauses, "c.course_name ILIKE "+p)
	}
	if f.Country != "" {
		p := add(f.Country)
		clauses = append(clauses, "u.country_iso = "+p)
	}
	if f.University != "" {
		p := add(f.University)
		clauses = append(clauses, "u.name = "+p)
	}
	if f.Level != "" {
		p := add(f.Level)
		clauses = append(clauses, "c.level LIKE "+p+" || '%'")
	}
	if f.Stream != "" {
		p := add(f.Stream)
		clauses = append(clauses, "c.stream = "+p)
	}
	if f.Faculty != "" {
		p := add(f.Faculty)
		clauses = append(clauses, "c.faculty = "+p)
	}
	if f.Specialization != "" {
		p := add(f.Specialization)
		clauses = append(clauses, "c.specialization::text ILIKE "+p)
	}
	if f.Duration != "" {
		switch f.Duration {
		case domain.DurationUnder1Year:
			clauses = append(clauses, "c.duration_months < 12")
		case domain.Duration1To2Years:
			clauses = append(clauses, "c.duration_months BETWEEN 12 AND 24")
		case domain.Duration2To3Years:
			clauses = append(clauses, "c.duration_months BETWEEN 25 AND 36")
		case domain.Duration3PlusYears:
			clauses = append(clauses, "c.duration_months > 36")
		default:
			return "", nil, "", domain.ErrInvalid
		}
	}
	if f.Intake != "" {
		p := add(f.Intake)
		clauses = append(clauses, "EXISTS (SELECT 1 FROM unnest(c.intake_months) AS m WHERE m ILIKE LEFT("+p+", 3) || '%')")
	}
	if f.Language != "" {
		p := add(f.Language)
		clauses = append(clauses, "c.course_language = "+p)
	}
	if f.Partner != "" {
		p := add(f.Partner)
		clauses = append(clauses, fmt.Sprintf("EXISTS (SELECT 1 FROM jsonb_array_elements_text(c.course_metadata -> 'partners') AS p WHERE p ILIKE %s)", p))
	}
	if f.MinimumTuition != "" {
		if _, err := strconv.ParseFloat(f.MinimumTuition, 64); err != nil {
			return "", nil, "", domain.ErrInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MinimumTuition)
		clauses = append(clauses, fmt.Sprintf("(c.tuition_fee -> %s ->> 'amount')::numeric >= %s", kp, vp))
	}
	if f.MaximumTuition != "" {
		if _, err := strconv.ParseFloat(f.MaximumTuition, 64); err != nil {
			return "", nil, "", domain.ErrInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MaximumTuition)
		clauses = append(clauses, fmt.Sprintf("(c.tuition_fee -> %s ->> 'amount')::numeric <= %s", kp, vp))
	}
	if f.Scholarship != "" {
		switch f.Scholarship {
		case domain.ScholarshipAvailable:
			clauses = append(clauses, "c.scholarship IS NOT NULL AND c.scholarship::text <> '{}'")
		case domain.ScholarshipUnavailable:
			clauses = append(clauses, "(c.scholarship IS NULL OR c.scholarship::text = '{}')")
		default:
			return "", nil, "", domain.ErrInvalid
		}
	}
	scholarshipField := "amount"
	if f.ScholarshipMode != "" {
		switch f.ScholarshipMode {
		case domain.ScholarshipModeFlat:
			scholarshipField = "amount"
		case domain.ScholarshipModePercentage:
			scholarshipField = "percentage"
		default:
			return "", nil, "", domain.ErrInvalid
		}
	}
	if f.MinimumScholarship != "" {
		if _, err := strconv.ParseFloat(f.MinimumScholarship, 64); err != nil {
			return "", nil, "", domain.ErrInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MinimumScholarship)
		clauses = append(clauses, fmt.Sprintf("(c.scholarship -> %s ->> '%s')::numeric >= %s", kp, scholarshipField, vp))
	}
	if f.MaximumScholarship != "" {
		if _, err := strconv.ParseFloat(f.MaximumScholarship, 64); err != nil {
			return "", nil, "", domain.ErrInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MaximumScholarship)
		clauses = append(clauses, fmt.Sprintf("(c.scholarship -> %s ->> '%s')::numeric <= %s", kp, scholarshipField, vp))
	}
	if f.Verified {
		clauses = append(clauses, "c.is_verified = true")
	}
	if f.InterviewNeeded {
		clauses = append(clauses, "c.interview_required = true")
	}

	where := " WHERE " + strings.Join(clauses, " AND ")

	orderBy := "ORDER BY c.created_at DESC, c.course_id"
	switch f.Sort {
	case "", domain.SortRelevance:
		// default order
	case domain.SortTuitionLow:
		orderBy = "ORDER BY (c.tuition_fee ->> 'amount')::numeric ASC NULLS LAST, c.course_id"
	case domain.SortTuitionHigh:
		orderBy = "ORDER BY (c.tuition_fee ->> 'amount')::numeric DESC NULLS LAST, c.course_id"
	default:
		return "", nil, "", domain.ErrInvalid
	}

	return where, args, orderBy, nil
}

func pageBounds(f domain.Filter) (int, int) {
	limit := f.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	page := f.Page
	if page < 1 {
		page = 1
	}
	return limit, (page - 1) * limit
}

// mapError translates database errors into domain errors.
func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique violation
			if pgErr.ConstraintName == "course_university_slug_key" {
				return domain.ErrSlugTaken
			}
		case "23503": // foreign key violation
			switch pgErr.ConstraintName {
			case "course_university_id_fkey":
				return domain.ErrUniversityNotFound
			case "course_created_by_enterprise_id_fkey":
				return domain.ErrEnterpriseNotFound
			}
		case "23514": // check violation
			if pgErr.ConstraintName == "course_status_check" {
				return domain.ErrInvalidStatus
			}
		}
	}
	return err
}

// ---------- reads ----------

const courseFrom = " FROM course c JOIN university u ON u.university_id = c.university_id"

func (r *Repo) scanOne(ctx context.Context, v domain.Viewer, where string, args []any) (*domain.Course, error) {
	sql := "SELECT " + courseSelectColumns + courseFrom + where
	var row courseRow
	if err := r.pool.QueryRow(ctx, sql, args...).Scan(row.dest()...); err != nil {
		return nil, mapError(err)
	}
	c, err := row.toDomain(v)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repo) Get(ctx context.Context, v domain.Viewer, id string) (*domain.Course, error) {
	where, args, _, err := buildSearch(v, domain.Filter{})
	if err != nil {
		return nil, err
	}
	args = append(args, id)
	where += fmt.Sprintf(" AND c.course_id = $%d", len(args))
	return r.scanOne(ctx, v, where, args)
}

func (r *Repo) GetBySlug(ctx context.Context, v domain.Viewer, slug string) (*domain.Course, error) {
	where, args, _, err := buildSearch(v, domain.Filter{})
	if err != nil {
		return nil, err
	}
	args = append(args, slug)
	where += fmt.Sprintf(" AND c.slug = $%d", len(args))
	return r.scanOne(ctx, v, where, args)
}

func (r *Repo) Search(ctx context.Context, v domain.Viewer, f domain.Filter) ([]domain.Course, int64, error) {
	where, args, orderBy, err := buildSearch(v, f)
	if err != nil {
		return nil, 0, err
	}
	limit, offset := pageBounds(f)

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT count(*)"+courseFrom+where, args...).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	queryArgs := make([]any, 0, len(args)+2)
	queryArgs = append(queryArgs, args...)
	queryArgs = append(queryArgs, limit, offset)

	sql := "SELECT " + courseSelectColumns + courseFrom + where + " " + orderBy +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", limitPos, offsetPos)

	rows, err := r.pool.Query(ctx, sql, queryArgs...)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	out := make([]domain.Course, 0, limit)
	for rows.Next() {
		var row courseRow
		if err := rows.Scan(row.dest()...); err != nil {
			return nil, 0, mapError(err)
		}
		c, err := row.toDomain(v)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, mapError(err)
	}
	return out, total, nil
}

func (r *Repo) FilterOptions(ctx context.Context, v domain.Viewer, university string) (port.FilterOptions, error) {
	where, args, _, err := buildSearch(v, domain.Filter{University: university})
	if err != nil {
		return port.FilterOptions{}, err
	}

	var opts port.FilterOptions
	steps := []struct {
		dst  *[]string
		expr string
	}{
		{&opts.Universities, "u.name"},
		{&opts.Levels, "c.level"},
		{&opts.Streams, "c.stream"},
		{&opts.Faculties, "c.faculty"},
		{&opts.Languages, "c.course_language"},
	}
	for _, s := range steps {
		vals, err := r.distinctColumn(ctx, s.expr, where, args)
		if err != nil {
			return port.FilterOptions{}, err
		}
		*s.dst = vals
	}

	if opts.Specializations, err = r.distinctArray(ctx, "c.specialization", where, args); err != nil {
		return port.FilterOptions{}, err
	}
	if opts.Partners, err = r.distinctArray(ctx, "c.course_metadata -> 'partners'", where, args); err != nil {
		return port.FilterOptions{}, err
	}
	if opts.Intakes, err = r.distinctArray(ctx, "c.intake_months", where, args); err != nil {
		return port.FilterOptions{}, err
	}
	return opts, nil
}

// distinctColumn returns the distinct, non-empty values of a plain column.
func (r *Repo) distinctColumn(ctx context.Context, col, where string, args []any) ([]string, error) {
	sql := "SELECT DISTINCT " + col + courseFrom + where +
		" AND " + col + " IS NOT NULL AND " + col + " <> '' ORDER BY " + col
	return r.scanStrings(ctx, sql, args)
}

// distinctArray returns the distinct, non-empty text values of a jsonb/text[] column.
func (r *Repo) distinctArray(ctx context.Context, col, where string, args []any) ([]string, error) {
	var from string
	switch {
	case strings.HasPrefix(col, "c.intake_months"):
		from = " , unnest(" + col + ") AS v"
	case strings.Contains(col, "->"):
		from = " , jsonb_array_elements_text(" + col + ") AS v"
	default:
		from = " , jsonb_array_elements_text(to_jsonb(" + col + ")) AS v"
	}
	sql := "SELECT DISTINCT v" + courseFrom + from + where + " AND v <> '' ORDER BY v"
	return r.scanStrings(ctx, sql, args)
}

func (r *Repo) scanStrings(ctx context.Context, sql string, args []any) ([]string, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var s *string
		if err := rows.Scan(&s); err != nil {
			return nil, mapError(err)
		}
		if s != nil {
			out = append(out, *s)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return out, nil
}

// ---------- writes ----------

func (r *Repo) Insert(ctx context.Context, c *domain.Course, provided map[string]json.RawMessage) error {
	priv, err := privateInsertValues(c, provided)
	if err != nil {
		return err
	}
	cols := insertColumns
	vals := courseValues(c, priv)
	if c.ID == "" {
		cols = cols[1:]
		vals = vals[1:]
	}

	ph := make([]string, len(vals))
	for i := range vals {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	sql := "INSERT INTO course (" + strings.Join(cols, ", ") + ") VALUES (" +
		strings.Join(ph, ", ") + ") RETURNING course_id, created_at, updated_at"

	return mapError(r.pool.QueryRow(ctx, sql, vals...).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt))
}

func (r *Repo) Update(ctx context.Context, v domain.Viewer, c *domain.Course) error {
	vals := updateValues(c)
	ph := make([]string, len(vals))
	for i := range vals {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	idPos := len(vals) + 1
	ownerPos := len(vals) + 2
	args := append(append([]any{}, vals...), c.ID, v.EnterpriseID, v.IsPlatform)

	set := make([]string, len(updateColumns))
	for i, col := range updateColumns {
		set[i] = col + " = " + ph[i]
	}
	sql := "UPDATE course SET " + strings.Join(set, ", ") + ", updated_at = now()" +
		fmt.Sprintf(" WHERE course_id = $%d AND (created_by_enterprise_id = $%d OR $%d)", idPos, ownerPos, ownerPos)

	ct, err := r.pool.Exec(ctx, sql, args...)
	if err != nil {
		return mapError(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repo) SetPrivate(ctx context.Context, v domain.Viewer, id, field string, value json.RawMessage) error {
	if !privateColumns[field] {
		return domain.ErrUnknownField
	}
	if !json.Valid(value) {
		return domain.ErrInvalidPrivateValue
	}
	sql := fmt.Sprintf(
		"UPDATE course SET %s = jsonb_set(%s, ARRAY[$1], $2::jsonb, true), updated_at = now() "+
			"WHERE course_id = $3 AND (created_by_enterprise_id = $1 OR $4)",
		field, field,
	)
	ct, err := r.pool.Exec(ctx, sql, v.EnterpriseID, []byte(value), id, v.IsPlatform)
	if err != nil {
		return mapError(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repo) Publish(ctx context.Context, v domain.Viewer, id string) error {
	sql := "UPDATE course SET status = 'PUBLISHED', updated_at = now() " +
		"WHERE course_id = $1 AND deleted_at IS NULL AND (created_by_enterprise_id = $2 OR $3)"
	ct, err := r.pool.Exec(ctx, sql, id, v.EnterpriseID, v.IsPlatform)
	if err != nil {
		return mapError(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repo) SoftDelete(ctx context.Context, v domain.Viewer, id string) error {
	sql := "UPDATE course SET deleted_at = now(), updated_at = now() " +
		"WHERE course_id = $1 AND created_by_enterprise_id = $2 AND deleted_at IS NULL"
	ct, err := r.pool.Exec(ctx, sql, id, v.EnterpriseID)
	if err != nil {
		return mapError(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}