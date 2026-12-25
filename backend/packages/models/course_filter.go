package models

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

//false booleans mean "no filter".

type CourseFilter struct {
	Query         string // part of the course name
	Keyword       string // title, code, ID or university country
	PartnerSearch string // partner name or ID
	Sort          string

	Country        string // ISO-3 code
	University     string // case-insensitive partial university name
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

	IsAsterconsult *bool // nil means no filter

	// OwnerRegistryIDs keeps courses of universities those enterprises created or hold an agreement for.
	OwnerRegistryIDs []string
	PublishedOnly    bool // published course at a non-draft university

	Verified        bool
	InterviewNeeded bool

	Page  int
	Limit int
}
