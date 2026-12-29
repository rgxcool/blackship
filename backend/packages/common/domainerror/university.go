package domainerror

var (
	ErrUniversityNotFound      = New(404, "UNIVERSITY_NOT_FOUND", "university not found")
	ErrUniversitySlugTaken     = New(409, "UNIVERSITY_SLUG_TAKEN", "university slug already in use")
	ErrUniversityDuplicate     = New(409, "UNIVERSITY_DUPLICATE", "university already exists")
	ErrUniversityChanged       = New(409, "UNIVERSITY_CHANGED", "a record changed since you opened the summary, please review it again")
	ErrUniversityInvalidStatus = New(422, "UNIVERSITY_INVALID_STATUS", "invalid university status")
	ErrUniversityInvalidInput  = New(422, "UNIVERSITY_INVALID_INPUT", "invalid university input")
	ErrUniversityForbidden     = New(403, "UNIVERSITY_FORBIDDEN", "you are not allowed to change this university")
)
