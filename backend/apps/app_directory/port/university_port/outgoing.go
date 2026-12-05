package universityport

import (
	"context"

	domain "centralize-directory/apps/app_directory/domain/university"
)

// ListFilter holds the search and filter options for listing universities.
type ListFilter struct {
	Search         string // matched against name
	CountryISO     string
	EducationLevel string
	State          string // campus state
	City           string // campus city
	IsAsterconsult *bool  // nil = no filter
	OwnershipType  string // the caller's own ownership type
	Page           int    // 1-based
	PageSize       int
}

// UniversityStore is what the service needs from storage.
type UniversityStore interface {
	// Create inserts the row and fills in ID and timestamps.
	Create(ctx context.Context, u *domain.University) error

	// GetByID returns the university with the caller's private slice.
	// Drafts are only visible to their creator.
	GetByID(ctx context.Context, enterpriseID, id string) (*domain.University, error)

	// GetBySlug also resolves old slugs through the alias table.
	GetBySlug(ctx context.Context, enterpriseID, slug string) (*domain.University, error)

	// List returns one page of results and the total match count.
	List(ctx context.Context, enterpriseID string, f ListFilter) ([]domain.University, int, error)

	// Update saves shared fields and merges the caller's slice into the private maps.
	Update(ctx context.Context, enterpriseID string, u *domain.University) error

	// Delete soft-deletes by setting deleted_at.
	Delete(ctx context.Context, enterpriseID, id string) error

	SlugExists(ctx context.Context, slug string) (bool, error)
	MatchKeyExists(ctx context.Context, matchKey string) (bool, error)
}
