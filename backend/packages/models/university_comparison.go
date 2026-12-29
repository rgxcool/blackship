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
	// Merged is what saving writes to Asterconsult's record.
	Merged []MergedValue `json:"merged"`
	// Version identifies the records compared; saving needs it.
	Version string `json:"version"`
}

// MergeReason says why a value was chosen.
type MergeReason string

const (
	MergeNewest       MergeReason = "newest"
	MergeMoreComplete MergeReason = "more_complete"
	MergeOnly         MergeReason = "only"
	MergeSame         MergeReason = "same"
	MergeCombined     MergeReason = "combined"
	MergeTie          MergeReason = "tie"    // different values changed at the same time
	MergeChosen       MergeReason = "chosen" // the admin picked it
)

type MergedValue struct {
	Field    string      `json:"field"`
	Value    any         `json:"value"`
	Current  any         `json:"current" doc:"Asterconsult's value now"`
	Changed  bool        `json:"changed"`
	Source   int         `json:"source" doc:"Index of the source the value comes from"`
	AlsoFrom []int       `json:"also_from" doc:"Sources that added parts the chosen value was missing"`
	Reason   MergeReason `json:"reason" enum:"newest,more_complete,only,same,combined,tie,chosen"`
	// Group is the field to send in a MergeChoice; fields of one group move together.
	Group string `json:"group"`
	// Options are the different values to choose from; empty when there is no choice.
	Options []MergeOption `json:"options"`
	// ChangedAt is empty when the value came from an earlier copy.
	ChangedAt *time.Time `json:"changed_at,omitempty"`
}

type MergeOption struct {
	Sources []int `json:"sources" doc:"Sources that have this value"`
	Value   any   `json:"value"`
}

// MergeChoice replaces the suggested value of a field with one source's value.
type MergeChoice struct {
	CourseID string `json:"course_id,omitempty" maxLength:"16" doc:"Empty for a field of the university"`
	Field    string `json:"field" minLength:"1" maxLength:"64"`
	Source   int    `json:"source" minimum:"0"`
}

type ComparisonSource struct {
	UniversityID   string    `json:"university_id"`
	Partner        string    `json:"partner"`
	IsAsterconsult bool      `json:"is_asterconsult"`
	Status         string    `json:"status"`
	UpdatedAt      time.Time `json:"updated_at"`
	CourseCount    int       `json:"course_count"`
}

// ComparisonField has one value per source, in source order; null means not filled in.
// Nested objects are listed by path, such as "tuition_fee.amount".
type ComparisonField struct {
	Field  string           `json:"field"`
	Result ComparisonResult `json:"result" enum:"same,single,combine,different"`
	Values []any            `json:"values"`
}

// CourseComparison lists only the fields that are not the same everywhere, and
// only the merged values that change Asterconsult's course.
type CourseComparison struct {
	ID      string            `json:"id" doc:"Send it in skip_course_ids to leave the course out"`
	Name    string            `json:"name"`
	Sources []int             `json:"sources" doc:"Indexes of the sources that have this course"`
	Fields  []ComparisonField `json:"fields"`
	Merged  []MergedValue     `json:"merged"`
}
