package universityport

import (
	"context"

	domain "centralize-directory/apps/app_directory/domain/university"
)

// CreateInput is everything needed to create a university.
type CreateInput struct {
	EnterpriseID            string
	CreatedByEnterpriseName string
	Name                    string
	CountryISO              string
	LogoURL                 string
	Website                 string
	BasicDescription        string
	Email                   string
	Location                string
	State                   string
	EducationLevels         []string
	Campuses                []domain.Campus
	Details                 domain.EnterpriseDetails
}

// UpdateInput uses pointers: nil means "not sent, leave it alone".
type UpdateInput struct {
	EnterpriseID            string
	ID                      string
	CreatedByEnterpriseName *string
	Name                    *string
	LogoURL                 *string
	Website                 *string
	BasicDescription        *string
	Email                   *string
	Location                *string
	State                   *string
	EducationLevels         *[]string
	Campuses                *[]domain.Campus
	Status                  *domain.Status
	Details                 *domain.EnterpriseDetails
}

// ListResult is one page of universities plus paging info.
type ListResult struct {
	Items    []domain.University
	Total    int
	Page     int
	PageSize int
}

// UniversityUsecase is what the HTTP layer can ask of the application.
type UniversityUsecase interface {
	Create(ctx context.Context, in CreateInput) (*domain.University, error)
	Get(ctx context.Context, enterpriseID, id string) (*domain.University, error)
	GetBySlug(ctx context.Context, enterpriseID, slug string) (*domain.University, error)
	List(ctx context.Context, enterpriseID string, f ListFilter) (*ListResult, error)
	Update(ctx context.Context, in UpdateInput) (*domain.University, error)
	Delete(ctx context.Context, enterpriseID, id string) error
}
