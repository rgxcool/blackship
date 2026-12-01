package domain

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusPublished Status = "PUBLISHED"
)

type Viewer struct {
	EnterpriseID string
	IsPlatform   bool
}

type Course struct {
	ID                    string
	UniversityID          string
	UniversityName        string
	UniversityLocation    string
	CountryISO            string
	CreatedByEnterpriseID string
	IsAsterconsult        bool
	Name                  string
	Code                  string
	Slug                  string
	Status                Status
	IsOnline              bool
	IsVerified            bool
	Level                 string
	LevelCode             string
	Degree                string
	Stream                string
	Faculty               string
	FacultyCode           string
	Language              string
	Duration              *int
	DurationUnit          string
	DurationMonths        *int16
	CoursePeriod          string
	InterviewRequired     bool
	IntakeMonths          []string
	FeeCurrency           string
	StartDate             *time.Time
	NextStartDate         *time.Time
	Deadline              *time.Time
	WaiverValidUntil      *time.Time
	CountryServiceID      string

	BasicCourseDetails json.RawMessage
	Info               json.RawMessage
	Specialization     json.RawMessage
	CampusLocation     json.RawMessage
	Tags               json.RawMessage
	Pathway            json.RawMessage
	CourseMetadata     json.RawMessage

	Private map[string]json.RawMessage

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
