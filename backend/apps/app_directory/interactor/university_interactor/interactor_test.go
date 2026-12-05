package universityinteractor

import (
	"context"
	"testing"

	domain "centralize-directory/apps/app_directory/domain/university"
	port "centralize-directory/apps/app_directory/port/university_port"
)

type readRepositoryStub struct {
	listEnterpriseID string
	getEnterpriseID  string
}

func (r *readRepositoryStub) Create(context.Context, *domain.University) error { return nil }

func (r *readRepositoryStub) GetByID(_ context.Context, enterpriseID, _ string) (*domain.University, error) {
	r.getEnterpriseID = enterpriseID
	return &domain.University{ID: "university-id"}, nil
}

func (r *readRepositoryStub) GetBySlug(context.Context, string, string) (*domain.University, error) {
	return &domain.University{ID: "university-id"}, nil
}

func (r *readRepositoryStub) List(_ context.Context, enterpriseID string, _ port.ListFilter) ([]domain.University, int, error) {
	r.listEnterpriseID = enterpriseID
	return []domain.University{}, 0, nil
}

func (r *readRepositoryStub) Update(context.Context, string, *domain.University) error { return nil }
func (r *readRepositoryStub) Delete(context.Context, string, string) error             { return nil }
func (r *readRepositoryStub) SlugExists(context.Context, string) (bool, error)         { return false, nil }
func (r *readRepositoryStub) MatchKeyExists(context.Context, string) (bool, error)     { return false, nil }

func TestPublicUniversityReadsAllowMissingEnterpriseID(t *testing.T) {
	repo := &readRepositoryStub{}
	svc := NewInteractor(repo)

	if _, err := svc.List(context.Background(), "", port.ListFilter{Search: "Example"}); err != nil {
		t.Fatalf("List without enterprise ID: %v", err)
	}
	if repo.listEnterpriseID != "" {
		t.Fatalf("List enterprise ID = %q, want empty public scope", repo.listEnterpriseID)
	}

	if _, err := svc.Get(context.Background(), "", "university-id"); err != nil {
		t.Fatalf("Get without enterprise ID: %v", err)
	}
	if repo.getEnterpriseID != "" {
		t.Fatalf("Get enterprise ID = %q, want empty public scope", repo.getEnterpriseID)
	}
}

func TestPublicUniversityReadsRejectOversizedEnterpriseID(t *testing.T) {
	svc := NewInteractor(&readRepositoryStub{})
	if _, err := svc.List(context.Background(), "enterprise-id-too-long", port.ListFilter{}); err == nil {
		t.Fatal("List with an oversized enterprise ID succeeded")
	}
}
