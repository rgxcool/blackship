package rest_mapper

import (
	"common"
	"encoding/json"
	"strings"
	"time"

	"models"
)

// ListCoursesBody carries the fields used to filter courses.
type ListCoursesBody struct {
	Query          string `json:"query,omitempty" maxLength:"255" doc:"Free-text search over course name and code"`
	Keyword        string `json:"keyword,omitempty" maxLength:"255" doc:"Search over title, code, ID and university country"`
	PartnerSearch  string `json:"partner_search,omitempty" maxLength:"255" doc:"Partial partner name or partner ID"`
	IsAsterconsult *bool  `json:"is_asterconsult,omitempty" doc:"Only courses with this is_asterconsult value"`

	OwnerRegistryIDs []string `json:"owner_registry_ids,omitempty" maxItems:"50" doc:"GOD registry ids; only courses at universities those enterprises created or hold an agreement for"`
	PublishedOnly    bool     `json:"published_only,omitempty" doc:"Only published courses at non-draft universities"`

	Sort string `json:"sort,omitempty" enum:"relevance,tuition-low,tuition-high" doc:"Result ordering"`

	Country        string `json:"country,omitempty" maxLength:"3" doc:"ISO-3 country code, e.g. AUS"`
	University     string `json:"university,omitempty" maxLength:"255" doc:"Case-insensitive partial match on university name"`
	Level          string `json:"level,omitempty" doc:"Course level, e.g. Undergraduate, Postgraduate"`
	Stream         string `json:"stream,omitempty" doc:"Stream of study, e.g. Engineering, Business"`
	Faculty        string `json:"faculty,omitempty" doc:"Faculty name"`
	Specialization string `json:"specialization,omitempty" doc:"Specialization name"`
	Duration       string `json:"duration,omitempty" enum:"Under 1 Year,1–2 Years,2–3 Years,3+ Years" doc:"Course duration band"`
	Intake         string `json:"intake,omitempty" maxLength:"3" doc:"Three-letter intake month, e.g. JAN"`
	Language       string `json:"language,omitempty" doc:"Teaching language"`
	Partner        string `json:"partner,omitempty" doc:"Partner name"`

	MinimumTuition string `json:"minimum_tuition,omitempty" doc:"Lower tuition bound"`
	MaximumTuition string `json:"maximum_tuition,omitempty" doc:"Upper tuition bound"`

	Scholarship        string `json:"scholarship,omitempty" enum:"available,unavailable" doc:"Filter by scholarship availability"`
	ScholarshipMode    string `json:"scholarship_mode,omitempty" enum:"flat,percentage" default:"flat" doc:"Scholarship amount type"`
	MinimumScholarship string `json:"minimum_scholarship,omitempty" doc:"Lower scholarship bound"`
	MaximumScholarship string `json:"maximum_scholarship,omitempty" doc:"Upper scholarship bound"`

	Verified        string `json:"verified,omitempty" enum:"true,false" doc:"Only verified courses"`
	InterviewNeeded string `json:"interview_needed,omitempty" enum:"true,false" doc:"Only courses that require an interview"`

	Page  int `json:"page,omitempty" default:"1" minimum:"1" doc:"Page number, 1-based"`
	Limit int `json:"limit,omitempty" default:"20" minimum:"1" maximum:"100" doc:"Results per page"`
}

// CourseResponse is the full representation of a single course.
type CourseResponse struct {
	ID                    string `json:"id"`
	UniversityID          string `json:"university_id"`
	CreatedByEnterpriseID string `json:"created_by_enterprise_id"`
	IsAsterconsult        bool   `json:"is_asterconsult"`
	UpdatedVersion        int64  `json:"updated_version"`
	Name                  string `json:"title"`
	Code                  string `json:"code,omitempty"`

	Status         string     `json:"status"`
	IsOnline       bool       `json:"is_online"`
	IsVerified     bool       `json:"verified"`
	Level          string     `json:"level,omitempty"`
	LevelCode      string     `json:"level_code,omitempty"`
	Degree         string     `json:"degree,omitempty"`
	Stream         string     `json:"stream,omitempty"`
	Faculty        string     `json:"faculty,omitempty"`
	FacultyCode    string     `json:"faculty_code,omitempty"`
	Language       string     `json:"language,omitempty"`
	Duration       *int       `json:"duration,omitempty"`
	DurationUnit   string     `json:"duration_unit,omitempty"`
	DurationMonths *int16     `json:"duration_months,omitempty"`
	CoursePeriod   string     `json:"course_period,omitempty"`
	Interview      bool       `json:"interview_required"`
	IntakeMonths   []string   `json:"intakes"`
	FeeCurrency    string     `json:"fee_currency,omitempty"`
	StartDate      *time.Time `json:"start_date,omitempty"`
	NextStartDate  *time.Time `json:"next_start_date,omitempty"`
	Deadline       *time.Time `json:"deadline,omitempty"`

	BasicCourseDetails json.RawMessage `json:"basic_course_details,omitempty"`
	Info               json.RawMessage `json:"info,omitempty"`
	Specialization     json.RawMessage `json:"specialization,omitempty"`
	CampusLocation     json.RawMessage `json:"campus_location,omitempty"`
	Tags               json.RawMessage `json:"tags,omitempty"`
	Pathway            json.RawMessage `json:"pathway,omitempty"`
	CourseMetadata     json.RawMessage `json:"course_metadata,omitempty"`

	// Tuition and scholarship (enterprise-specific)
	TuitionFee  json.RawMessage `json:"tuition_fee,omitempty"`
	Scholarship json.RawMessage `json:"scholarship,omitempty"`

	Private map[string]json.RawMessage `json:"private,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CourseDetailUniversity is the owning university reference embedded in the
// full details view. The caller can fetch the full university separately.
type CourseDetailUniversity struct {
	ID string `json:"id"`
}

// CourseDetailResponse is the full details view of a single course: every
// scalar column, all jsonb sections and the caller's private slice, plus the
// owning university reference. It embeds CourseResponse so the JSON is flat.
type GetCourseByIDRequest struct {
	common.EnterpriseHeader
	ID             string `path:"id" maxLength:"16"`
	DetailsOfOwner bool   `query:"details_of_owner" doc:"Return the owner's private fields instead of the caller's"`
}

type CourseDetailResponse struct {
	CourseResponse
	University CourseDetailUniversity `json:"university"`
}

// CourseListItem is the shape delivered for each filtered course result.

type CourseListItem struct {
	ID                    string `json:"id"`
	UniversityID          string `json:"university_id"`
	CreatedByEnterpriseID string `json:"created_by_enterprise_id"`
	IsAsterconsult        bool   `json:"is_asterconsult"`
	UpdatedVersion        int64  `json:"updated_version"`
	Name                  string `json:"title"`
	Code                  string `json:"code,omitempty"`

	UniversityName string `json:"university_name,omitempty"`
	CountryISO     string `json:"country_iso,omitempty"`
	CountryName    string `json:"country_name,omitempty"`
	PartnerName    string `json:"partner_name,omitempty"`

	Status     string `json:"status"`
	IsOnline   bool   `json:"is_online"`
	IsVerified bool   `json:"verified"`

	Level       string `json:"level,omitempty"`
	LevelCode   string `json:"level_code,omitempty"`
	Degree      string `json:"degree,omitempty"`
	Stream      string `json:"stream,omitempty"`
	Faculty     string `json:"faculty,omitempty"`
	FacultyCode string `json:"faculty_code,omitempty"`
	Language    string `json:"language,omitempty"`

	DurationMonths *int16   `json:"duration_months,omitempty"`
	DurationUnit   string   `json:"duration_unit,omitempty"`
	CoursePeriod   string   `json:"course_period,omitempty"`
	Interview      bool     `json:"interview_required"`
	IntakeMonths   []string `json:"intakes"`
	FeeCurrency    string   `json:"fee_currency,omitempty"`

	Info           json.RawMessage `json:"info,omitempty"`
	Specialization json.RawMessage `json:"specialization,omitempty"`
	CampusLocation json.RawMessage `json:"campus_location,omitempty"`
	Tags           json.RawMessage `json:"tags,omitempty"`
	Pathway        json.RawMessage `json:"pathway,omitempty"`
	CourseMetadata json.RawMessage `json:"course_metadata,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListCoursesResponse is one page of filtered course results.
type ListCoursesResponse struct {
	Items       []CourseListItem `json:"items"`
	HasNext     bool             `json:"has_next"`
	HasPrevious bool             `json:"has_previous"`
	Total       int64            `json:"total"`
	Page        int              `json:"page"`
	Limit       int              `json:"limit"`
}

// GetCourseFilterOptionsBody scopes the filter options to one university.
type GetCourseFilterOptionsBody struct {
	University string `json:"university,omitempty" maxLength:"255" doc:"University name; empty means every university"`
}

// CourseFilterOptionsResponse carries the selectable levels and streams.
type CourseFilterOptionsResponse struct {
	Levels  []string `json:"levels"`
	Streams []string `json:"streams"`
}

type PreflightInput struct{}

type PreflightOutput struct {
	Allow       string `header:"Allow"`
	AcceptQuery string `header:"Accept-Query"`
}

type CreateCourseBody struct {
	UniversityID     string     `json:"university_id" minLength:"1" maxLength:"16" doc:"Owning university"`
	Name             string     `json:"title" minLength:"1" maxLength:"255" doc:"Course name"`
	Code             string     `json:"code,omitempty" maxLength:"100"`
	IsOnline         bool       `json:"is_online,omitempty"`
	Level            string     `json:"level,omitempty"`
	LevelCode        string     `json:"level_code,omitempty"`
	Degree           string     `json:"degree,omitempty"`
	Stream           string     `json:"stream,omitempty"`
	Faculty          string     `json:"faculty,omitempty"`
	FacultyCode      string     `json:"faculty_code,omitempty"`
	Language         string     `json:"language,omitempty"`
	Duration         *int       `json:"duration,omitempty"`
	DurationUnit     string     `json:"duration_unit,omitempty"`
	DurationMonths   *int16     `json:"duration_months,omitempty"`
	CoursePeriod     string     `json:"course_period,omitempty"`
	Interview        bool       `json:"interview_required,omitempty"`
	IntakeMonths     []string   `json:"intakes,omitempty"`
	FeeCurrency      string     `json:"fee_currency,omitempty"`
	CountryServiceID string     `json:"country_service_id,omitempty"`
	StartDate        *time.Time `json:"start_date,omitempty"`

	BasicCourseDetails json.RawMessage `json:"basic_course_details,omitempty"`
	Info               json.RawMessage `json:"info,omitempty"`
	Specialization     json.RawMessage `json:"specialization,omitempty"`
	CampusLocation     json.RawMessage `json:"campus_location,omitempty"`
	Tags               json.RawMessage `json:"tags,omitempty"`
	Pathway            json.RawMessage `json:"pathway,omitempty"`
	CourseMetadata     json.RawMessage `json:"course_metadata,omitempty"`

	// Tuition and scholarship (enterprise-specific)
	TuitionFee  json.RawMessage `json:"tuition_fee,omitempty"`
	Scholarship json.RawMessage `json:"scholarship,omitempty"`

	Private map[string]json.RawMessage `json:"private,omitempty" doc:"Your company's private fields"`
}

// UpdateCourseBody: a field that is left out is left unchanged.
type UpdateCourseBody struct {
	Name           *string    `json:"title,omitempty" minLength:"1" maxLength:"255"`
	Code           *string    `json:"code,omitempty" maxLength:"100"`
	IsOnline       *bool      `json:"is_online,omitempty"`
	Level          *string    `json:"level,omitempty"`
	LevelCode      *string    `json:"level_code,omitempty"`
	Degree         *string    `json:"degree,omitempty"`
	Stream         *string    `json:"stream,omitempty"`
	Faculty        *string    `json:"faculty,omitempty"`
	FacultyCode    *string    `json:"faculty_code,omitempty"`
	Language       *string    `json:"language,omitempty"`
	Duration       *int       `json:"duration,omitempty"`
	DurationUnit   *string    `json:"duration_unit,omitempty"`
	DurationMonths *int16     `json:"duration_months,omitempty"`
	CoursePeriod   *string    `json:"course_period,omitempty"`
	Interview      *bool      `json:"interview_required,omitempty"`
	IntakeMonths   *[]string  `json:"intakes,omitempty"`
	FeeCurrency    *string    `json:"fee_currency,omitempty"`
	Status         *string    `json:"status,omitempty" enum:"DRAFT,PUBLISHED"`
	StartDate      *time.Time `json:"start_date,omitempty"`

	BasicCourseDetails json.RawMessage `json:"basic_course_details,omitempty"`
	Info               json.RawMessage `json:"info,omitempty"`
	Specialization     json.RawMessage `json:"specialization,omitempty"`
	CampusLocation     json.RawMessage `json:"campus_location,omitempty"`
	Tags               json.RawMessage `json:"tags,omitempty"`
	Pathway            json.RawMessage `json:"pathway,omitempty"`
	CourseMetadata     json.RawMessage `json:"course_metadata,omitempty"`

	// Tuition and scholarship (enterprise-specific)
	TuitionFee  *json.RawMessage `json:"tuition_fee,omitempty"`
	Scholarship *json.RawMessage `json:"scholarship,omitempty"`
}

type SetPrivateBody struct {
	Value json.RawMessage `json:"value" doc:"JSON value to store for your company"`
}

type SetPrivateInput struct {
	common.EnterpriseHeader
	ID    string `path:"id" maxLength:"16"`
	Field string `path:"field" maxLength:"64"`
	Body  SetPrivateBody
}

func (b *ListCoursesBody) ApplyDefaults() {
	if b.ScholarshipMode == "" {
		b.ScholarshipMode = "flat"
	}
	if b.Page == 0 {
		b.Page = 1
	}
	if b.Limit == 0 {
		b.Limit = 20
	}
}

func (b ListCoursesBody) ToFilter() models.CourseFilter {
	f := models.CourseFilter{
		Query:         b.Query,
		Keyword:       strings.TrimSpace(b.Keyword),
		PartnerSearch: strings.TrimSpace(b.PartnerSearch),

		IsAsterconsult:   b.IsAsterconsult,
		OwnerRegistryIDs: b.OwnerRegistryIDs,
		PublishedOnly:    b.PublishedOnly,

		Sort:       b.Sort,
		Country:    strings.ToUpper(strings.TrimSpace(b.Country)),
		University: strings.TrimSpace(b.University),
		Level:      b.Level,
		Stream:     b.Stream,
		Faculty:    b.Faculty,

		Specialization: b.Specialization,
		Duration:       b.Duration,
		Intake:         strings.ToUpper(strings.TrimSpace(b.Intake)),
		Language:       b.Language,
		Partner:        b.Partner,

		MinimumTuition: b.MinimumTuition,
		MaximumTuition: b.MaximumTuition,

		Scholarship:        b.Scholarship,
		ScholarshipMode:    b.ScholarshipMode,
		MinimumScholarship: b.MinimumScholarship,
		MaximumScholarship: b.MaximumScholarship,

		Page:  b.Page,
		Limit: b.Limit,
	}
	switch strings.ToLower(b.Verified) {
	case "true":
		f.Verified = true
	}
	switch strings.ToLower(b.InterviewNeeded) {
	case "true":
		f.InterviewNeeded = true
	}
	return f
}

func toListItem(c models.Course) CourseListItem {
	return CourseListItem{
		ID:                    c.ID,
		UniversityID:          c.UniversityID,
		CreatedByEnterpriseID: c.CreatedByEnterpriseID,
		IsAsterconsult:        c.IsAsterconsult,
		UpdatedVersion:        c.UpdatedVersion,
		Name:                  c.Name,
		Code:                  c.Code,
		UniversityName:        c.UniversityName,
		CountryISO:            c.CountryISO,
		CountryName:           c.CountryName,
		PartnerName:           c.PartnerName,
		Status:                string(c.Status),
		IsOnline:              c.IsOnline,
		IsVerified:            c.IsVerified,
		Level:                 c.Level,
		LevelCode:             c.LevelCode,
		Degree:                c.Degree,
		Stream:                c.Stream,
		Faculty:               c.Faculty,
		FacultyCode:           c.FacultyCode,
		Language:              c.Language,
		DurationMonths:        c.DurationMonths,
		DurationUnit:          c.DurationUnit,
		CoursePeriod:          c.CoursePeriod,
		Interview:             c.InterviewRequired,
		IntakeMonths:          NonNilStrings(c.IntakeMonths),

		FeeCurrency:    c.FeeCurrency,
		Info:           c.Info,
		Specialization: c.Specialization,
		CampusLocation: c.CampusLocation,
		Tags:           c.Tags,
		Pathway:        c.Pathway,
		CourseMetadata: c.CourseMetadata,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
}

func ToListCoursesResponse(items []models.Course, total int64, page, limit int) ListCoursesResponse {
	out := make([]CourseListItem, 0, len(items))
	for _, c := range items {
		out = append(out, toListItem(c))
	}
	totalPages := 0
	if limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return ListCoursesResponse{
		Items:       out,
		Total:       total,
		Page:        page,
		Limit:       limit,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

func ToCourseFilterOptionsResponse(levels, streams []string) CourseFilterOptionsResponse {
	return CourseFilterOptionsResponse{
		Levels:  NonNilStrings(levels),
		Streams: NonNilStrings(streams),
	}
}

func ToCourseResponse(c *models.Course) CourseResponse {
	return CourseResponse{
		ID:                    c.ID,
		UniversityID:          c.UniversityID,
		CreatedByEnterpriseID: c.CreatedByEnterpriseID,
		IsAsterconsult:        c.IsAsterconsult,
		UpdatedVersion:        c.UpdatedVersion,
		Name:                  c.Name,
		Code:                  c.Code,
		Status:                string(c.Status),
		IsOnline:              c.IsOnline,
		IsVerified:            c.IsVerified,
		Level:                 c.Level,
		LevelCode:             c.LevelCode,
		Degree:                c.Degree,
		Stream:                c.Stream,
		Faculty:               c.Faculty,
		FacultyCode:           c.FacultyCode,
		Language:              c.Language,
		Duration:              c.Duration,
		DurationUnit:          c.DurationUnit,
		DurationMonths:        c.DurationMonths,
		CoursePeriod:          c.CoursePeriod,
		Interview:             c.InterviewRequired,
		IntakeMonths:          NonNilStrings(c.IntakeMonths),
		FeeCurrency:           c.FeeCurrency,
		StartDate:             c.StartDate,
		NextStartDate:         c.NextStartDate,
		Deadline:              c.Deadline,
		BasicCourseDetails:    c.BasicCourseDetails,
		Info:                  c.Info,
		Specialization:        c.Specialization,
		CampusLocation:        c.CampusLocation,
		Tags:                  c.Tags,
		Pathway:               c.Pathway,
		CourseMetadata:        c.CourseMetadata,
		TuitionFee:            c.TuitionFee,
		Scholarship:           c.Scholarship,
		Private:               c.Private,
		CreatedAt:             c.CreatedAt,
		UpdatedAt:             c.UpdatedAt,
	}
}

func ToCourseDetailResponse(c *models.Course) CourseDetailResponse {
	return CourseDetailResponse{
		CourseResponse: ToCourseResponse(c),
		University: CourseDetailUniversity{
			ID: c.UniversityID,
		},
	}
}

func NonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
