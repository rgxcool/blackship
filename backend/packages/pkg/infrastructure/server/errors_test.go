package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"centralize-directory/packages/common/domainerror"
)

func render(t *testing.T, se huma.StatusError) map[string]any {
	t.Helper()
	if se.GetStatus() != http.StatusOK {
		t.Fatalf("status = %d, want 200", se.GetStatus())
	}
	raw, _ := json.Marshal(se)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if m["success"] != false || m["data"] != nil {
		t.Fatalf("envelope = %s", raw)
	}
	return m["error"].(map[string]any)
}

func TestNewErrorEnvelopes(t *testing.T) {
	notFound := domainerror.New(404, "COURSE_NOT_FOUND", "course not found")
	e := render(t, NewError(500, "unexpected error occurred", fmt.Errorf("wrap: %w", notFound)))
	if e["code"] != "COURSE_NOT_FOUND" || e["status"] != float64(404) {
		t.Fatalf("domain error = %v", e)
	}

	e = render(t, NewError(500, "unexpected error occurred", errors.New("pq: secret table detail")))
	if e["message"] != "something went wrong" || e["details"] != nil {
		t.Fatalf("internal error leaked: %v", e)
	}

	e = render(t, NewError(422, "validation failed", &huma.ErrorDetail{Location: "body.name", Message: "required"}))
	d := e["details"].([]any)[0].(map[string]any)
	if e["code"] != "VALIDATION_FAILED" || d["location"] != "body.name" {
		t.Fatalf("validation = %v", e)
	}
}
