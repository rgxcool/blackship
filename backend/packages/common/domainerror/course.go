package domainerror

var ErrCourseInvalid = New(422, "COURSE_INVALID_INPUT", "invalid input")

var (
	ErrCourseNotFound            = New(404, "COURSE_NOT_FOUND", "course not found")
	ErrCourseDeleted             = New(410, "COURSE_DELETED", "course has been deleted")
	ErrCourseUniversityNotFound  = New(404, "UNIVERSITY_NOT_FOUND", "university not found or not visible")
	ErrEnterpriseNotFound        = New(404, "ENTERPRISE_NOT_FOUND", "enterprise not found")
	ErrCourseSlugTaken           = New(409, "COURSE_SLUG_TAKEN", "course slug already used in this university")
	ErrCourseForbidden           = New(403, "COURSE_FORBIDDEN", "not allowed")
	ErrCourseUnknownField        = New(422, "COURSE_UNKNOWN_PRIVATE_FIELD", "unknown private field")
	ErrCourseInvalidStatus       = &Error{Status: 422, Code: "COURSE_INVALID_STATUS", Message: "invalid status", Err: ErrCourseInvalid}
	ErrCourseInvalidIntakeMonth  = &Error{Status: 422, Code: "COURSE_INVALID_INTAKE_MONTH", Message: "invalid intake month", Err: ErrCourseInvalid}
	ErrCourseInvalidDateRange    = &Error{Status: 422, Code: "COURSE_INVALID_DATE_RANGE", Message: "invalid course date range", Err: ErrCourseInvalid}
	ErrCourseInvalidPrivateValue = &Error{Status: 422, Code: "COURSE_INVALID_PRIVATE_VALUE", Message: "invalid private value", Err: ErrCourseInvalid}
	ErrCourseDeadlinePassed      = New(422, "COURSE_DEADLINE_PASSED", "course application deadline has passed")
	ErrCourseWaiverExpired       = New(422, "COURSE_WAIVER_EXPIRED", "fee waiver has expired")
)
