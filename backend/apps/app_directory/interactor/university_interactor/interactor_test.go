package universityinteractor

import (
	"context"
	"testing"

	port "directory/port/university_port"
	"models"
	applogger "pkg/infrastructure/logger"
)

type readRepositoryStub struct {
	listEnterpriseID string
	getEnterpriseID  string
	listFilter       port.ListFilter
}

func (r *readRepositoryStub) Create(context.Context, *models.University) error { return nil }

func (r *readRepositoryStub) GetByID(_ context.Context, enterpriseID, _ string) (*models.University, error) {
	r.getEnterpriseID = enterpriseID
	return &models.University{ID: "university-id"}, nil
}

func (r *readRepositoryStub) GetBySlug(context.Context, string, string) (*models.University, error) {
	return &models.University{ID: "university-id"}, nil
}

func (r *readRepositoryStub) List(_ context.Context, enterpriseID string, filter port.ListFilter) ([]models.University, int, error) {
	r.listEnterpriseID = enterpriseID
	r.listFilter = filter
	return []models.University{}, 0, nil
}

func (r *readRepositoryStub) Partners(context.Context) ([]string, error) { return nil, nil }

func (r *readRepositoryStub) Update(context.Context, string, *models.University) error { return nil }
func (r *readRepositoryStub) Delete(context.Context, string, string) error             { return nil }
func (r *readRepositoryStub) SlugExists(context.Context, string, string) (bool, error) {
	return false, nil
}
func (r *readRepositoryStub) MatchKeyExists(context.Context, string, string) (bool, error) {
	return false, nil
}
func (r *readRepositoryStub) Compare(context.Context, string) (*models.UniversityComparison, error) {
	return &models.UniversityComparison{}, nil
}

func (r *readRepositoryStub) SaveMerged(context.Context, string, string, []string, []models.MergeChoice) (*models.UniversityCopyResult, error) {
	return &models.UniversityCopyResult{}, nil
}

func TestSaveMergedRequiresAdminAndVersion(t *testing.T) {
	svc := NewInteractor(&readRepositoryStub{}, applogger.NewNop())
	if _, err := svc.SaveMerged(context.Background(), "university-id", "v1", nil, nil); err == nil {
		t.Fatal("save without admin actor succeeded")
	}
	ctx := models.WithActor(context.Background(), models.Actor{IsAdmin: true})
	if _, err := svc.SaveMerged(ctx, "university-id", "", nil, nil); err == nil {
		t.Fatal("save without a version succeeded")
	}
	if _, err := svc.SaveMerged(ctx, "university-id", "v1", nil, nil); err != nil {
		t.Fatalf("admin save: %v", err)
	}
}

func TestCompareRequiresAdmin(t *testing.T) {
	svc := NewInteractor(&readRepositoryStub{}, applogger.NewNop())
	if _, err := svc.Compare(context.Background(), "university-id"); err == nil {
		t.Fatal("compare without admin actor succeeded")
	}
	ctx := models.WithActor(context.Background(), models.Actor{IsAdmin: true})
	if _, err := svc.Compare(ctx, "university-id"); err != nil {
		t.Fatalf("admin compare: %v", err)
	}
}

func TestPublicUniversityReadsAllowMissingEnterpriseID(t *testing.T) {
	repo := &readRepositoryStub{}
	svc := NewInteractor(repo, applogger.NewNop())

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
	svc := NewInteractor(&readRepositoryStub{}, applogger.NewNop())
	if _, err := svc.List(context.Background(), "enterprise-id-too-long", port.ListFilter{}); err == nil {
		t.Fatal("List with an oversized enterprise ID succeeded")
	}
}

func TestListTrimsSearchFilters(t *testing.T) {
	repo := &readRepositoryStub{}
	svc := NewInteractor(repo, applogger.NewNop())
	if _, err := svc.List(context.Background(), "", port.ListFilter{
		Search:  " Name ",
		Query:   " Canada ",
		Partner: " Partner ",
	}); err != nil {
		t.Fatalf("List: %v", err)
	}
	if repo.listFilter.Search != "Name" || repo.listFilter.Query != "Canada" || repo.listFilter.Partner != "Partner" {
		t.Fatalf("list filters = (%q, %q, %q), want trimmed values", repo.listFilter.Search, repo.listFilter.Query, repo.listFilter.Partner)
	}
}
