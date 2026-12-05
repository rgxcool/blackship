package university

import "errors"

var (
	ErrNotFound            = errors.New("university not found")
	ErrSlugTaken           = errors.New("university slug already in use")
	ErrDuplicateUniversity = errors.New("university already exists")
	ErrInvalidStatus       = errors.New("invalid university status")
	ErrInvalidInput        = errors.New("invalid university input")
	ErrForbidden           = errors.New("not allowed to modify this university")
)
