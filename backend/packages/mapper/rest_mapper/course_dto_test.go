package rest_mapper

import (
	"common"
	"testing"

	"models"
)

func TestListCoursesInputToFilterTrimsUniversity(t *testing.T) {
	in := common.Request[ListCoursesBody]{Body: ListCoursesBody{University: "  North Coast University  "}}
	filter := in.Body.ToFilter()
	if filter.University != "North Coast University" {
		t.Fatalf("University = %q, want trimmed university name", filter.University)
	}
}

func TestListCoursesInputMapsSearchFieldsAndDisplayNames(t *testing.T) {
	in := ListCoursesBody{Keyword: "  Canada  ", PartnerSearch: "  Example Partner  "}
	filter := in.ToFilter()
	if filter.Keyword != "Canada" || filter.PartnerSearch != "Example Partner" {
		t.Fatalf("search filters = (%q, %q), want trimmed values", filter.Keyword, filter.PartnerSearch)
	}

	course := models.Course{
		UniversityName: "Example University",
		CountryISO:     "CAN",
		CountryName:    "Canada",
		PartnerName:    "Example Partner",
	}
	item := toListItem(course)
	if item.UniversityName != course.UniversityName || item.CountryISO != course.CountryISO || item.CountryName != course.CountryName || item.PartnerName != course.PartnerName {
		t.Fatalf("list display fields = (%q, %q, %q, %q)", item.UniversityName, item.CountryISO, item.CountryName, item.PartnerName)
	}
}

func TestCourseResponsesIncludeCreatorEnterpriseID(t *testing.T) {
	course := models.Course{ID: "course-id", CreatedByEnterpriseID: "enterprise-id", UpdatedVersion: 7}
	if item := toListItem(course); item.CreatedByEnterpriseID != "enterprise-id" {
		t.Fatalf("list enterprise ID = %q, want enterprise-id", item.CreatedByEnterpriseID)
	}
	if item := toListItem(course); item.UpdatedVersion != 7 {
		t.Fatalf("list updated version = %d, want 7", item.UpdatedVersion)
	}
	if response := ToCourseResponse(&course); response.CreatedByEnterpriseID != "enterprise-id" {
		t.Fatalf("detail enterprise ID = %q, want enterprise-id", response.CreatedByEnterpriseID)
	}
	if response := ToCourseResponse(&course); response.UpdatedVersion != 7 {
		t.Fatalf("detail updated version = %d, want 7", response.UpdatedVersion)
	}
}
