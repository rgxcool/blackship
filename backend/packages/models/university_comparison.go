package models

import "time"

// ComparisonResult says how the sources' values for one field relate.
type ComparisonResult string

const (
	ComparisonSame      ComparisonResult = "same"
	ComparisonSingle    ComparisonResult = "single"    // only one source has a value
	ComparisonCombine   ComparisonResult = "combine"   // lists or descriptions that can both be true
	ComparisonDifferent ComparisonResult = "different" // a person has to choose
)

// UniversityComparison shows one university as each owner recorded it.
type UniversityComparison struct {
	Sources []ComparisonSource `json:"sources"`
	Fields  []ComparisonField  `json:"fields"`
	Courses []CourseComparison `json:"courses"`
	// Disagreements counts the columns, on the university and its courses, that conflict.
	Disagreements int `json:"disagreements"`
}

type ComparisonSource struct {
	UniversityID string    `json:"university_id"`
	Partner      string    `json:"partner"`
	Status       string    `json:"status"`
	UpdatedAt    time.Time `json:"updated_at"`
	CourseCount  int       `json:"course_count"`
}

// ComparisonField has one value per source, in source order; null means not filled in.
// Nested objects are listed by path, such as "tuition_fee.amount".
type ComparisonField struct {
	Field  string           `json:"field"`
	Result ComparisonResult `json:"result" enum:"same,single,combine,different"`
	Values []any            `json:"values"`
}

// CourseComparison lists only the fields that are not the same everywhere.
type CourseComparison struct {
	Name    string            `json:"name"`
	Sources []int             `json:"sources" doc:"Indexes of the sources that have this course"`
	Fields  []ComparisonField `json:"fields"`
}
