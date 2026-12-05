package privateuniversity

import (
	"context"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	domain "centralize-directory/apps/app_directory/domain/university"
	port "centralize-directory/apps/app_directory/port/university_port"
)

type universityServiceStub struct {
	listEnterpriseID string
	getEnterpriseID  string
	listFilter       port.ListFilter
}

func (s *universityServiceStub) Create(context.Context, port.CreateInput) (*domain.University, error) {
	return nil, nil
}

func (s *universityServiceStub) Get(_ context.Context, enterpriseID, id string) (*domain.University, error) {
	s.getEnterpriseID = enterpriseID
	return &domain.University{ID: id, Name: "Example University", Status: domain.StatusPublished}, nil
}

func (s *universityServiceStub) GetBySlug(context.Context, string, string) (*domain.University, error) {
	return nil, nil
}

func (s *universityServiceStub) List(_ context.Context, enterpriseID string, filter port.ListFilter) (*port.ListResult, error) {
	s.listEnterpriseID = enterpriseID
	s.listFilter = filter
	return &port.ListResult{
		Items: []domain.University{{
			ID: "university-id", CreatedByEnterpriseID: "enterprise-id", Name: "Example University",
			CreatedByEnterpriseName: "Example Partner", Status: domain.StatusPublished, UpdatedVersion: 3,
		}},
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *universityServiceStub) Update(context.Context, port.UpdateInput) (*domain.University, error) {
	return nil, nil
}

func (s *universityServiceStub) Delete(context.Context, string, string) error { return nil }

func TestPublicUniversityReadRoutesDoNotRequireEnterpriseHeader(t *testing.T) {
	service := &universityServiceStub{}
	_, api := humatest.New(t)
	RegisterRoutes(api, service)

	listResponse := api.Get("/filter-universities?search=Example&page=1&page_size=20")
	if listResponse.Code != 200 {
		t.Fatalf("list without enterprise header: want 200, got %d: %s", listResponse.Code, listResponse.Body.String())
	}
	if service.listEnterpriseID != "" || service.listFilter.Search != "Example" {
		t.Fatalf("list request scope/filter = (%q, %q), want (empty, Example)", service.listEnterpriseID, service.listFilter.Search)
	}
	if !strings.Contains(listResponse.Body.String(), `"created_by_enterprise_id":"enterprise-id"`) {
		t.Fatalf("university list response omitted creator enterprise ID: %s", listResponse.Body.String())
	}
	if !strings.Contains(listResponse.Body.String(), `"created_by_enterprise_name":"Example Partner"`) {
		t.Fatalf("university list response omitted creator enterprise name: %s", listResponse.Body.String())
	}
	if !strings.Contains(listResponse.Body.String(), `"updated_version":3`) {
		t.Fatalf("university list response omitted updated version: %s", listResponse.Body.String())
	}

	detailResponse := api.Get("/get-university-by-id?id=university-id")
	if detailResponse.Code != 200 {
		t.Fatalf("detail without enterprise header: want 200, got %d: %s", detailResponse.Code, detailResponse.Body.String())
	}
	if service.getEnterpriseID != "" {
		t.Fatalf("detail enterprise ID = %q, want empty public scope", service.getEnterpriseID)
	}
}
