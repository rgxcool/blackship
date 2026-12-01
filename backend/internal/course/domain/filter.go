package domain

// Course filter values mirror the frontend CourseFilterValues shape.
const (
	DurationUnder1Year = "Under 1 Year"
	Duration1To2Years  = "1–2 Years"
	Duration2To3Years  = "2–3 Years"
	Duration3PlusYears = "3+ Years"
)

const (
	ScholarshipAvailable   = "available"
	ScholarshipUnavailable = "unavailable"
)

const (
	ScholarshipModeFlat       = "flat"
	ScholarshipModePercentage = "percentage"
)

// Course sort values mirror the frontend courseSortOptions.
const (
	SortRelevance   = "relevance"
	SortTuitionLow  = "tuition-low"
	SortTuitionHigh = "tuition-high"
)

// Filter narrows a course search. Empty strings and
// false booleans mean "no filter".

type Filter struct {
	Query string
	Sort  string

	Country        string // ISO-3 code
	University     string // university name
	Level          string
	Stream         string
	Faculty        string
	Specialization string
	Duration       string
	Intake         string
	Language       string
	Partner        string

	MinimumTuition string
	MaximumTuition string

	Scholarship        string
	ScholarshipMode    string
	MinimumScholarship string
	MaximumScholarship string

	Verified        bool
	InterviewNeeded bool

	Page  int
	Limit int
}
