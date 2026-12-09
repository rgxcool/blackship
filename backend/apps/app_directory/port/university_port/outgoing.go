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

	// GetByID returns any university in the centralized directory with its detail slices.
	GetByID(ctx context.Context, enterpriseID, id string) (*models.University, error)

	// GetBySlug also resolves old slugs through the alias table.
	GetBySlug(ctx context.Context, enterpriseID, slug string) (*models.University, error)

	// List returns one page of results and the total match count.
	List(ctx context.Context, enterpriseID string, f ListFilter) ([]models.University, int, error)

	// Update saves shared fields and merges the caller's slice into the private maps.
	Update(ctx context.Context, enterpriseID string, u *models.University) error

	// Delete soft-deletes by setting deleted_at.
	Delete(ctx context.Context, enterpriseID, id string) error

	SlugExists(ctx context.Context, enterpriseID, slug string) (bool, error)
	MatchKeyExists(ctx context.Context, enterpriseID, matchKey string) (bool, error)
}
