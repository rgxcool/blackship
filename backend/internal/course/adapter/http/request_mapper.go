package http

import (
	"encoding/json"
	"strings"

	"centralize-directory/internal/course/domain"
	"centralize-directory/internal/course/port"
)

// ---------- find / filter requests (GET) ----------

// FindCourseRequest lists courses with no criteria beyond scope and paging.
type FindCourseRequest struct {
	Page  int `query:"page" default:"1" minimum:"1"`
	Limit int `query:"limit" default:"20" minimum:"1" maximum:"100"`
}

func (r FindCourseRequest) ToModel() domain.Filter {
	return domain.Filter{Page: r.Page, Limit: r.Limit}
}

// FilterCourseRequest narrows the list by typed fields; free text is search.
type FilterCourseRequest struct {
	Page  int `query:"page" default:"1" minimum:"1"`
	Limit int `query:"limit" default:"20" minimum:"1" maximum:"100"`

	Search string `query:"search" maxLength:"255" doc:"Free-text search over course name and code"`
	Sort   string `query:"sort" enum:"relevance,tuition-low,tuition-high"`

	Country        string `query:"country" maxLength:"3" doc:"ISO-3 country code"`
	University     string `query:"university" maxLength:"255"`
	Level          string `query:"level"`
	Stream         string `query:"stream"`
	Faculty        string `query:"faculty"`
	Specialization string `query:"specialization"`
	Duration       string `query:"duration" enum:"Under 1 Year,1–2 Years,2–3 Years,3+ Years"`
	Intake         string `query:"intake" maxLength:"3"`
	Language       string `query:"language"`
	Partner        string `query:"partner"`

	MinimumTuition string `query:"minimum_tuition"`
	MaximumTuition string `query:"maximum_tuition"`

	Scholarship        string `query:"scholarship" enum:"available,unavailable"`
	ScholarshipMode    string `query:"scholarship_mode" enum:"flat,percentage" default:"flat"`
	MinimumScholarship string `query:"minimum_scholarship"`
	MaximumScholarship string `query:"maximum_scholarship"`

	Verified        string `query:"verified" enum:"true,false"`
	InterviewNeeded string `query:"interview_needed" enum:"true,false"`
}

func (r FilterCourseRequest) ToModel() domain.Filter {
	f := domain.Filter{
		Query:      r.Search,
		Sort:       r.Sort,
		Country:    strings.ToUpper(strings.TrimSpace(r.Country)),
		University: r.University,
		Level:      r.Level,
		Stream:     r.Stream,
		Faculty:    r.Faculty,

		Specialization: r.Specialization,
		Duration:       r.Duration,
		Intake:         strings.ToUpper(strings.TrimSpace(r.Intake)),
		Language:       r.Language,
		Partner:        r.Partner,

		MinimumTuition: r.MinimumTuition,
		MaximumTuition: r.MaximumTuition,

		Scholarship:        r.Scholarship,
		ScholarshipMode:    r.ScholarshipMode,
		MinimumScholarship: r.MinimumScholarship,
		MaximumScholarship: r.MaximumScholarship,

		Page:  r.Page,
		Limit: r.Limit,
	}
	switch strings.ToLower(r.Verified) {
	case "true":
		f.Verified = true
	}
	switch strings.ToLower(r.InterviewNeeded) {
	case "true":
		f.InterviewNeeded = true
	}
	return f
}

// ---------- get requests (GET) ----------

// GetCourseByIdRequest returns exactly one course by its id.
type GetCourseByIdRequest struct {
	ID string `query:"id" required:"true" maxLength:"16"`
}

// GetCourseFilterOptionsRequest returns every selectable filter option.
type GetCourseFilterOptionsRequest struct {
	University string `query:"university" maxLength:"255" doc:"University name; empty means every university"`
}

// ---------- create / update requests (POST) ----------

// CreateCourseRequest creates a course.
type CreateCourseRequest struct {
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

	Private map[string]json.RawMessage `json:"private,omitempty" doc:"Your company's private fields"`
}

func (r CreateCourseRequest) ToModel(viewer domain.Viewer) port.CreateInput {
	return port.CreateInput{
		Viewer:             viewer,
		UniversityID:       r.UniversityID,
		Name:               r.Name,
		Code:               r.Code,
		IsOnline:           r.IsOnline,
		Level:              r.Level,
		LevelCode:          r.LevelCode,
		Degree:             r.Degree,
		Stream:             r.Stream,
		Faculty:            r.Faculty,
		FacultyCode:        r.FacultyCode,
		Language:           r.Language,
		Duration:           r.Duration,
		DurationUnit:       r.DurationUnit,
		DurationMonths:     r.DurationMonths,
		CoursePeriod:       r.CoursePeriod,
		Interview:          r.Interview,
		IntakeMonths:       r.IntakeMonths,
		FeeCurrency:        r.FeeCurrency,
		CountryServiceID:   r.CountryServiceID,
		BasicCourseDetails: r.BasicCourseDetails,
		Info:               r.Info,
		Specialization:     r.Specialization,
		CampusLocation:     r.CampusLocation,
		Tags:               r.Tags,
		Pathway:            r.Pathway,
		CourseMetadata:     r.CourseMetadata,
		Private:            r.Private,
	}
}

// UpdateCourseRequest updates a course; a field left out is left unchanged.
type UpdateCourseRequest struct {
	ID             string    `json:"id" required:"true" maxLength:"16"`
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
}

func (r UpdateCourseRequest) ToModel(viewer domain.Viewer) port.UpdateInput {
	in := port.UpdateInput{
		Viewer:             viewer,
		ID:                 r.ID,
		Name:               r.Name,
		Code:               r.Code,
		IsOnline:           r.IsOnline,
		Level:              r.Level,
		LevelCode:          r.LevelCode,
		Degree:             r.Degree,
		Stream:             r.Stream,
		Faculty:            r.Faculty,
		FacultyCode:        r.FacultyCode,
		Language:           r.Language,
		Duration:           r.Duration,
		DurationUnit:       r.DurationUnit,
		DurationMonths:     r.DurationMonths,
		CoursePeriod:       r.CoursePeriod,
		Interview:          r.Interview,
		IntakeMonths:       r.IntakeMonths,
		FeeCurrency:        r.FeeCurrency,
		BasicCourseDetails: r.BasicCourseDetails,
		Info:               r.Info,
		Specialization:     r.Specialization,
		CampusLocation:     r.CampusLocation,
		Tags:               r.Tags,
		Pathway:            r.Pathway,
		CourseMetadata:     r.CourseMetadata,
	}
	if r.Status != nil {
		s := domain.Status(*r.Status)
		in.Status = &s
	}
	return in
}

// ---------- domain action requests (POST) ----------

// DeleteCourseByIdRequest deletes a course by id.
type DeleteCourseByIdRequest struct {
	ID string `json:"id" required:"true" maxLength:"16"`
}

// PublishCourseRequest publishes a course.
type PublishCourseRequest struct {
	ID string `json:"id" required:"true" maxLength:"16"`
}

// SetCoursePrivateRequest sets one of your company's private fields.
type SetCoursePrivateRequest struct {
	ID    string          `json:"id" required:"true" maxLength:"16"`
	Field string          `json:"field" required:"true" maxLength:"64"`
	Value json.RawMessage `json:"value" required:"true"`
}

// ---------- huma operation inputs ----------

type FindCoursesInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	FindCourseRequest
}

type FilterCoursesInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	FilterCourseRequest
}

type GetCourseByIdInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	GetCourseByIdRequest
}

type GetCourseFilterOptionsInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	GetCourseFilterOptionsRequest
}

type CreateCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         CreateCourseRequest
}

type UpdateCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         UpdateCourseRequest
}

type DeleteCourseByIdInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         DeleteCourseByIdRequest
}

type PublishCourseInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         PublishCourseRequest
}

type SetCoursePrivateInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         SetCoursePrivateRequest
}

// ---------- helpers ----------

// viewer builds the caller's viewer from the enterprise header.
func viewer(enterpriseID string) domain.Viewer {
	return domain.Viewer{EnterpriseID: enterpriseID}
}
