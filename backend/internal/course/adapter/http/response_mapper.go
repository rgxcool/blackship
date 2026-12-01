package http

import (
	"encoding/json"
	"time"

	"centralize-directory/internal/course/domain"
	"centralize-directory/internal/course/port"
)

// ---------- responses ----------

// CourseResponse is the full entity representation of a course (detail view).
type CourseResponse struct {
	ID                 string     `json:"id"`
	UniversityID       string     `json:"university_id"`
	UniversityName     string     `json:"university_name,omitempty"`
	UniversityLocation string     `json:"university_location,omitempty"`
	CountryISO         string     `json:"country_iso,omitempty"`
	Name               string     `json:"title"`
	Code               string     `json:"code,omitempty"`
	Status             string     `json:"status"`
	IsOnline           bool       `json:"is_online"`
	IsVerified         bool       `json:"verified"`
	Level              string     `json:"level,omitempty"`
	LevelCode          string     `json:"level_code,omitempty"`
	Degree             string     `json:"degree,omitempty"`
	Stream             string     `json:"stream,omitempty"`
	Faculty            string     `json:"faculty,omitempty"`
	FacultyCode        string     `json:"faculty_code,omitempty"`
	Language           string     `json:"language,omitempty"`
	Duration           *int       `json:"duration,omitempty"`
	DurationUnit       string     `json:"duration_unit,omitempty"`
	DurationMonths     *int16     `json:"duration_months,omitempty"`
	CoursePeriod       string     `json:"course_period,omitempty"`
	Interview          bool       `json:"interview_required"`
	IntakeMonths       []string   `json:"intakes"`
	FeeCurrency        string     `json:"fee_currency,omitempty"`
	StartDate          *time.Time `json:"start_date,omitempty"`
	NextStartDate      *time.Time `json:"next_start_date,omitempty"`
	Deadline           *time.Time `json:"deadline,omitempty"`

	BasicCourseDetails json.RawMessage `json:"basic_course_details,omitempty"`
	Info               json.RawMessage `json:"info,omitempty"`
	Specialization     json.RawMessage `json:"specialization,omitempty"`
	CampusLocation     json.RawMessage `json:"campus_location,omitempty"`
	Tags               json.RawMessage `json:"tags,omitempty"`
	Pathway            json.RawMessage `json:"pathway,omitempty"`
	CourseMetadata     json.RawMessage `json:"course_metadata,omitempty"`

	Private map[string]json.RawMessage `json:"private,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r *CourseResponse) FromModel(c *domain.Course) *CourseResponse {
	r.ID = c.ID
	r.UniversityID = c.UniversityID
	r.UniversityName = c.UniversityName
	r.UniversityLocation = c.UniversityLocation
	r.CountryISO = c.CountryISO
	r.Name = c.Name
	r.Code = c.Code
	r.Status = string(c.Status)
	r.IsOnline = c.IsOnline
	r.IsVerified = c.IsVerified
	r.Level = c.Level
	r.LevelCode = c.LevelCode
	r.Degree = c.Degree
	r.Stream = c.Stream
	r.Faculty = c.Faculty
	r.FacultyCode = c.FacultyCode
	r.Language = c.Language
	r.Duration = c.Duration
	r.DurationUnit = c.DurationUnit
	r.DurationMonths = c.DurationMonths
	r.CoursePeriod = c.CoursePeriod
	r.Interview = c.InterviewRequired
	r.IntakeMonths = nonNilStrings(c.IntakeMonths)
	r.FeeCurrency = c.FeeCurrency
	r.StartDate = c.StartDate
	r.NextStartDate = c.NextStartDate
	r.Deadline = c.Deadline
	r.BasicCourseDetails = c.BasicCourseDetails
	r.Info = c.Info
	r.Specialization = c.Specialization
	r.CampusLocation = c.CampusLocation
	r.Tags = c.Tags
	r.Pathway = c.Pathway
	r.CourseMetadata = c.CourseMetadata
	r.Private = c.Private
	r.CreatedAt = c.CreatedAt
	r.UpdatedAt = c.UpdatedAt
	return r
}

// CourseSummaryResponse is the list row rendered as a course card.
type CourseSummaryResponse struct {
	ID         string         `json:"id"`
	Level      string         `json:"level"`
	Partner    string         `json:"partner"`
	Title      string         `json:"title"`
	University string         `json:"university"`
	Location   string         `json:"location"`
	Tuition    TuitionSummary `json:"tuition"`
	Intakes    []string       `json:"intakes"`
}

func (r *CourseSummaryResponse) FromModel(c domain.Course) *CourseSummaryResponse {
	r.ID = c.ID
	r.Level = c.Level
	r.Partner = partnerFrom(c)
	r.Title = c.Name
	r.University = c.UniversityName
	r.Location = c.UniversityLocation
	r.Tuition = tuitionFrom(c)
	r.Intakes = nonNilStrings(c.IntakeMonths)
	return r
}

// partnerFrom returns the first partner name, falling back to Asterconsult.
func partnerFrom(c domain.Course) string {
	if len(c.CourseMetadata) > 0 {
		var meta struct {
			Partners []string `json:"partners"`
		}
		if json.Unmarshal(c.CourseMetadata, &meta) == nil && len(meta.Partners) > 0 && meta.Partners[0] != "" {
			return meta.Partners[0]
		}
	}
	if c.IsAsterconsult {
		return "Asterconsult"
	}
	return ""
}

// tuitionFrom reads the caller's tuition_fee, falling back to the shared columns.
func tuitionFrom(c domain.Course) TuitionSummary {
	t := TuitionSummary{Currency: c.FeeCurrency, Period: c.CoursePeriod}
	if raw, ok := c.Private["tuition_fee"]; ok && len(raw) > 0 {
		var v struct {
			Amount   float64 `json:"amount"`
			Currency string  `json:"currency"`
			Period   string  `json:"period"`
		}
		if json.Unmarshal(raw, &v) == nil {
			t.Amount = v.Amount
			if v.Currency != "" {
				t.Currency = v.Currency
			}
			if v.Period != "" {
				t.Period = v.Period
			}
		}
	}
	return t
}

// CoursePageResponse is one page of course summaries.
type CoursePageResponse struct {
	Items []CourseSummaryResponse `json:"items"`
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	Limit int                     `json:"limit"`
}

func (r *CoursePageResponse) FromModel(items []domain.Course, total int64, page, limit int) *CoursePageResponse {
	r.Items = make([]CourseSummaryResponse, 0, len(items))
	for _, c := range items {
		var row CourseSummaryResponse
		r.Items = append(r.Items, *row.FromModel(c))
	}
	r.Total = total
	r.Page = page
	r.Limit = limit
	return r
}

type GetCourseFilterOptionsResponse struct {
	Universities    []string `json:"universities"`
	Levels          []string `json:"levels"`
	Streams         []string `json:"streams"`
	Faculties       []string `json:"faculties"`
	Specializations []string `json:"specializations"`
	Languages       []string `json:"languages"`
	Partners        []string `json:"partners"`
	Intakes         []string `json:"intakes"`
}

func (r *GetCourseFilterOptionsResponse) FromModel(o *port.FilterOptions) *GetCourseFilterOptionsResponse {
	r.Universities = nonNilStrings(o.Universities)
	r.Levels = nonNilStrings(o.Levels)
	r.Streams = nonNilStrings(o.Streams)
	r.Faculties = nonNilStrings(o.Faculties)
	r.Specializations = nonNilStrings(o.Specializations)
	r.Languages = nonNilStrings(o.Languages)
	r.Partners = nonNilStrings(o.Partners)
	r.Intakes = nonNilStrings(o.Intakes)
	return r
}

// ---------- huma operation outputs ----------

type CourseOutput struct {
	Body CourseResponse
}

type PublishCourseOutput struct {
	Body CourseResponse
}

type CoursePageOutput struct {
	Body CoursePageResponse
}

type GetCourseFilterOptionsOutput struct {
	Body GetCourseFilterOptionsResponse
}

type DeleteCourseOutput struct{}

type SetCoursePrivateOutput struct{}

// ---------- helpers ----------

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
