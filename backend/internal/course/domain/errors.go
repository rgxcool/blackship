package domain

import (
	"errors"
	"fmt"
)

var (
	ErrInvalid = errors.New("invalid input")

	ErrNotFound = errors.New("course not found")

	ErrDeleted = errors.New("course has been deleted")

	ErrUniversityNotFound = errors.New("university not found or not visible")

	ErrEnterpriseNotFound = errors.New("enterprise not found")

	ErrSlugTaken = errors.New("course slug already used in this university")

	ErrForbidden = errors.New("not allowed")

	ErrUnknownField = errors.New("unknown private field")


	ErrInvalidStatus = fmt.Errorf("%w: invalid status", ErrInvalid)

	ErrInvalidIntakeMonth = fmt.Errorf("%w: invalid intake month", ErrInvalid)

	ErrInvalidDateRange = fmt.Errorf("%w: invalid course date range", ErrInvalid)

	ErrInvalidPrivateValue = fmt.Errorf("%w: invalid private value", ErrInvalid)


	ErrDeadlinePassed = errors.New("course application deadline has passed")
	ErrWaiverExpired = errors.New("fee waiver has expired")
)
