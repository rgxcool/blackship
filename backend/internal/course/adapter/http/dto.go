package http

import (
	"encoding/json"
	"strings"
	"time"

	"centralize-directory/internal/course/domain"
	"centralize-directory/internal/course/port"
)

// ---------- request bodies ----------
type FilterCoursesBody struct {
	Query          string `json:"query,omitempty" maxLength:"255" doc:"Free-text search over course name and code"`
	Sort           string `json:"sort,omitempty" enum:"relevance,tuition-low,tuition-high" doc:"Result ordering"`

	Country        string `json:"country,omitempty" maxLength:"3" doc:"ISO-3 country code, e.g. AUS"`
	University     string `json:"university,omitempty" maxLength:"255" doc:"University name"`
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

	Verified        *bool `json:"verified,omitempty" doc:"Only verified courses"`
	InterviewNeeded *bool `json:"interview_needed,omitempty" doc:"Only courses that require an interview"`

	Page  int `json:"page,omitempty" default:"1" minimum:"1" doc:"Page number, 1-based"`
	Limit int `json:"limit,omitempty" default:"20" minimum:"1" maximum:"100" doc:"Results per page"`
}

type ListCoursesInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16" doc:"Calling company's ID"`

	Query string `query:"query" maxLength:"255" doc:"Free-text search over course name and code"`
	Sort  string `query:"sort" enum:"relevance,tuition-low,tuition-high" doc:"Result ordering"`

	Country        string `query:"country" maxLength:"3" doc:"ISO-3 country code, e.g. AUS"`
	University     string `query:"university" maxLength:"255" doc:"University name"`
	Level          string `query:"level" doc:"Course level, e.g. Undergraduate, Postgraduate"`
	Stream         string `query:"stream" doc:"Stream of study, e.g. Engineering, Business"`
	Faculty        string `query:"faculty" doc:"Faculty name"`
	Specialization string `query:"specialization" doc:"Specialization name"`
	Duration       string `query:"duration" enum:"Under 1 Year,1–2 Years,2–3 Years,3+ Years" doc:"Course duration band"`
	Intake         string `query:"intake" maxLength:"3" doc:"Three-letter intake month, e.g. JAN"`
	Language       string `query:"language" doc:"Teaching language"`
	Partner        string `query:"partner" doc:"Partner name"`

	MinimumTuition string `query:"minimum_tuition" doc:"Lower tuition bound"`
	MaximumTuition string `query:"maximum_tuition" doc:"Upper tuition bound"`

	Scholarship        string `query:"scholarship" enum:"available,unavailable" doc:"Filter by scholarship availability"`
	ScholarshipMode    string `query:"scholarship_mode" enum:"flat,percentage" default:"flat" doc:"Scholarship amount type"`
	MinimumScholarship string `query:"minimum_scholarship" doc:"Lower scholarship bound"`
	MaximumScholarship string `query:"maximum_scholarship" doc:"Upper scholarship bound"`

	Verified        string `query:"verified" enum:"true,false" doc:"Only verified courses"`
	InterviewNeeded string `query:"interview_needed" enum:"true,false" doc:"Only courses that require an interview"`

	Page  int `query:"page" default:"1" minimum:"1" doc:"Page number, 1-based"`
	Limit int `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Results per page"`
}

// ---------- responses ----------

// CourseResponse is the full representation of a single course.
type CourseResponse struct {
	ID           string `json:"id"`
	UniversityID string `json:"university_id"`
	Name         string `json:"title"`
	Code         string `json:"code,omitempty"`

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
type CourseDetailResponse struct {
	CourseResponse
	University CourseDetailUniversity `json:"university"`
}

// CourseListItem is the shape delivered for each filtered course result.

type CourseListItem struct {
	ID           string `json:"id"`
	UniversityID string `json:"university_id"`
	Name         string `json:"title"`
	Code         string `json:"code,omitempty"`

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

// ---------- filter option requests / responses ----------

// GetCourseFilterOptionsInput asks for the level and stream options
type GetCourseFilterOptionsInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16" doc:"Calling company's ID"`
	University   string `query:"university" maxLength:"255" doc:"University name; empty means every university"`
}

// CourseFilterOptionsResponse carries the selectable levels and streams.
type CourseFilterOptionsResponse struct {
	Levels  []string `json:"levels"`
	Streams []string `json:"streams"`
}

// ---------- huma operation inputs / outputs ----------

type ListCoursesOutput struct {
	Body ListCoursesResponse
}

type GetCourseFilterOptionsOutput struct {
	Body CourseFilterOptionsResponse
}

// ---------- create / update request bodies ----------

type CreateCourseBody struct {
	UniversityID     string   `json:"university_id" minLength:"1" maxLength:"16" doc:"Owning university"`
	Name             string   `json:"title" minLength:"1" maxLength:"255" doc:"Course name"`
	Code             string   `json:"code,omitempty" maxLength:"100"`
	IsOnline         bool     `json:"is_online,omitempty"`
	Level            string   `json:"level,omitempty"`
	LevelCode        string   `json:"level_code,omitempty"`
	Degree           string   `json:"degree,omitempty"`
	Stream           string   `json:"stream,omitempty"`
	Faculty          string   `json:"faculty,omitempty"`
	FacultyCode      string   `json:"faculty_code,omitempty"`
	Language         string   `json:"language,omitempty"`
	Duration         *int     `json:"duration,omitempty"`
	DurationUnit     string   `json:"duration_unit,omitempty"`
	DurationMonths   *int16   `json:"duration_months,omitempty"`
	CoursePeriod     string   `json:"course_period,omitempty"`
	Interview        bool     `json:"interview_required,omitempty"`
	IntakeMonths     []string `json:"intakes,omitempty"`
	FeeCurrency      string   `json:"fee_currency,omitempty"`
	CountryServiceID string   `json:"country_service_id,omitempty"`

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
	Name           *string   `json:"title,omitempty" minLength:"1" maxLength:"255"`
	Code           *string   `json:"code,omitempty" maxLength:"100"`
	IsOnline       *bool     `json:"is_online,omitempty"`
	Level          *string   `json:"level,omitempty"`
	LevelCode      *string   `json:"level_code,omitempty"`
	Degree         *string   `json:"degree,omitempty"`
	Stream         *string   `json:"stream,omitempty"`
	Faculty        *string   `json:"faculty,omitempty"`
	FacultyCode    *string   `json:"faculty_code,omitempty"`
	Language       *string   `json:"language,omitempty"`
	Duration       *int      `json:"duration,omitempty"`
	DurationUnit   *string   `json:"duration_unit,omitempty"`
	DurationMonths *int16    `json:"duration_months,omitempty"`
	CoursePeriod   *string   `json:"course_period,omitempty"`
	Interview      *bool     `json:"interview_required,omitempty"`
	IntakeMonths   *[]string `json:"intakes,omitempty"`
	FeeCurrency    *string   `json:"fee_currency,omitempty"`
	Status         *string   `json:"status,omitempty" enum:"DRAFT,PUBLISHED"`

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

// ---------- huma operation inputs ----------

type CreateCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	Body         CreateCourseBody
}

type GetCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
}

type UpdateCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
	Body         UpdateCourseBody
}

type SetPrivateInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
	Field        string `path:"field" maxLength:"64"`
	Body         SetPrivateBody
}

type PublishCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
}

type DeleteCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
}

type FilterCoursesInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	Body         FilterCoursesBody
}

type CourseOutput struct {
	Body CourseResponse
}

type CourseDetailOutput struct {
	Body CourseDetailResponse
}

type DeleteCourseOutput struct{}

type SetPrivateOutput struct{}

type PublishCourseOutput struct {
	Body CourseResponse
}

// ---------- DTO -> domain (requests) ----------

func (in ListCoursesInput) toFilter() domain.Filter {
	f := domain.Filter{
		Query:      in.Query,
		Sort:       in.Sort,
		Country:    strings.ToUpper(strings.TrimSpace(in.Country)),
		University: in.University,
		Level:      in.Level,
		Stream:     in.Stream,
		Faculty:    in.Faculty,

		Specialization: in.Specialization,
		Duration:       in.Duration,
		Intake:         strings.ToUpper(strings.TrimSpace(in.Intake)),
		Language:       in.Language,
		Partner:        in.Partner,

		MinimumTuition: in.MinimumTuition,
		MaximumTuition: in.MaximumTuition,

		Scholarship:        in.Scholarship,
		ScholarshipMode:    in.ScholarshipMode,
		MinimumScholarship: in.MinimumScholarship,
		MaximumScholarship: in.MaximumScholarship,

		Page:  in.Page,
		Limit: in.Limit,
	}
	switch strings.ToLower(in.Verified) {
	case "true":
		f.Verified = true
	}
	switch strings.ToLower(in.InterviewNeeded) {
	case "true":
		f.InterviewNeeded = true
	}
	return f
}

func (b FilterCoursesBody) toFilter() domain.Filter {
	f := domain.Filter{
		Query:      b.Query,
		Sort:       b.Sort,
		Country:    strings.ToUpper(strings.TrimSpace(b.Country)),
		University: b.University,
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
	if b.Verified != nil {
		f.Verified = *b.Verified
	}
	if b.InterviewNeeded != nil {
		f.InterviewNeeded = *b.InterviewNeeded
	}
	return f
}

// ---------- domain -> DTO (responses) ----------

func toListItem(c domain.Course) CourseListItem {
	return CourseListItem{
		ID:             c.ID,
		UniversityID:   c.UniversityID,
		Name:           c.Name,
		Code:           c.Code,
		Status:         string(c.Status),
		IsOnline:       c.IsOnline,
		IsVerified:     c.IsVerified,
		Level:          c.Level,
		LevelCode:      c.LevelCode,
		Degree:         c.Degree,
		Stream:         c.Stream,
		Faculty:        c.Faculty,
		FacultyCode:    c.FacultyCode,
		Language:       c.Language,
		DurationMonths: c.DurationMonths,
		DurationUnit:   c.DurationUnit,
		CoursePeriod:   c.CoursePeriod,
		Interview:      c.InterviewRequired,
		IntakeMonths:   nonNilStrings(c.IntakeMonths),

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

func toListResponse(items []domain.Course, total int64, page, limit int) ListCoursesResponse {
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

func toFilterOptionsResponse(levels, streams []string) CourseFilterOptionsResponse {
	return CourseFilterOptionsResponse{
		Levels:  nonNilStrings(levels),
		Streams: nonNilStrings(streams),
	}
}

func toResponse(c *domain.Course) CourseResponse {
	return CourseResponse{
		ID:                 c.ID,
		UniversityID:       c.UniversityID,
		Name:               c.Name,
		Code:               c.Code,
		Status:             string(c.Status),
		IsOnline:           c.IsOnline,
		IsVerified:         c.IsVerified,
		Level:              c.Level,
		LevelCode:          c.LevelCode,
		Degree:             c.Degree,
		Stream:             c.Stream,
		Faculty:            c.Faculty,
		FacultyCode:        c.FacultyCode,
		Language:           c.Language,
		Duration:           c.Duration,
		DurationUnit:       c.DurationUnit,
		DurationMonths:     c.DurationMonths,
		CoursePeriod:       c.CoursePeriod,
		Interview:          c.InterviewRequired,
		IntakeMonths:       nonNilStrings(c.IntakeMonths),
		FeeCurrency:        c.FeeCurrency,
		StartDate:          c.StartDate,
		NextStartDate:      c.NextStartDate,
		Deadline:           c.Deadline,
		BasicCourseDetails: c.BasicCourseDetails,
		Info:               c.Info,
		Specialization:     c.Specialization,
		CampusLocation:     c.CampusLocation,
		Tags:               c.Tags,
		Pathway:            c.Pathway,
		CourseMetadata:     c.CourseMetadata,
		TuitionFee:         c.TuitionFee,
		Scholarship:        c.Scholarship,
		Private:            c.Private,
		CreatedAt:          c.CreatedAt,
		UpdatedAt:          c.UpdatedAt,
	}
}

func toDetailResponse(c *domain.Course) CourseDetailResponse {
	return CourseDetailResponse{
		CourseResponse: toResponse(c),
		University: CourseDetailUniversity{
			ID: c.UniversityID,
		},
	}
}

// ---------- DTO -> port (create / update) ----------

func (b CreateCourseBody) toInput(viewer domain.Viewer) port.CreateInput {
	return port.CreateInput{
		Viewer:             viewer,
		UniversityID:       b.UniversityID,
		Name:               b.Name,
		Code:               b.Code,
		IsOnline:           b.IsOnline,
		Level:              b.Level,
		LevelCode:          b.LevelCode,
		Degree:             b.Degree,
		Stream:             b.Stream,
		Faculty:            b.Faculty,
		FacultyCode:        b.FacultyCode,
		Language:           b.Language,
		Duration:           b.Duration,
		DurationUnit:       b.DurationUnit,
		DurationMonths:     b.DurationMonths,
		CoursePeriod:       b.CoursePeriod,
		Interview:          b.Interview,
		IntakeMonths:       b.IntakeMonths,
		FeeCurrency:        b.FeeCurrency,
		CountryServiceID:   b.CountryServiceID,
		BasicCourseDetails: b.BasicCourseDetails,
		Info:               b.Info,
		Specialization:     b.Specialization,
		CampusLocation:     b.CampusLocation,
		Tags:               b.Tags,
		Pathway:            b.Pathway,
		CourseMetadata:     b.CourseMetadata,
		TuitionFee:         b.TuitionFee,
		Scholarship:        b.Scholarship,
		Private:            b.Private,
	}
}

func (b UpdateCourseBody) toInput(viewer domain.Viewer, id string) port.UpdateInput {
	in := port.UpdateInput{
		Viewer:             viewer,
		ID:                 id,
		Name:               b.Name,
		Code:               b.Code,
		IsOnline:           b.IsOnline,
		Level:              b.Level,
		LevelCode:          b.LevelCode,
		Degree:             b.Degree,
		Stream:             b.Stream,
		Faculty:            b.Faculty,
		FacultyCode:        b.FacultyCode,
		Language:           b.Language,
		Duration:           b.Duration,
		DurationUnit:       b.DurationUnit,
		DurationMonths:     b.DurationMonths,
		CoursePeriod:       b.CoursePeriod,
		Interview:          b.Interview,
		IntakeMonths:       b.IntakeMonths,
		FeeCurrency:        b.FeeCurrency,
		BasicCourseDetails: b.BasicCourseDetails,
		Info:               b.Info,
		Specialization:     b.Specialization,
		CampusLocation:     b.CampusLocation,
		Tags:               b.Tags,
		Pathway:            b.Pathway,
		CourseMetadata:     b.CourseMetadata,
		TuitionFee:         b.TuitionFee,
		Scholarship:        b.Scholarship,
	}
	if b.Status != nil {
		s := domain.Status(*b.Status)
		in.Status = &s
	}
	return in
}

// viewer builds the caller's viewer from the enterprise header.
func viewer(enterpriseID string) domain.Viewer {
	return domain.Viewer{EnterpriseID: enterpriseID}
}

// ---------- small converters ----------

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
