package courseinteractor

import (
	"context"
	"encoding/json"
	"testing"

	"common/domainerror"
	port "directory/port/course_port"
	"models"
)

type courseStoreStub struct {
	course        *models.Course
	updated       bool
	deleted       bool
	privateEdited bool
	updatedFields map[string]json.RawMessage
}

func (s *courseStoreStub) Insert(context.Context, *models.Course, string, map[string]json.RawMessage) error {
	return nil
}

func (s *courseStoreStub) Get(context.Context, models.Viewer, string) (*models.Course, error) {
	return s.course, nil
}

func (s *courseStoreStub) Search(context.Context, models.Viewer, models.CourseFilter) ([]models.Course, int64, error) {
	return nil, 0, nil
}

func (s *courseStoreStub) FilterOptions(context.Context, models.Viewer, string) ([]string, []string, error) {
	return nil, nil, nil
}

func (s *courseStoreStub) Update(_ context.Context, _ models.Viewer, _ *models.Course, private map[string]json.RawMessage) error {
	s.updated = true
	s.updatedFields = private
	return nil
}

func (s *courseStoreStub) SetPrivate(context.Context, models.Viewer, string, string, json.RawMessage) error {
	s.privateEdited = true
	return nil
}

func (s *courseStoreStub) Publish(context.Context, models.Viewer, string) error { return nil }

func (s *courseStoreStub) SoftDelete(context.Context, models.Viewer, string) error {
	s.deleted = true
	return nil
}

func TestPlatformAdminCanMutateCourseWithoutEnterpriseID(t *testing.T) {
	repo := &courseStoreStub{course: &models.Course{
		ID: "course-id", CreatedByEnterpriseID: "ENT1", Name: "Original Course",
	}}
	svc := NewInteractor(repo, nil)

	_, err := svc.Update(context.Background(), port.UpdateInput{
		Viewer: models.Viewer{IsPlatform: true},
		ID:     "course-id",
	})
	if err != nil {
		t.Fatalf("platform update without enterprise ID: %v", err)
	}
	if !repo.updated {
		t.Fatal("platform update did not reach persistence")
	}

	if err := svc.SetPrivate(context.Background(), models.Viewer{IsPlatform: true}, "course-id", "tuition_fee", json.RawMessage(`{"amount":100}`)); err != nil {
		t.Fatalf("platform private-field update without enterprise ID: %v", err)
	}
	if !repo.privateEdited {
		t.Fatal("platform private-field update did not reach persistence")
	}

	if err := svc.Delete(context.Background(), models.Viewer{IsPlatform: true}, "course-id"); err != nil {
		t.Fatalf("platform delete without enterprise ID: %v", err)
	}
	if !repo.deleted {
		t.Fatal("platform delete did not reach persistence")
	}
}

func TestUpdateSavesOnlyTheFeesThatWereSent(t *testing.T) {
	repo := &courseStoreStub{course: &models.Course{ID: "course-id", CreatedByEnterpriseID: "ENT1", TuitionFee: json.RawMessage(`{"amount":1}`)}}
	svc := NewInteractor(repo, nil)
	in := port.UpdateInput{Viewer: models.Viewer{EnterpriseID: "ENT1"}, ID: "course-id"}

	if _, err := svc.Update(context.Background(), in); err != nil || len(repo.updatedFields) != 0 {
		t.Fatalf("update without fees saved %v, err %v", repo.updatedFields, err)
	}
	fee := json.RawMessage(`{"amount":2}`)
	in.TuitionFee = &fee
	if _, err := svc.Update(context.Background(), in); err != nil || len(repo.updatedFields) != 1 || string(repo.updatedFields["tuition_fee"]) != string(fee) {
		t.Fatalf("update with a fee saved %s, err %v", repo.updatedFields, err)
	}
}

func TestCourseMutationsRequireEnterpriseIDForNonAdmin(t *testing.T) {
	repo := &courseStoreStub{course: &models.Course{ID: "course-id", CreatedByEnterpriseID: "ENT1"}}
	svc := NewInteractor(repo, nil)

	if _, err := svc.Update(context.Background(), port.UpdateInput{
		Viewer: models.Viewer{},
		ID:     "course-id",
	}); err != domainerror.ErrCourseForbidden {
		t.Fatalf("headerless non-admin update error = %v, want forbidden", err)
	}
	if repo.updated {
		t.Fatal("headerless non-admin update reached persistence")
	}

	if err := svc.SetPrivate(context.Background(), models.Viewer{}, "course-id", "tuition_fee", json.RawMessage(`{"amount":100}`)); err != domainerror.ErrCourseForbidden {
		t.Fatalf("headerless non-admin private-field update error = %v, want forbidden", err)
	}
	if err := svc.Delete(context.Background(), models.Viewer{}, "course-id"); err != domainerror.ErrCourseForbidden {
		t.Fatalf("headerless non-admin delete error = %v, want forbidden", err)
	}
}
