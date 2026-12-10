package activitylogport

import (
	"context"

	"models"
)

type ActivityLogStore interface {
	List(ctx context.Context, filter models.ActivityLogFilter) ([]models.ActivityLog, int64, error)
}
