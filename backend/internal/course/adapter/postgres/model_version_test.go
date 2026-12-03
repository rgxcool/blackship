package postgres

import (
	"testing"

	"centralize-directory/internal/course/domain"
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
