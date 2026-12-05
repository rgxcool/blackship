package courseport

import (
	"context"
	"encoding/json"

	domain "centralize-directory/apps/app_directory/domain/course"
)

type CourseStore interface {
	Insert(ctx context.Context, c *domain.Course, slug string, private map[string]json.RawMessage) error
	Get(ctx context.Context, v domain.Viewer, id string) (*domain.Course, error)
	Search(ctx context.Context, v domain.Viewer, f domain.Filter) ([]domain.Course, int64, error)
	FilterOptions(ctx context.Context, v domain.Viewer, university string) ([]string, []string, error)
	Update(ctx context.Context, v domain.Viewer, c *domain.Course) error
	SetPrivate(ctx context.Context, v domain.Viewer, id, field string, value json.RawMessage) error
	Publish(ctx context.Context, v domain.Viewer, id string) error
	SoftDelete(ctx context.Context, v domain.Viewer, id string) error
}
