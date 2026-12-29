package privateuniversity

import (
	"context"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	port "directory/port/university_port"
	"models"
)

type universityServiceStub struct {
	listEnterpriseID string
	getEnterpriseID  string
	listFilter       port.ListFilter
	partnerNames     []string
	copySourceID     string
	copyCourseIDs    []string
	copySkipFields   []string
	mergeInput       []string
}

func (s *universityServiceStub) Create(context.Context, port.CreateInput) (*models.University, error) {
	return nil, nil
}

func (s *universityServiceStub) Get(_ context.Context, enterpriseID, id string) (*models.University, error) {
	s.getEnterpriseID = enterpriseID
	return &models.University{ID: id, Name: "Example University", Status: models.StatusPublished}, nil
}

func (s *universityServiceStub) GetBySlug(context.Context, string, string) (*models.University, error) {
	return nil, nil
}

func (s *universityServiceStub) Partners(context.Context) ([]string, error) {
	return s.partnerNames, nil
}

func (s *universityServiceStub) List(_ context.Context, enterpriseID string, filter port.ListFilter) (*port.ListResult, error) {
	s.listEnterpriseID = enterpriseID
	s.listFilter = filter
	return &port.ListResult{
		Items: []models.University{{
			ID: "university-id", CreatedByEnterpriseID: "enterprise-id", Name: "Example University",
			CreatedByEnterpriseName: "Example Partner", Status: models.StatusPublished, UpdatedVersion: 3,
		}},
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *universityServiceStub) Update(context.Context, port.UpdateInput) (*models.University, error) {
	return nil, nil
}

func (s *universityServiceStub) Delete(context.Context, string, string) error { return nil }

func (s *universityServiceStub) CopyToAsterconsult(_ context.Context, sourceID string, courseIDs, skipFields []string) (*models.UniversityCopyResult, error) {
	s.copySourceID = sourceID
	s.copyCourseIDs = courseIDs
	s.copySkipFields = skipFields
	return &models.UniversityCopyResult{UniversityID: "aster-id"}, nil
}

func (s *universityServiceStub) Compare(_ context.Context, id string) (*models.UniversityComparison, error) {
	return &models.UniversityComparison{Sources: []models.ComparisonSource{{UniversityID: id}}}, nil
}

func (s *universityServiceStub) SaveMerged(_ context.Context, id, version string, skipCourseIDs []string) (*models.UniversityCopyResult, error) {
	s.mergeInput = append([]string{id, version}, skipCourseIDs...)
	return &models.UniversityCopyResult{UniversityID: "aster-id"}, nil
}

func TestSaveUniversitySummaryRoute(t *testing.T) {
	service := &universityServiceStub{}
	_, api := humatest.New(t)
	RegisterRoute(api, NewController(service))

	response := api.Post("/save-university-summary", map[string]any{"id": "source-id", "version": "v1", "skip_course_ids": []string{"c1"}})
	if response.Code != 200 || strings.Join(service.mergeInput, ",") != "source-id,v1,c1" {
		t.Fatalf("save = %d %v: %s", response.Code, service.mergeInput, response.Body.String())
	}
}

func TestCompareUniversityRoute(t *testing.T) {
	_, api := humatest.New(t)
	RegisterRoute(api, NewController(&universityServiceStub{}))

	response := api.Get("/compare-university?id=university-id")
	if response.Code != 200 || !strings.Contains(response.Body.String(), `"university_id":"university-id"`) {
		t.Fatalf("compare response = %d: %s", response.Code, response.Body.String())
	}
}

func TestPublicUniversityReadRoutesDoNotRequireEnterpriseHeader(t *testing.T) {
	service := &universityServiceStub{partnerNames: []string{"Example Partner"}}
	_, api := humatest.New(t)
	RegisterRoute(api, NewController(service))

	listResponse := api.Get("/filter-universities?search=Example&q=Canada&partner=Example&page=1&page_size=20")
	if listResponse.Code != 200 {
		t.Fatalf("list without enterprise header: want 200, got %d: %s", listResponse.Code, listResponse.Body.String())
	}
	if service.listEnterpriseID != "" || service.listFilter.Search != "Example" || service.listFilter.Query != "Canada" || service.listFilter.Partner != "Example" {
		t.Fatalf("list request scope/filters = (%q, %q, %q, %q), want (empty, Example, Canada, Example)", service.listEnterpriseID, service.listFilter.Search, service.listFilter.Query, service.listFilter.Partner)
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

	partnersResponse := api.Get("/get-university-partners")
	if partnersResponse.Code != 200 || !strings.Contains(partnersResponse.Body.String(), `"items":["Example Partner"]`) {
		t.Fatalf("partner list response = %d: %s", partnersResponse.Code, partnersResponse.Body.String())
	}

	detailResponse := api.Get("/get-university-by-id?id=university-id")
	if detailResponse.Code != 200 {
		t.Fatalf("detail without enterprise header: want 200, got %d: %s", detailResponse.Code, detailResponse.Body.String())
	}
	if service.getEnterpriseID != "" {
		t.Fatalf("detail enterprise ID = %q, want empty public scope", service.getEnterpriseID)
	}
}

func TestCopyUniversityRouteForwardsSkipFields(t *testing.T) {
	service := &universityServiceStub{}
	_, api := humatest.New(t)
	RegisterRoute(api, NewController(service))

	response := api.Post("/copy-university", map[string]any{
		"id":          "source-id",
		"course_ids":  []string{"course-id"},
		"skip_fields": []string{"logo_url", "requirements"},
	})
	if response.Code != 200 {
		t.Fatalf("copy response: want 200, got %d: %s", response.Code, response.Body.String())
	}
	if service.copySourceID != "source-id" || len(service.copyCourseIDs) != 1 || service.copyCourseIDs[0] != "course-id" {
		t.Fatalf("copy source/course IDs = (%q, %v)", service.copySourceID, service.copyCourseIDs)
	}
	if len(service.copySkipFields) != 2 || service.copySkipFields[0] != "logo_url" || service.copySkipFields[1] != "requirements" {
		t.Fatalf("skip fields = %v, want [logo_url requirements]", service.copySkipFields)
	}
}
