package universityinteractor

import (
	"context"
	"errors"
	"testing"

	"common/domainerror"
	port "directory/port/university_port"
	"models"
	applogger "pkg/infrastructure/logger"
)

type createRepositoryStub struct {
	universities []models.University
}

func (r *createRepositoryStub) Create(_ context.Context, university *models.University) error {
	r.universities = append(r.universities, *university)
	return nil
}

func (r *createRepositoryStub) GetByID(context.Context, string, string) (*models.University, error) {
	return nil, nil
}

func (r *createRepositoryStub) GetBySlug(context.Context, string, string) (*models.University, error) {
	return nil, nil
}

func (r *createRepositoryStub) List(context.Context, string, port.ListFilter) ([]models.University, int, error) {
	return nil, 0, nil
}

func (r *createRepositoryStub) Update(context.Context, string, *models.University) error { return nil }
func (r *createRepositoryStub) Delete(context.Context, string, string) error             { return nil }

func (r *createRepositoryStub) SlugExists(_ context.Context, enterpriseID, slug string) (bool, error) {
	for _, university := range r.universities {
		if university.CreatedByEnterpriseID == enterpriseID && university.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func (r *createRepositoryStub) MatchKeyExists(_ context.Context, enterpriseID, matchKey string) (bool, error) {
	for _, university := range r.universities {
		if university.CreatedByEnterpriseID == enterpriseID && university.MatchKey == matchKey {
			return true, nil
		}
	}
	return false, nil
}

func TestCreateSameUniversitySlugForDifferentEnterprises(t *testing.T) {
	repo := &createRepositoryStub{}
	service := NewInteractor(repo, applogger.NewNop())

	for _, enterpriseID := range []string{"enterprise-a", "enterprise-b"} {
		if _, err := service.Create(context.Background(), port.CreateInput{
			EnterpriseID: enterpriseID,
			Name:         "North Coast University",
			CountryISO:   "AUS",
		}); err != nil {
			t.Fatalf("create university for %s: %v", enterpriseID, err)
		}
	}

	if len(repo.universities) != 2 {
		t.Fatalf("created universities = %d, want 2", len(repo.universities))
	}
	if repo.universities[0].Slug != repo.universities[1].Slug {
		t.Fatalf("slugs = %q and %q, want the same slug across enterprises", repo.universities[0].Slug, repo.universities[1].Slug)
	}
	if repo.universities[0].CreatedByEnterpriseID == repo.universities[1].CreatedByEnterpriseID {
		t.Fatalf("both universities have enterprise ID %q", repo.universities[0].CreatedByEnterpriseID)
	}

	if _, err := service.Create(context.Background(), port.CreateInput{
		EnterpriseID: "enterprise-a",
		Name:         "North Coast University",
		CountryISO:   "AUS",
	}); !errors.Is(err, domainerror.ErrUniversityDuplicate) {
		t.Fatalf("duplicate university for same enterprise error = %v, want %v", err, domainerror.ErrUniversityDuplicate)
	}
}
