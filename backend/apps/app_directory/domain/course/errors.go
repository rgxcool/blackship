package course

import "centralize-directory/packages/common/domainerror"

var ErrInvalid = domainerror.New(422, "COURSE_INVALID_INPUT", "invalid input")

var (
	ErrNotFound            = domainerror.New(404, "COURSE_NOT_FOUND", "course not found")
	ErrDeleted             = domainerror.New(410, "COURSE_DELETED", "course has been deleted")
	ErrUniversityNotFound  = domainerror.New(404, "UNIVERSITY_NOT_FOUND", "university not found or not visible")
	ErrEnterpriseNotFound  = domainerror.New(404, "ENTERPRISE_NOT_FOUND", "enterprise not found")
	ErrSlugTaken           = domainerror.New(409, "COURSE_SLUG_TAKEN", "course slug already used in this university")
	ErrForbidden           = domainerror.New(403, "COURSE_FORBIDDEN", "not allowed")
	ErrUnknownField        = domainerror.New(422, "COURSE_UNKNOWN_PRIVATE_FIELD", "unknown private field")
	ErrInvalidStatus       = &domainerror.Error{Status: 422, Code: "COURSE_INVALID_STATUS", Message: "invalid status", Err: ErrInvalid}
	ErrInvalidIntakeMonth  = &domainerror.Error{Status: 422, Code: "COURSE_INVALID_INTAKE_MONTH", Message: "invalid intake month", Err: ErrInvalid}
	ErrInvalidDateRange    = &domainerror.Error{Status: 422, Code: "COURSE_INVALID_DATE_RANGE", Message: "invalid course date range", Err: ErrInvalid}
	ErrInvalidPrivateValue = &domainerror.Error{Status: 422, Code: "COURSE_INVALID_PRIVATE_VALUE", Message: "invalid private value", Err: ErrInvalid}
	ErrDeadlinePassed      = domainerror.New(422, "COURSE_DEADLINE_PASSED", "course application deadline has passed")
	ErrWaiverExpired       = domainerror.New(422, "COURSE_WAIVER_EXPIRED", "fee waiver has expired")
)
