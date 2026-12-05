package university

import "centralize-directory/packages/common/domainerror"

var (
	ErrNotFound            = domainerror.New(404, "UNIVERSITY_NOT_FOUND", "university not found")
	ErrSlugTaken           = domainerror.New(409, "UNIVERSITY_SLUG_TAKEN", "university slug already in use")
	ErrDuplicateUniversity = domainerror.New(409, "UNIVERSITY_DUPLICATE", "university already exists")
	ErrInvalidStatus       = domainerror.New(422, "UNIVERSITY_INVALID_STATUS", "invalid university status")
	ErrInvalidInput        = domainerror.New(422, "UNIVERSITY_INVALID_INPUT", "invalid university input")
	ErrForbidden           = domainerror.New(403, "UNIVERSITY_FORBIDDEN", "you are not allowed to change this university")
)
