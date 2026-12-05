package server

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"centralize-directory/packages/common"
	"centralize-directory/packages/common/domainerror"
)

func init() {
	huma.NewError = NewError
}

// NewError renders every error as a 200 envelope so clients branch on success, not on HTTP status.
func NewError(status int, message string, errs ...error) huma.StatusError {
	for _, err := range errs {
		if de, ok := errors.AsType[*domainerror.Error](err); ok {
			return errorResponse(common.ErrorBody{Status: de.Status, Code: de.Code, Message: de.Message})
		}
	}
	if status >= http.StatusInternalServerError {
		slog.Error(message, "status", status, "errors", errs)
		return errorResponse(common.ErrorBody{Status: status, Code: codeFor(status), Message: "something went wrong"})
	}
	body := common.ErrorBody{Status: status, Code: codeFor(status), Message: message}
	for _, err := range errs {
		if err == nil {
			continue
		}
		if d, ok := err.(huma.ErrorDetailer); ok {
			ed := d.ErrorDetail()
			body.Details = append(body.Details, common.FieldError{Location: ed.Location, Message: ed.Message, Value: ed.Value})
			continue
		}
		body.Details = append(body.Details, common.FieldError{Message: err.Error()})
	}
	if status == http.StatusUnprocessableEntity && len(body.Details) > 0 {
		body.Code = "VALIDATION_FAILED"
	}
	return errorResponse(body)
}

func errorResponse(body common.ErrorBody) *common.ErrorResponse {
	return &common.ErrorResponse{Err: body}
}

func codeFor(status int) string {
	return strings.ToUpper(strings.ReplaceAll(http.StatusText(status), " ", "_"))
}
