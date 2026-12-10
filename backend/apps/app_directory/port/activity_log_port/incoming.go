package activitylogport

import (
	"context"

	"models"
)

type ListResult struct {
	Items []models.ActivityLog
	Total int64
	Page  int
	Limit int
}

type ActivityLogUsecase interface {
	List(ctx context.Context, filter models.ActivityLogFilter) (*ListResult, error)
}
