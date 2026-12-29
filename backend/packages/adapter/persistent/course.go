package persistent

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"common/domainerror"
	"models"
)

type CourseRepository struct {
	db *gorm.DB
}

func NewCourseRepository(db *gorm.DB) *CourseRepository {
	return &CourseRepository{db: db}
}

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
	"course_name", "course_code", "status", "is_online", "is_verified",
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

func courseValues(c *models.Course, slug string, priv map[string]json.RawMessage) []any {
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
		status = string(models.StatusDraft)
	}
	return []any{
		c.ID, c.UniversityID, nilIfEmpty(c.CreatedByEnterpriseID),
		c.IsAsterconsult, c.Name, nilIfEmpty(c.Code), slug, status, c.IsOnline,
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

func updateValues(c *models.Course) []any {
	intakes := c.IntakeMonths
	if intakes == nil {
		intakes = []string{}
	}
	return []any{
		c.Name, nilIfEmpty(c.Code), string(c.Status), c.IsOnline, c.IsVerified,
		nilIfEmpty(c.Level), nilIfEmpty(c.LevelCode), nilIfEmpty(c.Degree), nilIfEmpty(c.Stream), nilIfEmpty(c.Faculty), nilIfEmpty(c.FacultyCode), nilIfEmpty(c.Language),
		c.Duration, nilIfEmpty(c.DurationUnit), c.DurationMonths, nilIfEmpty(c.CoursePeriod), c.InterviewRequired,
		intakes, nilIfEmpty(c.FeeCurrency), c.StartDate, c.NextStartDate, c.Deadline,
		c.WaiverValidUntil, nilIfEmpty(c.CountryServiceID), rawOr(c.BasicCourseDetails, "{}"), rawOr(c.Info, "{}"),
		rawOr(c.Specialization, "[]"), rawOr(c.CampusLocation, "[]"), rawOr(c.Tags, "[]"), rawOr(c.Pathway, "{}"), rawOr(c.CourseMetadata, "{}"),
	}
}

// buildSearch turns a filter into a WHERE clause, its args and an ORDER BY.
// The returned args include the ORDER BY arg, if any, as the last element.
func buildSearch(v models.Viewer, f models.CourseFilter) (string, []any, string, error) {
	var args []any
	clauses := []string{"c.deleted_at IS NULL"}
	add := func(val any) string {
		args = append(args, val)
		return fmt.Sprintf("$%d", len(args))
	}

	// Drafts are visible to everyone, so there is intentionally no status filter here.
	if f.Query != "" {
		p := add("%" + f.Query + "%")
		clauses = append(clauses, "c.course_name ILIKE "+p)
	}
	if f.Keyword != "" {
		p := add(likePattern(f.Keyword))
		clauses = append(clauses, "(c.course_name ILIKE "+p+" OR c.course_code ILIKE "+p+" OR c.course_id ILIKE "+p+
			" OR u.country_iso ILIKE "+p+
			" OR EXISTS (SELECT 1 FROM country co WHERE co.country_iso = u.country_iso AND co.name ILIKE "+p+"))")
	}
	if f.PartnerSearch != "" {
		p := add(likePattern(f.PartnerSearch))
		matches := []string{
			"c.created_by_enterprise_id ILIKE " + p,
			"EXISTS (SELECT 1 FROM university eu WHERE eu.deleted_at IS NULL AND eu.created_by_enterprise_id = c.created_by_enterprise_id" +
				" AND eu.created_by_enterprise_name ILIKE " + p + ")",
			"(c.created_by_enterprise_id IS NULL AND " + metadataPartnerSQL + " ILIKE " + p + ")",
		}
		if matchesAsterconsult(f.PartnerSearch) {
			matches = append(matches, "(c.is_asterconsult AND c.created_by_enterprise_id IS NULL)")
		}
		clauses = append(clauses, "("+strings.Join(matches, " OR ")+")")
	}
	if len(f.OwnerRegistryIDs) > 0 {
		ids := make([]string, len(f.OwnerRegistryIDs))
		for i, id := range f.OwnerRegistryIDs {
			ids[i] = add(id)
		}
		owners := "(SELECT enterprise_id FROM enterprise WHERE god_registry_id IN (" + strings.Join(ids, ", ") + "))"
		clauses = append(clauses, "(COALESCE(u.created_by_enterprise_id IN "+owners+", false)"+
			" OR jsonb_exists_any(u.agreement_details, ARRAY"+owners+"))")
	}
	if f.PublishedOnly {
		clauses = append(clauses, "c.status = 'PUBLISHED' AND u.status <> 'DRAFT' AND u.deleted_at IS NULL")
	}
	if f.Country != "" {
		p := add(f.Country)
		clauses = append(clauses, "u.country_iso = "+p)
	}
	if university := strings.TrimSpace(f.University); university != "" {
		p := add("%" + university + "%")
		clauses = append(clauses, "u.name ILIKE "+p)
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
		p := add("%" + f.Specialization + "%")
		clauses = append(clauses, "EXISTS (SELECT 1 FROM jsonb_array_elements_text(c.specialization) AS s WHERE s ILIKE "+p+")")
	}
	if f.Duration != "" {
		switch f.Duration {
		case models.DurationUnder1Year:
			clauses = append(clauses, "c.duration_months < 12")
		case models.Duration1To2Years:
			clauses = append(clauses, "c.duration_months BETWEEN 12 AND 24")
		case models.Duration2To3Years:
			clauses = append(clauses, "c.duration_months BETWEEN 25 AND 36")
		case models.Duration3PlusYears:
			clauses = append(clauses, "c.duration_months > 36")
		default:
			return "", nil, "", domainerror.ErrCourseInvalid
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
		clauses = append(clauses, "EXISTS (SELECT 1 FROM jsonb_array_elements_text(c.course_metadata -> 'partners') AS p WHERE p ILIKE "+p+")")
	}
	if f.MinimumTuition != "" {
		if _, err := strconv.ParseFloat(f.MinimumTuition, 64); err != nil {
			return "", nil, "", domainerror.ErrCourseInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MinimumTuition)
		clauses = append(clauses, fmt.Sprintf("(c.tuition_fee -> %s ->> 'amount')::numeric >= %s", kp, vp))
	}
	if f.MaximumTuition != "" {
		if _, err := strconv.ParseFloat(f.MaximumTuition, 64); err != nil {
			return "", nil, "", domainerror.ErrCourseInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MaximumTuition)
		clauses = append(clauses, fmt.Sprintf("(c.tuition_fee -> %s ->> 'amount')::numeric <= %s", kp, vp))
	}
	if f.Scholarship != "" {
		switch f.Scholarship {
		case models.ScholarshipAvailable:
			clauses = append(clauses, "c.scholarship IS NOT NULL AND c.scholarship::text <> '{}'")
		case models.ScholarshipUnavailable:
			clauses = append(clauses, "(c.scholarship IS NULL OR c.scholarship::text = '{}')")
		default:
			return "", nil, "", domainerror.ErrCourseInvalid
		}
	}
	scholarshipField := "amount"
	if f.ScholarshipMode != "" {
		switch f.ScholarshipMode {
		case models.ScholarshipModeFlat:
			scholarshipField = "amount"
		case models.ScholarshipModePercentage:
			scholarshipField = "percentage"
		default:
			return "", nil, "", domainerror.ErrCourseInvalid
		}
	}
	if f.MinimumScholarship != "" {
		if _, err := strconv.ParseFloat(f.MinimumScholarship, 64); err != nil {
			return "", nil, "", domainerror.ErrCourseInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MinimumScholarship)
		clauses = append(clauses, fmt.Sprintf("(c.scholarship -> %s ->> '%s')::numeric >= %s", kp, scholarshipField, vp))
	}
	if f.MaximumScholarship != "" {
		if _, err := strconv.ParseFloat(f.MaximumScholarship, 64); err != nil {
			return "", nil, "", domainerror.ErrCourseInvalid
		}
		kp := add(v.EnterpriseID)
		vp := add(f.MaximumScholarship)
		clauses = append(clauses, fmt.Sprintf("(c.scholarship -> %s ->> '%s')::numeric <= %s", kp, scholarshipField, vp))
	}
	if f.IsAsterconsult != nil {
		p := add(*f.IsAsterconsult)
		clauses = append(clauses, "c.is_asterconsult = "+p)
	}
	if f.Verified {
		clauses = append(clauses, "c.is_verified = true")
	}
	if f.InterviewNeeded {
		clauses = append(clauses, "c.interview_required = true")
	}

	where := " WHERE " + strings.Join(clauses, " AND ")

	// The tuition sort keys the private column by the caller's enterprise. Its
	// arg goes last and only into the list query: count(*) has no ORDER BY.
	orderBy := "ORDER BY c.created_at DESC, c.course_id"
	enterpriseKey := ""
	if !v.IsPlatform && (f.Sort == models.SortTuitionLow || f.Sort == models.SortTuitionHigh) {
		enterpriseKey = add(v.EnterpriseID)
	}
	switch f.Sort {
	case "", models.SortRelevance:
		// default order
	case models.SortTuitionLow:
		if enterpriseKey != "" {
			orderBy = fmt.Sprintf("ORDER BY (c.tuition_fee -> %s ->> 'amount')::numeric ASC NULLS LAST, c.course_id", enterpriseKey)
		}
	case models.SortTuitionHigh:
		if enterpriseKey != "" {
			orderBy = fmt.Sprintf("ORDER BY (c.tuition_fee -> %s ->> 'amount')::numeric DESC NULLS LAST, c.course_id", enterpriseKey)
		}
	default:
		return "", nil, "", domainerror.ErrCourseInvalid
	}

	return where, args, orderBy, nil
}

func pageBounds(f models.CourseFilter) (int, int) {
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
	if isNoRows(err) {
		return domainerror.ErrCourseNotFound
	}
	if code, constraint, ok := constraintError(err); ok {
		switch code {
		case pgUniqueViolation:
			if constraint == "course_university_slug_key" {
				return domainerror.ErrCourseSlugTaken
			}
		case pgForeignKeyViolation:
			switch constraint {
			case "course_university_id_fkey":
				return domainerror.ErrCourseUniversityNotFound
			case "course_created_by_enterprise_id_fkey":
				return domainerror.ErrEnterpriseNotFound
			}
		case pgCheckViolation:
			if constraint == "course_status_check" {
				return domainerror.ErrCourseInvalidStatus
			}
		}
	}
	return err
}

const courseFrom = " FROM course c JOIN university u ON u.university_id = c.university_id"

// metadataPartnerSQL is the partner named in course_metadata ("partner" or
// "partners", a string or a list of strings) as one comma-separated string.
const metadataPartnerSQL = `(SELECT string_agg(x #>> '{}', ', ')
	FROM (SELECT COALESCE(c.course_metadata -> 'partner', c.course_metadata -> 'partners') AS v) m,
	LATERAL jsonb_array_elements(CASE jsonb_typeof(m.v) WHEN 'array' THEN m.v ELSE jsonb_build_array(m.v) END) AS x
	WHERE jsonb_typeof(x) = 'string')`

// courseListColumns are the display names added to list rows, so clients do not
// need to download universities and countries to label them.
const courseListColumns = `, u.name, u.country_iso,
	(SELECT co.name FROM country co WHERE co.country_iso = u.country_iso),
	COALESCE(
		(SELECT eu.created_by_enterprise_name FROM university eu
			WHERE eu.deleted_at IS NULL AND eu.created_by_enterprise_id = c.created_by_enterprise_id
				AND eu.created_by_enterprise_name <> ''
			ORDER BY eu.university_id LIMIT 1),
		CASE
			WHEN c.is_asterconsult AND c.created_by_enterprise_id IS NULL THEN 'Asterconsult'
			WHEN c.created_by_enterprise_id IS NULL THEN ` + metadataPartnerSQL + `
			ELSE u.created_by_enterprise_name
		END)`

func (r *CourseRepository) scanOne(ctx context.Context, v models.Viewer, where string, args []any) (*models.Course, error) {
	sql := "SELECT " + courseSelectColumns + courseFrom + where
	var row courseRow
	if err := r.db.WithContext(ctx).Raw(sql, args...).Row().Scan(row.dest()...); err != nil {
		return nil, mapError(err)
	}
	c, err := row.toDomain(v)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CourseRepository) Get(ctx context.Context, v models.Viewer, id string) (*models.Course, error) {
	where, args, _, err := buildSearch(v, models.CourseFilter{})
	if err != nil {
		return nil, err
	}
	args = append(args, id)
	where += fmt.Sprintf(" AND c.course_id = $%d", len(args))
	return r.scanOne(ctx, v, where, args)
}

func (r *CourseRepository) GetBySlug(ctx context.Context, v models.Viewer, slug string) (*models.Course, error) {
	where, args, _, err := buildSearch(v, models.CourseFilter{})
	if err != nil {
		return nil, err
	}
	args = append(args, slug)
	where += fmt.Sprintf(" AND c.slug = $%d", len(args))
	// copies share a slug: the caller's own course first, then Asterconsult's
	args = append(args, v.EnterpriseID)
	where += fmt.Sprintf(" ORDER BY CASE COALESCE(c.created_by_enterprise_id, '') WHEN $%d THEN 0 WHEN '' THEN 1 ELSE 2 END, c.created_at LIMIT 1", len(args))
	return r.scanOne(ctx, v, where, args)
}

func (r *CourseRepository) Search(ctx context.Context, v models.Viewer, f models.CourseFilter) ([]models.Course, int64, error) {
	where, args, orderBy, err := buildSearch(v, f)
	if err != nil {
		return nil, 0, err
	}
	limit, offset := pageBounds(f)

	whereArgs := args
	if strings.Contains(orderBy, "$") {
		whereArgs = args[:len(args)-1]
	}
	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT count(*)"+courseFrom+where, whereArgs...).Row().Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	queryArgs := make([]any, 0, len(args)+2)
	queryArgs = append(queryArgs, args...)
	queryArgs = append(queryArgs, limit, offset)

	sql := "SELECT " + courseSelectColumns + courseListColumns + courseFrom + where + " " + orderBy +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", limitPos, offsetPos)

	rows, err := r.db.WithContext(ctx).Raw(sql, queryArgs...).Rows()
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	out := make([]models.Course, 0, limit)
	for rows.Next() {
		var row courseRow
		var universityName, countryISO, countryName, partnerName *string
		if err := rows.Scan(append(row.dest(), &universityName, &countryISO, &countryName, &partnerName)...); err != nil {
			return nil, 0, mapError(err)
		}
		c, err := row.toDomain(v)
		if err != nil {
			return nil, 0, err
		}
		c.UniversityName, c.CountryISO = deref(universityName), deref(countryISO)
		c.CountryName, c.PartnerName = deref(countryName), deref(partnerName)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, mapError(err)
	}
	return out, total, nil
}

func (r *CourseRepository) FilterOptions(ctx context.Context, v models.Viewer, university string) ([]string, []string, error) {
	where, args, _, err := buildSearch(v, models.CourseFilter{University: university})
	if err != nil {
		return nil, nil, err
	}

	levels, err := r.distinctColumn(ctx, "c.level", where, args)
	if err != nil {
		return nil, nil, err
	}
	streams, err := r.distinctColumn(ctx, "c.stream", where, args)
	if err != nil {
		return nil, nil, err
	}
	return levels, streams, nil
}

func (r *CourseRepository) distinctColumn(ctx context.Context, col, where string, args []any) ([]string, error) {
	sql := "SELECT DISTINCT " + col + courseFrom + where +
		" AND " + col + " IS NOT NULL AND " + col + " <> '' ORDER BY " + col
	rows, err := r.db.WithContext(ctx).Raw(sql, args...).Rows()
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

// restore brings back a course the same partner deleted, overwriting only the
// values the sync sent. It reports false when there is nothing to restore.
// vals is courseValues, in insertColumns order.
func (r *CourseRepository) restore(ctx context.Context, c *models.Course, slug string, vals []any) (bool, error) {
	restored := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var id string
		if err := tx.Table("course").Select("course_id").
			Where("university_id = ? AND slug = ? AND created_by_enterprise_id = ? AND deleted_at IS NOT NULL",
				c.UniversityID, slug, c.CreatedByEnterpriseID).
			Where("NOT EXISTS (SELECT 1 FROM course live WHERE live.university_id = ? AND live.slug = ? AND live.deleted_at IS NULL)",
				c.UniversityID, slug).
			Order("deleted_at DESC").Limit(1).Scan(&id).Error; err != nil || id == "" {
			return err
		}
		if err := tx.Table("course").Where("course_id = ?", id).Updates(courseResyncChanges(vals)).Error; err != nil {
			return err
		}
		if err := tx.Table("course").Select("course_id, created_at, updated_at, updated_version").Where("course_id = ?", id).
			Row().Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt, &c.UpdatedVersion); err != nil {
			return err
		}
		restored = true
		return gormLog(tx, "course", id, actionUpdate, nil, c.CreatedByEnterpriseID, c.IsAsterconsult)
	})
	return restored, mapError(err)
}

// courseResyncChanges undeletes a course and sets only the values that were sent.
func courseResyncChanges(vals []any) map[string]any {
	changes := map[string]any{
		"deleted_at":      nil,
		"updated_at":      gorm.Expr("now()"),
		"updated_version": gorm.Expr("updated_version + 1"),
	}
	for i, col := range insertColumns {
		private := privateColumns[col]
		shared := col != "status" && col != "is_verified" && slices.Contains(updateColumns, col)
		if (!private && !shared) || isUnsent(vals[i]) {
			continue
		}
		switch v := vals[i].(type) {
		case []byte: // jsonb
			if private { // merge, so other enterprises' keys are kept
				changes[col] = gorm.Expr(col+" || ?::jsonb", string(v))
			} else {
				changes[col] = string(v)
			}
		case []string:
			changes[col] = pq.StringArray(v)
		default:
			changes[col] = v
		}
	}
	return changes
}

// isUnsent reports whether a courseValues entry is the default for "not sent".
func isUnsent(v any) bool {
	if b, ok := v.([]byte); ok {
		return string(b) == "{}" || string(b) == "[]" || string(b) == "null"
	}
	r := reflect.ValueOf(v)
	return !r.IsValid() || r.IsZero() || (r.Kind() == reflect.Slice && r.Len() == 0)
}

func (r *CourseRepository) Insert(ctx context.Context, c *models.Course, slug string, provided map[string]json.RawMessage) error {
	priv, err := privateInsertValues(c, provided)
	if err != nil {
		return err
	}
	cols := insertColumns
	vals := courseValues(c, slug, priv)
	if c.ID == "" {
		cols = cols[1:]
		vals = vals[1:]
	}

	ph := make([]string, len(vals))
	for i := range vals {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	sql := "INSERT INTO course (" + strings.Join(cols, ", ") + ") VALUES (" +
		strings.Join(ph, ", ") + ") RETURNING course_id, created_at, updated_at, updated_version"

	// a partner sending a deleted course again restores it instead of adding a new ID
	if c.CreatedByEnterpriseID != "" {
		if restored, err := r.restore(ctx, c, slug, courseValues(c, slug, priv)); restored || err != nil {
			return err
		}
	}

	return mapError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(sql, vals...).Row().Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt, &c.UpdatedVersion); err != nil {
			return err
		}
		return gormLog(tx, "course", c.ID, actionCreate, nil, c.CreatedByEnterpriseID, c.IsAsterconsult)
	}))
}

// Update saves the shared fields, and the private values that were sent under the
// course owner's key, so other enterprises' values are kept.
func (r *CourseRepository) Update(ctx context.Context, v models.Viewer, c *models.Course, private map[string]json.RawMessage) error {
	owned, err := privateInsertValues(c, private)
	if err != nil {
		return err
	}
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
	for col, value := range owned {
		args = append(args, string(value))
		set = append(set, fmt.Sprintf("%s = %s || $%d::jsonb", col, col, len(args)))
	}
	sql := "UPDATE course SET " + strings.Join(set, ", ") + ", updated_version = updated_version + 1, updated_at = now()" +
		fmt.Sprintf(" WHERE course_id = $%d AND (COALESCE(created_by_enterprise_id, '') = $%d OR $%d) RETURNING updated_version", idPos, ownerPos, ownerPos+1)
	return mapError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		old, err := gormSnapshot(tx, "course", c.ID)
		if err != nil {
			return err
		}
		if err := tx.Raw(sql, args...).Row().Scan(&c.UpdatedVersion); err != nil {
			return err
		}
		return gormLog(tx, "course", c.ID, actionUpdate, old, v.EnterpriseID, v.IsPlatform)
	}))
}

func (r *CourseRepository) SetPrivate(ctx context.Context, v models.Viewer, id, field string, value json.RawMessage) error {
	if !privateColumns[field] {
		return domainerror.ErrCourseUnknownField
	}
	if !json.Valid(value) {
		return domainerror.ErrCourseInvalidPrivateValue
	}
	sql := fmt.Sprintf(
		"UPDATE course SET %s = jsonb_set(%s, ARRAY[$1], $2::jsonb, true), updated_version = updated_version + 1, updated_at = now() "+
			"WHERE course_id = $3 AND (COALESCE(created_by_enterprise_id, '') = $1 OR $4)",
		field, field,
	)
	return r.execAndLog(ctx, v, id, actionUpdate, sql, v.EnterpriseID, []byte(value), id, v.IsPlatform)
}

func (r *CourseRepository) Publish(ctx context.Context, v models.Viewer, id string) error {
	sql := "UPDATE course SET status = 'PUBLISHED', updated_version = updated_version + 1, updated_at = now() " +
		"WHERE course_id = $1 AND deleted_at IS NULL AND (COALESCE(created_by_enterprise_id, '') = $2 OR $3)"
	return r.execAndLog(ctx, v, id, actionUpdate, sql, id, v.EnterpriseID, v.IsPlatform)
}

func (r *CourseRepository) SoftDelete(ctx context.Context, v models.Viewer, id string) error {
	sql := "UPDATE course SET deleted_at = now(), updated_version = updated_version + 1, updated_at = now() " +
		"WHERE course_id = $1 AND (COALESCE(created_by_enterprise_id, '') = $2 OR $3) AND deleted_at IS NULL"
	return r.execAndLog(ctx, v, id, actionDelete, sql, id, v.EnterpriseID, v.IsPlatform)
}
func (r *CourseRepository) execAndLog(ctx context.Context, v models.Viewer, id, action, query string, args ...any) error {
	return mapError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		old, err := gormSnapshot(tx, "course", id)
		if err != nil {
			return err
		}
		res := tx.Exec(query, args...)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domainerror.ErrCourseNotFound
		}
		return gormLog(tx, "course", id, action, old, v.EnterpriseID, v.IsPlatform)
	}))
}
