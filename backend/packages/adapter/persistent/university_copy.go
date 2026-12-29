package persistent

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"models"
)

// Private fields copied to Asterconsult. Every other private map starts empty.
var (
	copiedUniversityPrivate = []string{"requirements", "english_requirements", "financial_requirements", "key_dates", "intakes"}
	emptyUniversityPrivate  = []string{"ownership_type", "agreement_type", "marquee_status", "is_publish_to_provider_hub", "indirect",
		"direct_contract", "agreement_details", "marquee_details", "resources", "counselling_territories", "contacts",
		"admission", "profile", "contract", "documents"}
	copiedCoursePrivate = []string{"intakes", "tuition_fee", "application_fee_waiver", "scholarship", "requirement_overrides", "proficiency_test_score"}
	emptyCoursePrivate  = []string{"is_feature", "is_publish_to_provider_hub", "marquee", "notes", "commission", "admission", "contacts", "document_checklist"}
)

// Shared columns a merge may update. Name, slug, status and verification of the
// Asterconsult university are never changed.
var (
	refreshedUniversityShared = []string{"logo_url", "website", "basic_description", "email", "location", "state",
		"institution_service_country_id", "institution_id", "default_duration", "default_stay_back_duration",
		"education_levels", "campuses", "university_info", "properties"}
	refreshedCourseShared = slices.DeleteFunc(slices.Clone(updateColumns), func(c string) bool {
		return c == "status" || c == "is_verified"
	})
)

var universityJSONColumns = map[string]struct{}{
	"campuses": {}, "university_info": {}, "properties": {}, "ownership_type": {}, "agreement_type": {}, "marquee_status": {},
	"is_publish_to_provider_hub": {}, "indirect": {}, "direct_contract": {}, "agreement_details": {}, "marquee_details": {},
	"requirements": {}, "english_requirements": {}, "financial_requirements": {}, "key_dates": {}, "resources": {},
	"counselling_territories": {}, "contacts": {}, "admission": {}, "intakes": {}, "profile": {}, "contract": {}, "documents": {},
}

var courseJSONColumns = map[string]struct{}{
	"basic_course_details": {}, "info": {}, "specialization": {}, "campus_location": {}, "tags": {}, "pathway": {}, "course_metadata": {},
	"is_feature": {}, "is_publish_to_provider_hub": {}, "marquee": {}, "intakes": {}, "tuition_fee": {},
	"application_fee_waiver": {}, "scholarship": {}, "requirement_overrides": {}, "proficiency_test_score": {},
	"notes": {}, "commission": {}, "admission": {}, "contacts": {}, "document_checklist": {},
}

func createCopy(tx *gorm.DB, src universityModel, partner string, res *models.UniversityCopyResult) error {
	// same name in another country: add the country code, as create does
	var taken int64
	if err := tx.Model(&universityModel{}).
		Where("deleted_at IS NULL AND COALESCE(created_by_enterprise_id, '') = '' AND slug = ?", src.Slug).
		Count(&taken).Error; err != nil {
		return err
	}
	slug := src.Slug
	if taken > 0 {
		slug += "-" + strings.ToLower(src.CountryISO)
	}
	sourceRows, err := jsonRows(tx, "university", "university_id = ? AND deleted_at IS NULL", src.ID)
	if err != nil {
		return err
	}
	if len(sourceRows) == 0 {
		return gorm.ErrRecordNotFound
	}
	values, err := copiedUniversityValues(sourceRows[0], partner, slug)
	if err != nil {
		return err
	}
	if err := tx.Model(&universityModel{}).Create(values).Error; err != nil {
		return translate(err)
	}
	if err := tx.Model(&universityModel{}).Select("university_id").
		Where("deleted_at IS NULL AND COALESCE(created_by_enterprise_id, '') = '' AND country_iso = ? AND slug = ?", src.CountryISO, slug).
		Take(&res.UniversityID).Error; err != nil {
		return err
	}
	res.UniversityCreated = true
	return nil
}

func copiedUniversityValues(source map[string]any, partner, slug string) (map[string]any, error) {
	values := maps.Clone(source)
	for _, column := range []string{"university_id", "created_at", "updated_at", "updated_version", "deleted_at"} {
		delete(values, column)
	}
	values["created_by_enterprise_id"] = nil
	values["created_by_enterprise_name"] = ""
	values["is_asterconsult"] = true
	values["slug"] = slug
	values["status"] = string(models.StatusDraft)
	values["is_verified"] = false
	for _, column := range copiedUniversityPrivate {
		values[column] = copyPrivateValue(source[column], partner)
	}
	for _, column := range emptyUniversityPrivate {
		values[column] = map[string]any{}
	}
	return databaseCopyValues("university", values)
}

// change is one field in an activity entry.
type change struct {
	Old any `json:"old,omitempty"`
	New any `json:"new,omitempty"`
}

type copyChanges map[string]change

// jsonRows reads and locks rows through GORM. Table and condition are fixed by
// this package; request values are always bound parameters.
func jsonRows(tx *gorm.DB, table, where string, args ...any) ([]map[string]any, error) {
	return readRows(tx.Clauses(clause.Locking{Strength: "UPDATE"}), table, where, args...)
}

// readRows is jsonRows without the lock.
func readRows(tx *gorm.DB, table, where string, args ...any) ([]map[string]any, error) {
	idColumn, err := recordIDColumn(table)
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	if err := tx.Table(table).Where(where, args...).
		Order("created_at").Order(idColumn).Find(&rows).Error; err != nil {
		return nil, err
	}
	for i, row := range rows {
		rows[i], err = normalizeCopyRecord(table, row)
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func normalizeCopyRecord(table string, row map[string]any) (map[string]any, error) {
	row = normalizeRecord(row)
	arrayColumns := []string{}
	jsonColumns := universityJSONColumns
	switch table {
	case "university":
		arrayColumns = []string{"education_levels"}
	case "course":
		arrayColumns = []string{"intake_months"}
		jsonColumns = courseJSONColumns
	}
	// jsonb scans into a map as a string; decode it or it gets encoded twice on write
	for column := range jsonColumns {
		if text, ok := row[column].(string); ok {
			row[column] = normalizeRecordValue([]byte(text))
		}
	}
	for _, column := range arrayColumns {
		var values []string
		switch value := row[column].(type) {
		case []string:
			values = value
		case []any:
			for _, item := range value {
				text, ok := item.(string)
				if !ok {
					return nil, fmt.Errorf("invalid %s array item %T", column, item)
				}
				values = append(values, text)
			}
		case string:
			var parsed pq.StringArray
			if err := parsed.Scan(value); err != nil {
				return nil, fmt.Errorf("decode %s: %w", column, err)
			}
			values = parsed
		case nil:
			values = []string{}
		}
		items := make([]any, len(values))
		for i, value := range values {
			items[i] = value
		}
		row[column] = items
	}
	return row, nil
}

func databaseCopyValues(table string, values map[string]any) (map[string]any, error) {
	jsonColumns := universityJSONColumns
	arrayColumns := map[string]struct{}{"education_levels": {}}
	if table == "course" {
		jsonColumns = courseJSONColumns
		arrayColumns = map[string]struct{}{"intake_months": {}}
	}
	out := make(map[string]any, len(values))
	for column, value := range values {
		if _, ok := jsonColumns[column]; ok {
			body, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			out[column] = gorm.Expr("?::jsonb", string(body))
			continue
		}
		if _, ok := arrayColumns[column]; ok {
			items, ok := value.([]any)
			if !ok {
				return nil, fmt.Errorf("invalid %s value %T", column, value)
			}
			array := make(pq.StringArray, len(items))
			for i, item := range items {
				text, ok := item.(string)
				if !ok {
					return nil, fmt.Errorf("invalid %s item %T", column, item)
				}
				array[i] = text
			}
			out[column] = array
			continue
		}
		out[column] = value
	}
	return out, nil
}

// matchCourses pairs each source course with an Asterconsult course, from the
// surest match to the loosest. A key shared by several courses is not guessed
// at, and no course is paired twice. The result is parallel to src; nil means
// the course is new.
func matchCourses(src, dst []map[string]any) []map[string]any {
	text := func(c map[string]any, column string) string {
		s, _ := c[column].(string)
		return strings.ToLower(strings.Join(strings.Fields(s), " "))
	}
	name := func(c map[string]any) string { return text(c, "course_name") }

	out := make([]map[string]any, len(src))
	claimed := make([]bool, len(dst))
	pair := func(key func(c map[string]any) string) {
		from, to := map[string][]int{}, map[string][]int{}
		for i, c := range src {
			if out[i] == nil {
				from[key(c)] = append(from[key(c)], i)
			}
		}
		for i, c := range dst {
			if !claimed[i] {
				to[key(c)] = append(to[key(c)], i)
			}
		}
		for k, i := range from {
			if j := to[k]; k != "" && len(i) == 1 && len(j) == 1 {
				out[i[0]], claimed[j[0]] = dst[j[0]], true
			}
		}
	}
	pair(func(c map[string]any) string { s, _ := c["slug"].(string); return s })
	// the CRM import wrote slugs with "_", this service writes them with "-"
	pair(func(c map[string]any) string { return strings.ReplaceAll(text(c, "slug"), "_", "-") })
	pair(func(c map[string]any) string { return name(c) + "|" + text(c, "level") })
	pair(func(c map[string]any) string { return name(c) + "|" + singularWords(text(c, "level")) })

	// a missing level matches any level, if each side has one course with the name
	srcNames, dstNames := map[string]int{}, map[string][]int{}
	for _, c := range src {
		srcNames[name(c)]++
	}
	for i, c := range dst {
		dstNames[name(c)] = append(dstNames[name(c)], i)
	}
	for i, c := range src {
		j := dstNames[name(c)]
		if out[i] != nil || name(c) == "" || srcNames[name(c)] != 1 || len(j) != 1 || claimed[j[0]] {
			continue
		}
		if text(c, "level") == "" || text(dst[j[0]], "level") == "" {
			out[i], claimed[j[0]] = dst[j[0]], true
		}
	}
	return out
}

// singularWords makes "Masters" and "Master's" the same as "Master".
func singularWords(text string) string {
	words := strings.Fields(strings.NewReplacer("'", "", "’", "").Replace(text))
	for i, word := range words {
		words[i] = strings.TrimSuffix(word, "s")
	}
	return strings.Join(words, " ")
}

func copiedCourseValues(source map[string]any, partner, targetUniversityID string) (map[string]any, error) {
	values := maps.Clone(source)
	for _, column := range []string{"course_id", "created_at", "updated_at", "updated_version", "deleted_at"} {
		delete(values, column)
	}
	values["university_id"] = targetUniversityID
	values["created_by_enterprise_id"] = nil
	values["is_asterconsult"] = true
	values["status"] = string(models.StatusDraft)
	values["is_verified"] = false
	for _, column := range copiedCoursePrivate {
		values[column] = copyPrivateValue(source[column], partner)
	}
	for _, column := range emptyCoursePrivate {
		values[column] = map[string]any{}
	}
	if metadata, ok := source["course_metadata"].(map[string]any); ok {
		metadata = maps.Clone(metadata)
		delete(metadata, "partner")
		delete(metadata, "partners")
		values["course_metadata"] = metadata
	}
	return databaseCopyValues("course", values)
}

func copyPrivateValue(value any, partner string) map[string]any {
	private, _ := value.(map[string]any)
	partnerValue, ok := private[partner]
	if !ok || isBlank(partnerValue) {
		return map[string]any{}
	}
	return map[string]any{"": partnerValue}
}

// logCopy writes the single activity entry for one copy.
func logCopy(tx *gorm.DB, universityID string, changes copyChanges) error {
	body, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	who := models.ActorFrom(tx.Statement.Context)
	var university universityModel
	if err := tx.Select("university_id, updated_version").Where("university_id = ?", universityID).Take(&university).Error; err != nil {
		return err
	}
	entry := directoryLogModel{
		EntityType: "university", EntityID: universityID, UniversityID: universityID,
		Action: actionCopy, Version: university.UpdatedVersion, ActorIsPlatform: true,
		ActorUserName: stringPointer(who.Name), ActorEmail: stringPointer(who.Email), ActorAvatar: stringPointer(who.Avatar),
		Changes: jsonCol[json.RawMessage]{V: body},
	}
	return tx.Create(&entry).Error
}
