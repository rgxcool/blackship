package domain

import (
	"errors"
	"fmt"
)

var (
	ErrInvalid = errors.New("invalid input")

	// ErrNotFound means no course with the requested id exists.
	ErrNotFound = errors.New("course not found")
	// ErrDeleted means the course exists but has been soft-deleted
	// (deleted_at is set).
	ErrDeleted = errors.New("course has been deleted")
	// ErrUniversityNotFound means the referenced university does not exist or
	// is not visible to the viewer.
	ErrUniversityNotFound = errors.New("university not found or not visible")
	// ErrEnterpriseNotFound means the referencing enterprise does not exist.
	ErrEnterpriseNotFound = errors.New("enterprise not found")
	// ErrSlugTaken maps to the course_university_slug_key unique index.
	ErrSlugTaken = errors.New("course slug already used in this university")
	// ErrForbidden means the viewer may not read or change the course.
	ErrForbidden = errors.New("not allowed")
	// ErrUnknownField means a private field is not a column of the course
	// table's enterprise-keyed jsonb maps.
	ErrUnknownField = errors.New("unknown private field")

	// ErrInvalidStatus means status is not DRAFT/PUBLISHED, or a requested
	// status transition is not allowed.
	ErrInvalidStatus = fmt.Errorf("%w: invalid status", ErrInvalid)
	// ErrInvalidIntakeMonth means an intake is not a three-letter month
	// abbreviation such as JAN or Sep.
	ErrInvalidIntakeMonth = fmt.Errorf("%w: invalid intake month", ErrInvalid)
	// ErrInvalidDateRange means the course dates are out of order.
	ErrInvalidDateRange = fmt.Errorf("%w: invalid course date range", ErrInvalid)
	// ErrInvalidPrivateValue means a private jsonb value is malformed.
	ErrInvalidPrivateValue = fmt.Errorf("%w: invalid private value", ErrInvalid)

	// ErrDeadlinePassed means applications can no longer be accepted for the
	// course (deadline is in the past).
	ErrDeadlinePassed = errors.New("course application deadline has passed")
	// ErrWaiverExpired means the application fee waiver is no longer valid
	// (waiver_valid_until is in the past).
	ErrWaiverExpired = errors.New("fee waiver has expired")
)
