package activityloginteractor

import (
	"context"
	"testing"

	"models"
)

type activityLogStoreStub struct {
	filter models.ActivityLogFilter
}

func (s *activityLogStoreStub) List(_ context.Context, filter models.ActivityLogFilter) ([]models.ActivityLog, int64, error) {
	s.filter = filter
	return []models.ActivityLog{}, 0, nil
}

func TestListAppliesPagingDefaultsAndMaximum(t *testing.T) {
	store := &activityLogStoreStub{}
	interactor := NewInteractor(store)

	result, err := interactor.List(context.Background(), models.ActivityLogFilter{EntityType: "course", Page: 0, Limit: 500})
	if err != nil {
		t.Fatalf("list activity logs: %v", err)
	}
	if result.Page != 1 || result.Limit != 100 {
		t.Fatalf("paging = page %d, limit %d; want page 1, limit 100", result.Page, result.Limit)
	}
	if store.filter.EntityType != "course" || store.filter.Page != 1 || store.filter.Limit != 100 {
		t.Fatalf("store filter = %#v; want normalized paging and course type", store.filter)
	}
}

func TestListDefaultsLimit(t *testing.T) {
	store := &activityLogStoreStub{}
	result, err := NewInteractor(store).List(context.Background(), models.ActivityLogFilter{})
	if err != nil {
		t.Fatalf("list activity logs: %v", err)
	}
	if result.Page != 1 || result.Limit != 20 {
		t.Fatalf("paging = page %d, limit %d; want page 1, limit 20", result.Page, result.Limit)
	}
}
