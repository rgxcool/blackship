package postgres

import (
	"encoding/json"
	"fmt"
	"time"

	"centralize-directory/internal/course/domain"
)

// courseSelectColumns is the shared column list used by every course read.
// The order MUST match courseRow.dest().
const courseSelectColumns = "c.course_id, c.university_id, c.created_by_enterprise_id, " +
	"c.is_asterconsult, c.course_name, c.course_code, c.slug, c.status, c.is_online, " +
	"c.is_verified, c.level, c.level_code, c.degree, c.stream, c.faculty, c.faculty_code, " +
	"c.course_language, c.duration, c.duration_unit, c.duration_months, c.course_period, " +
	"c.interview_required, c.intake_months, c.fee_currency, c.start_date, c.next_start_date, " +
	"c.deadline, c.waiver_valid_until, c.country_service_id, c.basic_course_details, c.info, " +
	"c.specialization, c.campus_location, c.tags, c.pathway, c.course_metadata, c.is_feature, " +
	"c.is_publish_to_provider_hub, c.marquee, c.intakes, c.tuition_fee, c.application_fee_waiver, " +
	"c.scholarship, c.requirement_overrides, c.proficiency_test_score, c.notes, c.commission, " +
	"c.admission, c.contacts, c.document_checklist, c.created_at, c.updated_at, c.deleted_at, " +
	"u.name, u.location, u.country_iso"

// courseRow is the raw database row. jsonb columns are kept as bytes and
// decoded per-viewer afterwards.
type courseRow struct {
	CourseID                string
	UniversityID            string
	CreatedByEnterpriseID   string
	IsAsterconsult          bool
	CourseName              string
	CourseCode              *string
	Slug                    string
	Status                  string
	IsOnline                bool
	IsVerified              bool
	Level                   *string
	LevelCode               *string
	Degree                  *string
	Stream                  *string
	Faculty                 *string
	FacultyCode             *string
	CourseLanguage          *string
	Duration                *int
	DurationUnit            *string
	DurationMonths          *int16
	CoursePeriod            *string
	InterviewRequired       bool
	IntakeMonths            []string
	FeeCurrency             *string
	StartDate               *time.Time
	NextStartDate           *time.Time
	Deadline                *time.Time
	WaiverValidUntil        *time.Time
	CountryServiceID        *string
	BasicCourseDetails      []byte
	Info                    []byte
	Specialization          []byte
	CampusLocation          []byte
	Tags                    []byte
	Pathway                 []byte
	CourseMetadata          []byte
	IsFeature               []byte
	IsPublishToProviderHub  []byte
	Marquee                 []byte
	Intakes                 []byte
	TuitionFee              []byte
	ApplicationFeeWaiver    []byte
	Scholarship             []byte
	RequirementOverrides    []byte
	ProficiencyTestScore    []byte
	Notes                   []byte
	Commission              []byte
	Admission               []byte
	Contacts                []byte
	DocumentChecklist       []byte
	CreatedAt               time.Time
	UpdatedAt               time.Time
	DeletedAt               *time.Time
	UniversityName          string
	UniversityLocation      *string
	CountryISO              string
}

// dest returns one pointer per column in courseSelectColumns order.
func (r *courseRow) dest() []any {
	return []any{
		&r.CourseID, &r.UniversityID, &r.CreatedByEnterpriseID,
		&r.IsAsterconsult, &r.CourseName, &r.CourseCode, &r.Slug, &r.Status, &r.IsOnline,
		&r.IsVerified, &r.Level, &r.LevelCode, &r.Degree, &r.Stream, &r.Faculty, &r.FacultyCode,
		&r.CourseLanguage, &r.Duration, &r.DurationUnit, &r.DurationMonths, &r.CoursePeriod,
		&r.InterviewRequired, &r.IntakeMonths, &r.FeeCurrency, &r.StartDate, &r.NextStartDate,
		&r.Deadline, &r.WaiverValidUntil, &r.CountryServiceID, &r.BasicCourseDetails, &r.Info,
		&r.Specialization, &r.CampusLocation, &r.Tags, &r.Pathway, &r.CourseMetadata, &r.IsFeature,
		&r.IsPublishToProviderHub, &r.Marquee, &r.Intakes, &r.TuitionFee, &r.ApplicationFeeWaiver,
		&r.Scholarship, &r.RequirementOverrides, &r.ProficiencyTestScore, &r.Notes, &r.Commission,
		&r.Admission, &r.Contacts, &r.DocumentChecklist, &r.CreatedAt, &r.UpdatedAt, &r.DeletedAt,
		&r.UniversityName, &r.UniversityLocation, &r.CountryISO,
	}
}

// privateRow is the enterprise-keyed slice of a course row.
type privateRow struct {
	isFeature              []byte
	isPublishToProviderHub []byte
	marquee                []byte
	intakes                []byte
	tuitionFee             []byte
	applicationFeeWaiver   []byte
	scholarship            []byte
	requirementOverrides   []byte
	proficiencyTestScore   []byte
	notes                  []byte
	commission             []byte
	admission              []byte
	contacts               []byte
	documentChecklist      []byte
}

func (r courseRow) private() privateRow {
	return privateRow{
		isFeature:              r.IsFeature,
		isPublishToProviderHub: r.IsPublishToProviderHub,
		marquee:                r.Marquee,
		intakes:                r.Intakes,
		tuitionFee:             r.TuitionFee,
		applicationFeeWaiver:   r.ApplicationFeeWaiver,
		scholarship:            r.Scholarship,
		requirementOverrides:   r.RequirementOverrides,
		proficiencyTestScore:   r.ProficiencyTestScore,
		notes:                  r.Notes,
		commission:             r.Commission,
		admission:              r.Admission,
		contacts:               r.Contacts,
		documentChecklist:      r.DocumentChecklist,
	}
}

// viewerValues decodes the private columns for one viewer. An enterprise
// viewer sees its own key (including an explicit null); a platform viewer
// sees the owner's key and never another enterprise's null.
func (r privateRow) viewerValues(v domain.Viewer, ownerEnterpriseID string) (map[string]json.RawMessage, error) {
	key := v.EnterpriseID
	if v.IsPlatform {
		key = ownerEnterpriseID
	}

	out := map[string]json.RawMessage{}
	add := func(field string, raw []byte) error {
		if len(raw) == 0 {
			return nil
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			return fmt.Errorf("decode %s: %w", field, err)
		}
		val, ok := m[key]
		if !ok {
			return nil
		}
		if v.IsPlatform && string(val) == "null" {
			return nil
		}
		out[field] = val
		return nil
	}

	steps := []struct {
		field string
		raw   []byte
	}{
		{"is_feature", r.isFeature},
		{"is_publish_to_provider_hub", r.isPublishToProviderHub},
		{"marquee", r.marquee},
		{"intakes", r.intakes},
		{"tuition_fee", r.tuitionFee},
		{"application_fee_waiver", r.applicationFeeWaiver},
		{"scholarship", r.scholarship},
		{"requirement_overrides", r.requirementOverrides},
		{"proficiency_test_score", r.proficiencyTestScore},
		{"notes", r.notes},
		{"commission", r.commission},
		{"admission", r.admission},
		{"contacts", r.contacts},
		{"document_checklist", r.documentChecklist},
	}
	for _, s := range steps {
		if err := add(s.field, s.raw); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// privateColumns is the set of enterprise-keyed jsonb columns.
var privateColumns = map[string]bool{
	"is_feature":                true,
	"is_publish_to_provider_hub": true,
	"marquee":                   true,
	"intakes":                   true,
	"tuition_fee":               true,
	"application_fee_waiver":    true,
	"scholarship":               true,
	"requirement_overrides":     true,
	"proficiency_test_score":    true,
	"notes":                     true,
	"commission":                true,
	"admission":                 true,
	"contacts":                  true,
	"document_checklist":        true,
}

// privateInsertValues validates the provided private fields and wraps each
// value as { "<enterprise_id>": <value> } ready for a jsonb column.
func privateInsertValues(c *domain.Course, provided map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	eid := c.CreatedByEnterpriseID
	out := map[string]json.RawMessage{}
	for field, raw := range provided {
		if !privateColumns[field] {
			return nil, domain.ErrUnknownField
		}
		if !json.Valid(raw) {
			return nil, domain.ErrInvalidPrivateValue
		}
		wrapped, err := json.Marshal(map[string]json.RawMessage{eid: raw})
		if err != nil {
			return nil, domain.ErrInvalidPrivateValue
		}
		out[field] = wrapped
	}
	return out, nil
}

// ---------- row -> domain ----------

func (r courseRow) toDomain(v domain.Viewer) (domain.Course, error) {
	private, err := r.private().viewerValues(v, r.CreatedByEnterpriseID)
	if err != nil {
		return domain.Course{}, err
	}

	c := domain.Course{
		ID:                    r.CourseID,
		UniversityID:          r.UniversityID,
		UniversityName:        r.UniversityName,
		UniversityLocation:    deref(r.UniversityLocation),
		CountryISO:            r.CountryISO,
		CreatedByEnterpriseID: r.CreatedByEnterpriseID,
		IsAsterconsult:        r.IsAsterconsult,
		Name:                  r.CourseName,
		Code:                  deref(r.CourseCode),
		Slug:                  r.Slug,
		Status:                domain.Status(r.Status),
		IsOnline:              r.IsOnline,
		IsVerified:            r.IsVerified,
		Level:                 deref(r.Level),
		LevelCode:             deref(r.LevelCode),
		Degree:                deref(r.Degree),
		Stream:                deref(r.Stream),
		Faculty:               deref(r.Faculty),
		FacultyCode:           deref(r.FacultyCode),
		Language:              deref(r.CourseLanguage),
		Duration:              r.Duration,
		DurationUnit:          deref(r.DurationUnit),
		DurationMonths:        r.DurationMonths,
		CoursePeriod:          deref(r.CoursePeriod),
		InterviewRequired:     r.InterviewRequired,
		IntakeMonths:          r.IntakeMonths,
		FeeCurrency:           deref(r.FeeCurrency),
		StartDate:             r.StartDate,
		NextStartDate:         r.NextStartDate,
		Deadline:              r.Deadline,
		WaiverValidUntil:      r.WaiverValidUntil,
		CountryServiceID:      deref(r.CountryServiceID),
		BasicCourseDetails:    json.RawMessage(r.BasicCourseDetails),
		Info:                  json.RawMessage(r.Info),
		Specialization:        json.RawMessage(r.Specialization),
		CampusLocation:        json.RawMessage(r.CampusLocation),
		Tags:                  json.RawMessage(r.Tags),
		Pathway:               json.RawMessage(r.Pathway),
		CourseMetadata:        json.RawMessage(r.CourseMetadata),
		Private:               private,
		CreatedAt:             r.CreatedAt,
		UpdatedAt:             r.UpdatedAt,
		DeletedAt:             r.DeletedAt,
	}
	return c, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}