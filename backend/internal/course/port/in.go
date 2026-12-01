package port

import (
	"context"
	"encoding/json"

	"centralize-directory/internal/course/domain"
)

// CreateInput is everything needed to create a course.
type CreateInput struct {
	Viewer         domain.Viewer
	UniversityID   string
	Name           string
	Code           string
	Slug           string
	IsOnline       bool
	Level          string
	LevelCode      string
	Degree         string
	Stream         string
	Faculty        string
	FacultyCode    string
	Language       string
	Duration       *int
	DurationUnit   string
	DurationMonths *int16
	CoursePeriod   string
	Interview      bool
	IntakeMonths   []string
	FeeCurrency    string
	CountryServiceID string

	BasicCourseDetails json.RawMessage
	Info               json.RawMessage
	Specialization     json.RawMessage
	CampusLocation     json.RawMessage
	Tags               json.RawMessage
	Pathway            json.RawMessage
	CourseMetadata     json.RawMessage

	Private map[string]json.RawMessage
}

// UpdateInput uses pointers: nil means "not sent, leave it alone".
type UpdateInput struct {
	Viewer       domain.Viewer
	ID           string
	Name         *string
	Code         *string
	IsOnline     *bool
	Level        *string
	LevelCode    *string
	Degree       *string
	Stream       *string
	Faculty      *string
	FacultyCode  *string
	Language     *string
	Duration     *int
	DurationUnit *string
	DurationMonths *int16
	CoursePeriod *string
	Interview    *bool
	IntakeMonths *[]string
	FeeCurrency  *string
	Status       *domain.Status

	BasicCourseDetails json.RawMessage
	Info               json.RawMessage
	Specialization     json.RawMessage
	CampusLocation     json.RawMessage
	Tags               json.RawMessage
	Pathway            json.RawMessage
	CourseMetadata     json.RawMessage
}

// ListResult is one page of courses plus paging info.
type ListResult struct {
	Items []domain.Course
	Total int64
	Page  int
	Limit int
}

// FilterOptions holds every selectable option the course filters need.
type FilterOptions struct {
	Universities    []string
	Levels          []string
	Streams         []string
	Faculties       []string
	Specializations []string
	Languages       []string
	Partners        []string
	Intakes         []string
}

// FindCoursesInput lists courses with no criteria beyond viewer scope and paging.
type FindCoursesInput struct {
	Viewer domain.Viewer
	Page   int
	Limit  int
}

func (in FindCoursesInput) ToModel() domain.Filter {
	return domain.Filter{Page: in.Page, Limit: in.Limit}
}

// FilterCoursesInput narrows the course list by typed fields.
// filters at the same time (e.g. country AND level AND stream AND intake ...).
type FilterCoursesInput struct {
	Viewer domain.Viewer
	Filter domain.Filter
}

func (in FilterCoursesInput) ToModel() domain.Filter { return in.Filter }

// CourseService is what the HTTP layer can ask of the application.
type CourseService interface {
	Create(ctx context.Context, in CreateInput) (*domain.Course, error)
	Get(ctx context.Context, v domain.Viewer, id string) (*domain.Course, error)
	GetBySlug(ctx context.Context, v domain.Viewer, slug string) (*domain.Course, error)
	Search(ctx context.Context, v domain.Viewer, f domain.Filter) (*ListResult, error)
	FindCourses(ctx context.Context, in FindCoursesInput) (*ListResult, error)
	FilterCourses(ctx context.Context, in FilterCoursesInput) (*ListResult, error)
	Update(ctx context.Context, in UpdateInput) (*domain.Course, error)
	SetPrivate(ctx context.Context, v domain.Viewer, id, field string, value json.RawMessage) error
	Publish(ctx context.Context, v domain.Viewer, id string) error
	Delete(ctx context.Context, v domain.Viewer, id string) error
	FilterOptions(ctx context.Context, v domain.Viewer, university string) (*FilterOptions, error)
}