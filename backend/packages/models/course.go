package models

import (
	"encoding/json"
	"time"
)

type Viewer struct {
	EnterpriseID string
	IsPlatform   bool
}

type Course struct {
	// Display names, filled by list searches only.
	UniversityName string
	CountryISO     string
	CountryName    string
	PartnerName    string

	ID                    string
	UniversityID          string
	CreatedByEnterpriseID string
	UpdatedVersion        int64
	IsAsterconsult        bool
	Name                  string
	Code                  string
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

	// Tuition and scholarship (enterprise-specific, from Private map)
	TuitionFee  json.RawMessage `json:"tuition_fee,omitempty"`
	Scholarship json.RawMessage `json:"scholarship,omitempty"`

	Private map[string]json.RawMessage `json:"private,omitempty"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
