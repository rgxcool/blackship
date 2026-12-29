package persistent

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"models"
)

// Compared columns are the ones a copy moves, without internal IDs and the
// metadata that names the partner.
var (
	comparedUniversityShared = append([]string{"name"}, withoutColumns(refreshedUniversityShared,
		"institution_service_country_id", "institution_id")...)
	comparedCourseShared = withoutColumns(refreshedCourseShared, "country_service_id", "course_metadata")
)

func withoutColumns(columns []string, drop ...string) []string {
	return slices.DeleteFunc(slices.Clone(columns), func(c string) bool { return slices.Contains(drop, c) })
}

// Compare finds every owner's record of a university, with the same matching a
// copy uses, and compares the details and courses. It only reads.
func (r *UniversityRepository) Compare(ctx context.Context, id string) (*models.UniversityComparison, error) {
	db := r.db.WithContext(ctx)
	var src universityModel
	if err := db.Where("university_id = ?", id).Take(&src).Error; err != nil {
		return nil, translate(err)
	}
	universities, err := readRows(db, "university", "country_iso = ? AND deleted_at IS NULL AND (slug = ? OR match_key = ?)",
		src.CountryISO, src.Slug, src.MatchKey)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(universities))
	for i, u := range universities {
		ids[i] = recordString(u, "university_id")
	}
	courses, err := readRows(db, "course", "university_id IN ? AND deleted_at IS NULL", ids)
	if err != nil {
		return nil, err
	}
	return compareUniversities(universities, courses), nil
}

func compareUniversities(universities, courses []map[string]any) *models.UniversityComparison {
	owners := make([]string, len(universities))
	coursesOf := make([][]map[string]any, len(universities))
	out := &models.UniversityComparison{Sources: []models.ComparisonSource{}, Courses: []models.CourseComparison{}}
	for i, u := range universities {
		owners[i] = recordString(u, "created_by_enterprise_id")
		for _, c := range courses {
			if c["university_id"] == u["university_id"] {
				coursesOf[i] = append(coursesOf[i], c)
			}
		}
		partner := "Asterconsult"
		if owners[i] != "" {
			if partner = strings.TrimSpace(recordString(u, "created_by_enterprise_name")); partner == "" {
				partner = owners[i]
			}
		}
		updatedAt, _ := u["updated_at"].(time.Time)
		out.Sources = append(out.Sources, models.ComparisonSource{
			UniversityID: recordString(u, "university_id"), Partner: partner, Status: recordString(u, "status"),
			UpdatedAt: updatedAt, CourseCount: len(coursesOf[i]),
		})
	}

	out.Fields, out.Disagreements = compareRecords(universities, owners, comparedUniversityShared, copiedUniversityPrivate)

	for _, group := range groupCourses(coursesOf) {
		course := models.CourseComparison{Sources: []int{}, Fields: []models.ComparisonField{}}
		for i, record := range group {
			if record == nil {
				continue
			}
			if course.Name == "" {
				course.Name = recordString(record, "course_name")
			}
			course.Sources = append(course.Sources, i)
		}
		if len(course.Sources) > 1 {
			fields, different := compareRecords(group, owners, comparedCourseShared, copiedCoursePrivate)
			course.Fields = slices.DeleteFunc(fields, func(f models.ComparisonField) bool { return f.Result == models.ComparisonSame })
			out.Disagreements += different
		}
		out.Courses = append(out.Courses, course)
	}
	return out
}

// groupCourses puts the same course from each source in one group. A group has
// one entry per source; nil means that source does not have the course.
func groupCourses(coursesOf [][]map[string]any) [][]map[string]any {
	var groups [][]map[string]any
	var first []map[string]any // the course each group started with
	indexByID := map[any]int{}
	for source, courses := range coursesOf {
		for i, match := range matchCourses(courses, first) {
			if match != nil {
				groups[indexByID[match["course_id"]]][source] = courses[i]
				continue
			}
			group := make([]map[string]any, len(coursesOf))
			group[source] = courses[i]
			indexByID[courses[i]["course_id"]] = len(groups)
			groups = append(groups, group)
			first = append(first, courses[i])
		}
	}
	return groups
}

// compareRecords compares one record per source (nil if missing). A private
// column is read from its owner's key. It also counts the conflicting columns.
func compareRecords(records []map[string]any, owners, shared, private []string) ([]models.ComparisonField, int) {
	fields, different := []models.ComparisonField{}, 0
	add := func(column string, value func(i int) any) {
		values := make([]any, len(records))
		for i := range records {
			values[i] = value(i)
		}
		found := compareField(column, values)
		if hasDifference(found) {
			different++
		}
		fields = append(fields, found...)
	}
	for _, column := range shared {
		add(column, func(i int) any { return records[i][column] })
	}
	for _, column := range private {
		add(column, func(i int) any {
			byOwner, _ := records[i][column].(map[string]any)
			return byOwner[owners[i]]
		})
	}
	return fields, different
}

func hasDifference(fields []models.ComparisonField) bool {
	return slices.ContainsFunc(fields, func(f models.ComparisonField) bool { return f.Result == models.ComparisonDifferent })
}

// compareField compares one value per source. Objects are compared key by key,
// so one different key does not mark the whole object as different.
func compareField(field string, values []any) []models.ComparisonField {
	var filled []any
	for _, v := range values {
		if !isBlank(v) {
			filled = append(filled, v)
		}
	}
	if len(filled) == 0 {
		return nil
	}
	result := models.ComparisonDifferent
	objects, areObjects := allOf[map[string]any](filled)
	lists, areLists := allOf[[]any](filled)
	switch {
	case len(filled) == 1:
		result = models.ComparisonSingle
	case areObjects:
		keys := map[string]bool{}
		for _, o := range objects {
			for k := range o {
				keys[k] = true
			}
		}
		var out []models.ComparisonField
		for _, k := range slices.Sorted(maps.Keys(keys)) {
			nested := make([]any, len(values))
			for i, v := range values {
				o, _ := v.(map[string]any)
				nested[i] = o[k]
			}
			out = append(out, compareField(field+"."+k, nested)...)
		}
		return out
	case areLists:
		result = compareLists(lists)
	case !slices.ContainsFunc(filled, func(v any) bool { return !sameValue(v, filled[0]) }):
		result = models.ComparisonSame
	case field == "basic_description": // two descriptions can both be true
		result = models.ComparisonCombine
	}
	return []models.ComparisonField{{Field: field, Result: result, Values: values}}
}

// compareLists allows combining only when no entry contradicts another. Objects
// without a name (fees, dates) cannot be paired up, so a person has to look.
func compareLists(lists [][]any) models.ComparisonResult {
	within := func(a, b []any) bool {
		return !slices.ContainsFunc(a, func(x any) bool {
			return !slices.ContainsFunc(b, func(y any) bool { return sameValue(x, y) })
		})
	}
	if !slices.ContainsFunc(lists, func(l []any) bool { return !within(l, lists[0]) || !within(lists[0], l) }) {
		return models.ComparisonSame
	}
	for i, list := range lists {
		for _, x := range list {
			object, ok := x.(map[string]any)
			if !ok {
				continue
			}
			if isBlank(object["name"]) {
				return models.ComparisonDifferent
			}
			for _, y := range slices.Concat(lists[:i]...) {
				if sameItem(x, y) && hasDifference(compareField("", []any{x, y})) {
					return models.ComparisonDifferent
				}
			}
		}
	}
	return models.ComparisonCombine
}

// sameValue ignores case and outer spaces, and treats "20000" and 20000 as equal.
func sameValue(a, b any) bool {
	for _, v := range []any{a, b} {
		switch v.(type) {
		case map[string]any, []any:
			return reflect.DeepEqual(a, b)
		}
	}
	return strings.EqualFold(strings.TrimSpace(fmt.Sprint(a)), strings.TrimSpace(fmt.Sprint(b)))
}

func allOf[T any](values []any) ([]T, bool) {
	out := make([]T, len(values))
	for i, v := range values {
		typed, ok := v.(T)
		if !ok {
			return nil, false
		}
		out[i] = typed
	}
	return out, true
}
