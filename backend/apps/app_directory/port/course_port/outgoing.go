package courseport

import (
	"context"
	"encoding/json"

	"models"
)

type CourseStore interface {
	Insert(ctx context.Context, c *models.Course, slug string, private map[string]json.RawMessage) error
	Get(ctx context.Context, v models.Viewer, id string) (*models.Course, error)
	Search(ctx context.Context, v models.Viewer, f models.CourseFilter) ([]models.Course, int64, error)
	FilterOptions(ctx context.Context, v models.Viewer, university string) ([]string, []string, error)
	Update(ctx context.Context, v models.Viewer, c *models.Course) error
	SetPrivate(ctx context.Context, v models.Viewer, id, field string, value json.RawMessage) error
	Publish(ctx context.Context, v models.Viewer, id string) error
	SoftDelete(ctx context.Context, v models.Viewer, id string) error
}
