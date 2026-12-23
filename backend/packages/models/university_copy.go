package models

// UniversityCopyResult says what a copy to Asterconsult did.
type UniversityCopyResult struct {
	UniversityID      string `json:"university_id"`
	UniversityCreated bool   `json:"university_created"`
	CoursesCopied     int    `json:"courses_copied"`
	CoursesSkipped    int    `json:"courses_skipped"`
}
