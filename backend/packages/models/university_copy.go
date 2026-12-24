package models

// UniversityCopyResult says what a copy to Asterconsult did.
type UniversityCopyResult struct {
	UniversityID      string `json:"university_id"`
	UniversityCreated bool   `json:"university_created"`
	UniversityUpdated bool   `json:"university_updated"`
	CoursesCopied     int    `json:"courses_copied"`
	CoursesUpdated    int    `json:"courses_updated"`
	CoursesSkipped    int    `json:"courses_skipped"`
}
