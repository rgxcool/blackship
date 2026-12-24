package persistent

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/lib/pq"
	"gorm.io/gorm/clause"
)

func TestMergeValueUsesLatestPartnerValueAndPreservesBlanks(t *testing.T) {
	old := map[string]any{"website": "https://old.example"}
	if got := mergeValue(old, map[string]any{"website": "https://new.example"}, false); !reflect.DeepEqual(got, map[string]any{"website": "https://new.example"}) {
		t.Fatalf("single-partner update = %#v", got)
	}
	for _, blank := range []any{nil, "  ", map[string]any{}, []any{}} {
		if got := mergeValue(old, blank, true); !reflect.DeepEqual(got, old) {
			t.Errorf("blank update %#v erased existing value: %#v", blank, got)
		}
	}
}

func TestMergeValueCombinesPartnerObjectsAndLists(t *testing.T) {
	oldCampus := map[string]any{"name": "North Terrace", "city": "Adelaide", "building": "Old Wing"}
	newCampus := map[string]any{"name": "north terrace", "city": "Adelaide", "building": "New Wing"}
	old := map[string]any{
		"website":  "https://a.example",
		"details":  map[string]any{"old": true},
		"months":   []any{"Feb", "Jul"},
		"campuses": []any{oldCampus},
	}
	new := map[string]any{
		"website":  "https://b.example",
		"details":  map[string]any{"new": true},
		"months":   []any{"feb", "Nov"},
		"campuses": []any{newCampus, map[string]any{"name": "Sydney", "city": "Sydney"}},
	}
	want := map[string]any{
		"website": "https://b.example",
		"details": map[string]any{"old": true, "new": true},
		"months":  []any{"Feb", "Jul", "Nov"},
		"campuses": []any{
			map[string]any{"name": "north terrace", "city": "Adelaide", "building": "New Wing"},
			map[string]any{"name": "Sydney", "city": "Sydney"},
		},
	}
	if got := mergeValue(old, new, true); !reflect.DeepEqual(got, want) {
		t.Fatalf("combined value = %#v, want %#v", got, want)
	}
}

func TestMergeValueCombinesBooleansWithoutClearingTrue(t *testing.T) {
	if got := mergeValue(true, false, true); got != true {
		t.Fatalf("combined true and false = %#v, want true", got)
	}
	if got := mergeValue(false, true, true); got != true {
		t.Fatalf("combined false and true = %#v, want true", got)
	}
	if got := mergeValue(true, false, false); got != false {
		t.Fatalf("single-partner latest false = %#v, want false", got)
	}
}

func TestNormalizeCopyRecordPreservesTextArraysAndJSONNumbers(t *testing.T) {
	row, err := normalizeCopyRecord("university", map[string]any{
		"education_levels": `{"Masters","PhD"}`,
		"university_info":  []byte(`{"count":12345678901234567890}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := row["education_levels"], []any{"Masters", "PhD"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("education levels = %#v, want %#v", got, want)
	}
	info := row["university_info"].(map[string]any)
	if got, want := info["count"], json.Number("12345678901234567890"); got != want {
		t.Fatalf("JSON number = %#v, want %#v", got, want)
	}
}

func TestCopiedCourseValuesUseGormJSONAndTextArrayValues(t *testing.T) {
	source := map[string]any{
		"course_id":                "source-course",
		"university_id":            "source-university",
		"created_by_enterprise_id": "partner",
		"course_name":              "Master of Computing",
		"slug":                     "master-of-computing",
		"status":                   "PUBLISHED",
		"is_asterconsult":          false,
		"is_verified":              true,
		"updated_version":          int64(7),
		"created_at":               "old-created-at",
		"course_metadata":          map[string]any{"partner": "Partner", "partners": []any{"Partner"}, "other": "keep"},
		"intake_months":            []any{"Feb", "Jul"},
		"tuition_fee":              map[string]any{"partner": map[string]any{"amount": json.Number("40000")}},
	}
	values, err := copiedCourseValues(source, "partner", "target-university")
	if err != nil {
		t.Fatal(err)
	}
	for _, generated := range []string{"course_id", "created_at", "updated_at", "updated_version", "deleted_at"} {
		if _, ok := values[generated]; ok {
			t.Errorf("generated field %q was included in copy", generated)
		}
	}
	if values["university_id"] != "target-university" || values["created_by_enterprise_id"] != nil || values["is_asterconsult"] != true || values["status"] != "DRAFT" || values["is_verified"] != false {
		t.Fatalf("copy ownership/status values = %#v", values)
	}
	if got := values["intake_months"].(pq.StringArray); !reflect.DeepEqual(got, pq.StringArray{"Feb", "Jul"}) {
		t.Fatalf("intake months = %#v", got)
	}
	metadata := values["course_metadata"].(clause.Expr)
	var copiedMetadata map[string]any
	if err := json.Unmarshal([]byte(metadata.Vars[0].(string)), &copiedMetadata); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(copiedMetadata, map[string]any{"other": "keep"}) {
		t.Fatalf("course metadata = %#v", copiedMetadata)
	}
	tuition := values["tuition_fee"].(clause.Expr)
	var copiedTuition map[string]any
	if err := json.Unmarshal([]byte(tuition.Vars[0].(string)), &copiedTuition); err != nil {
		t.Fatal(err)
	}
	if _, ok := copiedTuition["partner"]; ok {
		t.Fatalf("partner-private tuition was not re-keyed: %#v", copiedTuition)
	}
	private, ok := copiedTuition[""].(map[string]any)
	if !ok || private["amount"] != float64(40000) {
		t.Fatalf("Asterconsult tuition = %#v", copiedTuition)
	}
}
