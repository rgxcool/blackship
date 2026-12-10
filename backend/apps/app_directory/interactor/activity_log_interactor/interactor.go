package activityloginteractor

import (
	"context"

	port "directory/port/activity_log_port"
	"models"
)

type Interactor struct {
	store port.ActivityLogStore
}

func NewInteractor(store port.ActivityLogStore) *Interactor {
	return &Interactor{store: store}
}

func (i *Interactor) List(ctx context.Context, filter models.ActivityLogFilter) (*port.ListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	} else if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, total, err := i.store.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &port.ListResult{Items: items, Total: total, Page: filter.Page, Limit: filter.Limit}, nil
}
