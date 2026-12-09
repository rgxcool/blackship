package courseinteractor

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"common/domainerror"
	port "directory/port/course_port"
	"models"
	applogger "pkg/infrastructure/logger"
)

type insertedCourse struct {
	enterpriseID string
	universityID string
	slug         string
}

type createCourseRepositoryStub struct {
	courses []insertedCourse
}

func (r *createCourseRepositoryStub) Insert(_ context.Context, course *models.Course, slug string, _ map[string]json.RawMessage) error {
	for _, existing := range r.courses {
		if existing.enterpriseID == course.CreatedByEnterpriseID && existing.universityID == course.UniversityID && existing.slug == slug {
			return domainerror.ErrCourseSlugTaken
		}
	}
	r.courses = append(r.courses, insertedCourse{
		enterpriseID: course.CreatedByEnterpriseID,
		universityID: course.UniversityID,
		slug:         slug,
	})
	return nil
}

func (r *createCourseRepositoryStub) Get(context.Context, models.Viewer, string) (*models.Course, error) {
	return nil, nil
}

func (r *createCourseRepositoryStub) Search(context.Context, models.Viewer, models.CourseFilter) ([]models.Course, int64, error) {
	return nil, 0, nil
}

func (r *createCourseRepositoryStub) FilterOptions(context.Context, models.Viewer, string) ([]string, []string, error) {
	return nil, nil, nil
}

func (r *createCourseRepositoryStub) Update(context.Context, models.Viewer, *models.Course) error {
	return nil
}

func (r *createCourseRepositoryStub) SetPrivate(context.Context, models.Viewer, string, string, json.RawMessage) error {
	return nil
}

func (r *createCourseRepositoryStub) Publish(context.Context, models.Viewer, string) error {
	return nil
}
func (r *createCourseRepositoryStub) SoftDelete(context.Context, models.Viewer, string) error {
	return nil
}

var _ port.CourseStore = (*createCourseRepositoryStub)(nil)

func TestCreateSameCourseSlugForDifferentEnterprises(t *testing.T) {
	repo := &createCourseRepositoryStub{}
	service := NewInteractor(repo, applogger.NewNop())

	for _, enterpriseID := range []string{"enterprise-a", "enterprise-b"} {
		if _, err := service.Create(context.Background(), port.CreateInput{
			Viewer:       models.Viewer{EnterpriseID: enterpriseID},
			UniversityID: "shared-university",
			Name:         "Master of Data Science",
		}); err != nil {
			t.Fatalf("create course for %s: %v", enterpriseID, err)
		}
	}

	if len(repo.courses) != 2 {
		t.Fatalf("created courses = %d, want 2", len(repo.courses))
	}
	if repo.courses[0].slug != repo.courses[1].slug {
		t.Fatalf("slugs = %q and %q, want the same slug across enterprises", repo.courses[0].slug, repo.courses[1].slug)
	}
	if repo.courses[0].enterpriseID == repo.courses[1].enterpriseID {
		t.Fatalf("both courses have enterprise ID %q", repo.courses[0].enterpriseID)
	}

	_, err := service.Create(context.Background(), port.CreateInput{
		Viewer:       models.Viewer{EnterpriseID: "enterprise-a"},
		UniversityID: "shared-university",
		Name:         "Master of Data Science",
	})
	if !errors.Is(err, domainerror.ErrCourseSlugTaken) {
		t.Fatalf("duplicate course for same enterprise error = %v, want %v", err, domainerror.ErrCourseSlugTaken)
	}
}
