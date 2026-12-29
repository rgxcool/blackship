package universityport

import (
	"context"

	"models"
)

type ListFilter = models.UniversityListFilter

// UniversityStore is what the service needs from storage.
type UniversityStore interface {
	// Create inserts the row and fills in ID and timestamps.
	Create(ctx context.Context, u *models.University) error

	// GetByID returns the university with the caller's private slice.
	// Drafts are only visible to their creator.
	GetByID(ctx context.Context, enterpriseID, id string) (*models.University, error)

	// GetBySlug also resolves old slugs through the alias table.
	GetBySlug(ctx context.Context, enterpriseID, slug string) (*models.University, error)

	// List returns one page of results and the total match count.
	List(ctx context.Context, enterpriseID string, f ListFilter) ([]models.University, int, error)

	// Partners returns the distinct partner names.
	Partners(ctx context.Context) ([]string, error)

	// Update saves shared fields and merges the caller's slice into the private maps.
	Update(ctx context.Context, enterpriseID string, u *models.University) error

	// Delete soft-deletes by setting deleted_at.
	Delete(ctx context.Context, enterpriseID, id string) error

	// SlugExists and MatchKeyExists only look at one owner's rows ("" = Asterconsult).
	SlugExists(ctx context.Context, ownerID, slug string) (bool, error)
	MatchKeyExists(ctx context.Context, ownerID, matchKey string) (bool, error)

	// CopyToAsterconsult copies a university and the chosen courses in one transaction.
	CopyToAsterconsult(ctx context.Context, sourceID string, courseIDs, skipFields []string) (*models.UniversityCopyResult, error)

	// Compare returns every owner's version of a university side by side.
	Compare(ctx context.Context, id string) (*models.UniversityComparison, error)

	// SaveMerged writes the best values from every owner to Asterconsult's record.
	SaveMerged(ctx context.Context, id, version string, skipCourseIDs []string) (*models.UniversityCopyResult, error)
}
