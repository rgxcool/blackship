package http

import (
	"encoding/json"
	"strings"
	"time"

	"centralize-directory/internal/course/domain"
)

// ---------- request bodies ----------

// ListCoursesInput
type ListCoursesInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16" doc:"Calling company's ID"`

	Query string `query:"query" maxLength:"255" doc:"Free-text search over course name and code"`
	Sort  string `query:"sort" enum:"relevance,tuition-low,tuition-high" doc:"Result ordering"`

	Country        string `query:"country" maxLength:"3" doc:"ISO-3 country code, e.g. AUS"`
	University     string `query:"university" maxLength:"255" doc:"University name"`
	Level          string `query:"level"`
	Stream         string `query:"stream"`
	Faculty        string `query:"faculty"`
	Specialization string `query:"specialization"`
	Duration       string `query:"duration" enum:"Under 1 Year,1–2 Years,2–3 Years,3+ Years"`
	Intake         string `query:"intake" maxLength:"3" doc:"Three-letter intake month, e.g. JAN"`
	Language       string `query:"language"`
	Partner        string `query:"partner"`

	MinimumTuition string `query:"minimum_tuition" doc:"Lower tuition bound"`
	MaximumTuition string `query:"maximum_tuition" doc:"Upper tuition bound"`

	Scholarship        string `query:"scholarship" enum:"available,unavailable"`
	ScholarshipMode    string `query:"scholarship_mode" enum:"flat,percentage" default:"flat"`
	MinimumScholarship string `query:"minimum_scholarship"`
	MaximumScholarship string `query:"maximum_scholarship"`

	Verified        string `query:"verified" enum:"true,false" doc:"Only verified courses"`
	InterviewNeeded string `query:"interview_needed" enum:"true,false" doc:"Only courses that require an interview"`

	Page  int `query:"page" default:"1" minimum:"1"`
	Limit int `query:"limit" default:"20" minimum:"1" maximum:"100"`
}

// ---------- responses ----------

// CourseListItem is the shape delivered for each filtered course result.

type CourseListItem struct {
	ID           string `json:"id"`
	UniversityID string `json:"university_id"`
	Name         string `json:"title"`
	Code         string `json:"code,omitempty"`
	Slug         string `json:"slug"`
	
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
	Items []CourseListItem `json:"items"`
	Total int64            `json:"total"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
}

// ---------- filter option requests / responses ----------

// GetCourseFilterOptionsInput asks for the level and stream options
type GetCourseFilterOptionsInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16" doc:"Calling company's ID"`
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

// ---------- domain -> DTO (responses) ----------

func toListItem(c domain.Course) CourseListItem {
	return CourseListItem{
		ID:             c.ID,
		UniversityID:   c.UniversityID,
		Name:           c.Name,
		Code:           c.Code,
		Slug:           c.Slug,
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
	return ListCoursesResponse{
		Items: out,
		Total: total,
		Page:  page,
		Limit: limit,
	}
}

func toFilterOptionsResponse(levels, streams []string) CourseFilterOptionsResponse {
	return CourseFilterOptionsResponse{
		Levels:  nonNilStrings(levels),
		Streams: nonNilStrings(streams),
	}
}

// ---------- small converters ----------

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
