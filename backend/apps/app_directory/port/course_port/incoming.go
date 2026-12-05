package courseport

import (
	"context"
	"encoding/json"

	"models"
)

// CreateInput is everything needed to create a course.
type CreateInput struct {
	Viewer             models.Viewer
	UniversityID       string
	Name               string
	Code               string
	IsOnline           bool
	Level              string
	LevelCode          string
	Degree             string
	Stream             string
	Faculty            string
	FacultyCode        string
	Language           string
	Duration           *int
	DurationUnit       string
	DurationMonths     *int16
	CoursePeriod       string
	Interview          bool
	IntakeMonths       []string
	FeeCurrency        string
	CountryServiceID   string
	BasicCourseDetails json.RawMessage
	Info               json.RawMessage
	Specialization     json.RawMessage
	CampusLocation     json.RawMessage
	Tags               json.RawMessage
	Pathway            json.RawMessage
	CourseMetadata     json.RawMessage
	TuitionFee         json.RawMessage
	Scholarship        json.RawMessage
	Private            map[string]json.RawMessage
}

// UpdateInput uses pointers: nil means "not sent, leave it alone".
type UpdateInput struct {
	Viewer             models.Viewer
	ID                 string
	Name               *string
	Code               *string
	IsOnline           *bool
	Level              *string
	LevelCode          *string
	Degree             *string
	Stream             *string
	Faculty            *string
	FacultyCode        *string
	Language           *string
	Duration           *int
	DurationUnit       *string
	DurationMonths     *int16
	CoursePeriod       *string
	Interview          *bool
	IntakeMonths       *[]string
	FeeCurrency        *string
	Status             *models.Status
	BasicCourseDetails json.RawMessage
	Info               json.RawMessage
	Specialization     json.RawMessage
	CampusLocation     json.RawMessage
	Tags               json.RawMessage
	Pathway            json.RawMessage
	CourseMetadata     json.RawMessage
	TuitionFee         *json.RawMessage
	Scholarship        *json.RawMessage
}

// ListResult is one page of courses plus paging info.
type ListResult struct {
	Items []models.Course
	Total int64
	Page  int
	Limit int
}

// CourseUsecase is what the HTTP layer can ask of the application.
type CourseUsecase interface {
	Create(ctx context.Context, in CreateInput) (*models.Course, error)
	Get(ctx context.Context, v models.Viewer, id string) (*models.Course, error)
	Search(ctx context.Context, v models.Viewer, f models.CourseFilter) (*ListResult, error)
	Update(ctx context.Context, in UpdateInput) (*models.Course, error)
	SetPrivate(ctx context.Context, v models.Viewer, id, field string, value json.RawMessage) error
	Publish(ctx context.Context, v models.Viewer, id string) error
	Delete(ctx context.Context, v models.Viewer, id string) error
	FilterOptions(ctx context.Context, v models.Viewer, university string) ([]string, []string, error)
}
