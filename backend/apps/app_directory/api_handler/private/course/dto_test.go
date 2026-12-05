package privatecourse

import (
	"centralize-directory/packages/common"
	"testing"

	domain "centralize-directory/apps/app_directory/domain/course"
)

func TestListCoursesInputToFilterTrimsUniversity(t *testing.T) {
	in := common.Request[ListCoursesBody]{Body: ListCoursesBody{University: "  North Coast University  "}}
	filter := in.Body.toFilter()
	if filter.University != "North Coast University" {
		t.Fatalf("University = %q, want trimmed university name", filter.University)
	}
}

func TestCourseResponsesIncludeCreatorEnterpriseID(t *testing.T) {
	course := domain.Course{ID: "course-id", CreatedByEnterpriseID: "enterprise-id", UpdatedVersion: 7}
	if item := toListItem(course); item.CreatedByEnterpriseID != "enterprise-id" {
		t.Fatalf("list enterprise ID = %q, want enterprise-id", item.CreatedByEnterpriseID)
	}
	if item := toListItem(course); item.UpdatedVersion != 7 {
		t.Fatalf("list updated version = %d, want 7", item.UpdatedVersion)
	}
	if response := toResponse(&course); response.CreatedByEnterpriseID != "enterprise-id" {
		t.Fatalf("detail enterprise ID = %q, want enterprise-id", response.CreatedByEnterpriseID)
	}
	if response := toResponse(&course); response.UpdatedVersion != 7 {
		t.Fatalf("detail updated version = %d, want 7", response.UpdatedVersion)
	}
}
