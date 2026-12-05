package courseservice

import (
	"testing"

	domain "centralize-directory/apps/app_directory/domain/course"
)

func TestCourseRowMapsUpdatedVersion(t *testing.T) {
	course, err := (courseRow{CourseID: "course-id", UpdatedVersion: 4}).toDomain(domain.Viewer{IsPlatform: true})
	if err != nil {
		t.Fatalf("toDomain: %v", err)
	}
	if course.UpdatedVersion != 4 {
		t.Fatalf("updated version = %d, want 4", course.UpdatedVersion)
	}
}
