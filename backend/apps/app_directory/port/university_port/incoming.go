package universityport

import (
	"context"

	"models"
)

// CreateInput is everything needed to create a university.
type CreateInput struct {
	EnterpriseID            string
	IsPlatform              bool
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
	Campuses                []models.Campus
	Details                 models.EnterpriseDetails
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
	Campuses                *[]models.Campus
	Status                  *models.Status
	Details                 *models.EnterpriseDetails
}

type ListResult = models.UniversityListResult

// UniversityUsecase is what the HTTP layer can ask of the application.
type UniversityUsecase interface {
	Create(ctx context.Context, in CreateInput) (*models.University, error)
	Get(ctx context.Context, enterpriseID, id string) (*models.University, error)
	GetBySlug(ctx context.Context, enterpriseID, slug string) (*models.University, error)
	List(ctx context.Context, enterpriseID string, f ListFilter) (*ListResult, error)
	Partners(ctx context.Context) ([]string, error)
	Update(ctx context.Context, in UpdateInput) (*models.University, error)
	Delete(ctx context.Context, enterpriseID, id string) error
	CopyToAsterconsult(ctx context.Context, sourceID string, courseIDs, skipFields []string) (*models.UniversityCopyResult, error)
	Compare(ctx context.Context, id string) (*models.UniversityComparison, error)
	SaveMerged(ctx context.Context, id, version string, skipCourseIDs []string) (*models.UniversityCopyResult, error)
}
