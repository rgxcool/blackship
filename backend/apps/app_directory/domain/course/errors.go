package course

import (
	"errors"
	"fmt"
)

type APIError struct {
	Code    int
	Message string
	Err     error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code %d: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("code %d: %s", e.Code, e.Message)
}

func (e *APIError) Unwrap() error {
	return e.Err
}

func (e *APIError) Is(target error) bool {
	var te *APIError
	if errors.As(target, &te) {
		return e.Code == te.Code
	}
	return false
}

var (
	ErrInvalid = &APIError{Code: 422, Message: "invalid input"}

	ErrNotFound = &APIError{Code: 404, Message: "course not found"}

	ErrDeleted = &APIError{Code: 410, Message: "course has been deleted"}

	ErrUniversityNotFound = &APIError{Code: 404, Message: "university not found or not visible"}

	ErrEnterpriseNotFound = &APIError{Code: 404, Message: "enterprise not found"}

	ErrSlugTaken = &APIError{Code: 409, Message: "course slug already used in this university"}

	ErrForbidden = &APIError{Code: 403, Message: "not allowed"}

	ErrUnknownField = &APIError{Code: 422, Message: "unknown private field"}

	ErrInvalidStatus = &APIError{Code: 422, Message: "invalid status", Err: ErrInvalid}

	ErrInvalidIntakeMonth = &APIError{Code: 422, Message: "invalid intake month", Err: ErrInvalid}

	ErrInvalidDateRange = &APIError{Code: 422, Message: "invalid course date range", Err: ErrInvalid}

	ErrInvalidPrivateValue = &APIError{Code: 422, Message: "invalid private value", Err: ErrInvalid}

	ErrDeadlinePassed = &APIError{Code: 422, Message: "course application deadline has passed"}

	ErrWaiverExpired = &APIError{Code: 422, Message: "fee waiver has expired"}
)
