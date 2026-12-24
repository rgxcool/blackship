package persistent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"gorm.io/gorm"

	"common/domainerror"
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

// Shared columns a re-copy may update. Name, slug, status and verification of the
// Asterconsult university are never changed.
var (
	refreshedUniversityShared = []string{"logo_url", "website", "basic_description", "email", "location", "state",
		"institution_service_country_id", "institution_id", "default_duration", "default_stay_back_duration",
		"education_levels", "campuses", "university_info", "properties"}
	refreshedCourseShared = slices.DeleteFunc(slices.Clone(updateColumns), func(c string) bool {
		return c == "status" || c == "is_verified"
	})
)

// optionalUniversityFields are the fields an admin may leave out, with the
// empty value each one gets. Name and country are always copied.
var optionalUniversityFields = map[string]string{
	"logo_url": "NULL", "website": "NULL", "basic_description": "NULL", "email": "NULL", "location": "NULL", "state": "NULL",
	"education_levels": "'[]'::jsonb", "campuses": "'[]'::jsonb", "university_info": "'{}'::jsonb", "properties": "'{}'::jsonb",
	"requirements": "'{}'::jsonb", "english_requirements": "'{}'::jsonb", "financial_requirements": "'{}'::jsonb",
	"key_dates": "'{}'::jsonb", "intakes": "'{}'::jsonb",
}

// skipped blanks the chosen fields. Only names found in the map above reach the SQL.
func skipped(fields []string) (string, error) {
	out := ""
	for _, f := range fields {
		empty, ok := optionalUniversityFields[f]
		if !ok {
			return "", domainerror.ErrUniversityInvalidInput
		}
		out += " || jsonb_build_object('" + f + "', " + empty + ")"
	}
	return out, nil
}

// overrides builds the jsonb that replaces columns of the source row "s".
// Private values move from the source owner's key to Asterconsult's key ("").
// The column names are the fixed lists above, never user input.
func overrides(idColumn string, copied, empty []string) string {
	parts := []string{
		"jsonb_build_object('" + idColumn + "', left(replace(gen_random_uuid()::text, '-', ''), 16), " +
			"'created_by_enterprise_id', NULL, 'is_asterconsult', true, 'status', 'DRAFT', 'is_verified', false, " +
			"'updated_version', 1, 'created_at', now(), 'updated_at', now(), 'deleted_at', NULL)",
	}
	for _, c := range copied {
		key := "COALESCE(s.created_by_enterprise_id, '')"
		parts = append(parts, "jsonb_build_object('"+c+"', CASE WHEN s."+c+" -> "+key+" IS NULL THEN '{}'::jsonb "+
			"ELSE jsonb_build_object('', s."+c+" -> "+key+") END)")
	}
	for _, c := range empty {
		parts = append(parts, "jsonb_build_object('"+c+"', '{}'::jsonb)")
	}
	return strings.Join(parts, " || ")
}

// CopyToAsterconsult copies a partner's university and the chosen courses, or
// updates the Asterconsult copy that already exists. One activity entry
// describes everything that changed; a copy that changes nothing logs nothing.
func (r *UniversityRepository) CopyToAsterconsult(ctx context.Context, sourceID string, courseIDs, skipFields []string) (*models.UniversityCopyResult, error) {
	blank, err := skipped(skipFields)
	if err != nil {
		return nil, err
	}
	res := &models.UniversityCopyResult{}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var src universityModel
		if err := tx.Where("university_id = ? AND deleted_at IS NULL", sourceID).Take(&src).Error; err != nil {
			return translate(err)
		}
		partner := deref(src.CreatedByEnterpriseID)
		if partner == "" {
			return domainerror.ErrUniversityInvalidInput // already Asterconsult's
		}

		// two copies of the same university must not run side by side
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "copy:"+src.CountryISO+":"+src.MatchKey).Error; err != nil {
			return err
		}

		// reuse Asterconsult's record if it already has this university
		if err := tx.Raw(`SELECT university_id FROM university
			WHERE deleted_at IS NULL AND COALESCE(created_by_enterprise_id, '') = '' AND country_iso = ? AND (slug = ? OR match_key = ?)
			ORDER BY (slug = ?) DESC LIMIT 1`, src.CountryISO, src.Slug, src.MatchKey, src.Slug).Scan(&res.UniversityID).Error; err != nil {
			return err
		}
		changes := copyChanges{}
		combine := false
		if res.UniversityID == "" {
			if err := createCopy(tx, src, blank, res); err != nil {
				return err
			}
			changes["university_created"] = change{New: true}
		} else {
			var err error
			if combine, err = hasOtherContributors(tx, res.UniversityID, partner); err != nil {
				return err
			}
			if res.UniversityUpdated, err = refreshUniversity(tx, sourceID, partner, res.UniversityID, skipFields, combine, changes); err != nil {
				return err
			}
		}

		if len(courseIDs) > 0 {
			if err := copyCourses(tx, sourceID, partner, courseIDs, combine, res, changes); err != nil {
				return err
			}
		}

		if len(changes) == 0 {
			return nil
		}
		changes["source_university_id"] = change{New: sourceID}
		changes["source_enterprise_id"] = change{New: partner}
		changes["source_partner"] = change{New: src.CreatedByEnterpriseName}
		return logCopy(tx, res.UniversityID, changes)
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func createCopy(tx *gorm.DB, src universityModel, blank string, res *models.UniversityCopyResult) error {
	// same name in another country: add the country code, as create does
	var taken int64
	if err := tx.Raw(`SELECT count(*) FROM university
		WHERE deleted_at IS NULL AND COALESCE(created_by_enterprise_id, '') = '' AND slug = ?`, src.Slug).
		Scan(&taken).Error; err != nil {
		return err
	}
	slug := src.Slug
	if taken > 0 {
		slug += "-" + strings.ToLower(src.CountryISO)
	}
	q := `INSERT INTO university SELECT copied.*
		FROM university s
		CROSS JOIN LATERAL jsonb_populate_record(s, ` +
		overrides("university_id", copiedUniversityPrivate, emptyUniversityPrivate) +
		` || jsonb_build_object('created_by_enterprise_name', '', 'slug', CAST(? AS text))` + blank + `) AS copied
		WHERE s.university_id = ? RETURNING university_id`
	if err := tx.Raw(q, slug, src.ID).Scan(&res.UniversityID).Error; err != nil {
		return translate(err)
	}
	res.UniversityCreated = true
	return nil
}

// change is one field in an activity entry.
type change struct {
	Old any `json:"old,omitempty"`
	New any `json:"new,omitempty"`
}

type copyChanges map[string]change

// hasOtherContributors reports whether the Asterconsult record holds data from
// anywhere but this partner: another partner, or a record that no copy created.
func hasOtherContributors(tx *gorm.DB, targetID, partner string) (bool, error) {
	var h struct{ Total, Mine, Created int }
	err := tx.Raw(`SELECT count(*) AS total,
		count(*) FILTER (WHERE changes #>> '{source_enterprise_id,new}' = ?) AS mine,
		count(*) FILTER (WHERE jsonb_exists(changes, 'university_created')) AS created
		FROM directory_log WHERE entity_type = 'university' AND entity_id = ? AND action = 'COPY'`, partner, targetID).
		Scan(&h).Error
	return h.Created == 0 || h.Mine != h.Total, err
}

// jsonRows reads whole rows as decoded JSON objects and locks them.
// table is always a constant from this package.
func jsonRows(tx *gorm.DB, table, where string, args ...any) ([]map[string]any, error) {
	var raw []string
	q := fmt.Sprintf("SELECT to_jsonb(t)::text FROM %s t WHERE %s ORDER BY t.created_at, t.%s_id FOR UPDATE", table, where, table)
	if err := tx.Raw(q, args...).Scan(&raw).Error; err != nil {
		return nil, err
	}
	rows := make([]map[string]any, len(raw))
	for i, r := range raw {
		d := json.NewDecoder(bytes.NewReader([]byte(r)))
		d.UseNumber() // keeps amounts exactly as stored
		if err := d.Decode(&rows[i]); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// patchRow merges the source row into the target row and writes only the columns
// that differ. It returns old and new values per changed column. Private values
// are read from the partner's key and written to Asterconsult's key (""), so
// other enterprises' private data on the record is kept.
func patchRow(tx *gorm.DB, table, id string, src, dst map[string]any, partner string, shared, private []string, combine bool) (copyChanges, error) {
	patch := map[string]any{}
	diff := copyChanges{}
	for _, col := range shared {
		merged := mergeValue(dst[col], src[col], combine)
		if reflect.DeepEqual(merged, dst[col]) {
			continue
		}
		patch[col] = merged
		diff[col] = change{Old: dst[col], New: merged}
	}
	for _, col := range private {
		from, _ := src[col].(map[string]any)
		to, _ := dst[col].(map[string]any)
		merged := mergeValue(to[""], from[partner], combine)
		if reflect.DeepEqual(merged, to[""]) {
			continue
		}
		next := maps.Clone(to)
		if next == nil {
			next = map[string]any{}
		}
		next[""] = merged
		patch[col] = next
		diff[col] = change{Old: to[""], New: merged}
	}
	if len(patch) == 0 {
		return nil, nil
	}
	body, err := json.Marshal(patch)
	if err != nil {
		return nil, err
	}
	// column names come from the fixed lists, never from the request
	cols := slices.Sorted(maps.Keys(patch))
	q := fmt.Sprintf(`UPDATE %[1]s t SET (%[2]s, updated_at, updated_version) =
		(SELECT r.%[3]s, now(), t.updated_version + 1 FROM jsonb_populate_record(t, ?::jsonb) r)
		WHERE t.%[1]s_id = ?`, table, strings.Join(cols, ", "), strings.Join(cols, ", r."))
	return diff, tx.Exec(q, string(body), id).Error
}

func refreshUniversity(tx *gorm.DB, sourceID, partner, targetID string, skipFields []string, combine bool, changes copyChanges) (bool, error) {
	src, err := jsonRows(tx, "university", "university_id = ?", sourceID)
	if err != nil {
		return false, err
	}
	dst, err := jsonRows(tx, "university", "university_id = ?", targetID)
	if err != nil {
		return false, err
	}
	wanted := func(c string) bool { return slices.Contains(skipFields, c) }
	diff, err := patchRow(tx, "university", targetID, src[0], dst[0], partner,
		slices.DeleteFunc(slices.Clone(refreshedUniversityShared), wanted),
		slices.DeleteFunc(slices.Clone(copiedUniversityPrivate), wanted), combine)
	maps.Copy(changes, diff)
	return len(diff) > 0, err
}

// matchCourses pairs each source course with an Asterconsult course: first by
// slug, then by name and level for partners that build slugs differently. A name
// shared by several courses is not guessed at. The result is parallel to src;
// nil means the course is new.
func matchCourses(src, dst []map[string]any) []map[string]any {
	key := func(c map[string]any) string {
		name, _ := c["course_name"].(string)
		level, _ := c["level"].(string)
		return strings.ToLower(strings.Join(strings.Fields(name), " ") + "|" + strings.TrimSpace(level))
	}
	bySlug := make(map[any]map[string]any, len(dst))
	for _, c := range dst {
		bySlug[c["slug"]] = c
	}
	out := make([]map[string]any, len(src))
	claimed := map[any]bool{}
	unmatched := map[string]int{} // source courses per name, after slug matching
	for i, c := range src {
		if t, ok := bySlug[c["slug"]]; ok {
			out[i], claimed[t["course_id"]] = t, true
		} else {
			unmatched[key(c)]++
		}
	}
	byName := map[string][]map[string]any{}
	for _, c := range dst {
		if !claimed[c["course_id"]] {
			byName[key(c)] = append(byName[key(c)], c)
		}
	}
	for i, c := range src {
		if k := key(c); out[i] == nil && unmatched[k] == 1 && len(byName[k]) == 1 {
			out[i] = byName[k][0]
		}
	}
	return out
}

func copyCourses(tx *gorm.DB, sourceID, partner string, courseIDs []string, combine bool, res *models.UniversityCopyResult, changes copyChanges) error {
	src, err := jsonRows(tx, "course", "university_id = ? AND course_id IN ? AND deleted_at IS NULL", sourceID, courseIDs)
	if err != nil {
		return err
	}
	dst, err := jsonRows(tx, "course", "university_id = ? AND deleted_at IS NULL", res.UniversityID)
	if err != nil {
		return err
	}

	insert := `INSERT INTO course SELECT copied.*
		FROM course s
		CROSS JOIN LATERAL jsonb_populate_record(s, ` +
		overrides("course_id", copiedCoursePrivate, emptyCoursePrivate) +
		` || jsonb_build_object(
			'university_id', CAST(@target AS text),
			'course_metadata', s.course_metadata - 'partner' - 'partners'
		)) AS copied
		WHERE s.course_id = @id`

	var added, updated []string
	for i, target := range matchCourses(src, dst) {
		source := src[i]
		name, _ := source["course_name"].(string)
		if target == nil {
			if err := tx.Exec(insert, map[string]any{"target": res.UniversityID, "id": source["course_id"]}).Error; err != nil {
				return mapError(err)
			}
			added = append(added, name)
			continue
		}
		if metadata, ok := source["course_metadata"].(map[string]any); ok {
			delete(metadata, "partner")
			delete(metadata, "partners")
		}
		id, _ := target["course_id"].(string)
		diff, err := patchRow(tx, "course", id, source, target, partner, refreshedCourseShared, copiedCoursePrivate, combine)
		if err != nil {
			return mapError(err)
		}
		if len(diff) == 0 {
			continue
		}
		updated = append(updated, name)
		for field, c := range diff {
			changes[fmt.Sprintf("course %s [%s]: %s", name, id, field)] = c
		}
	}

	if len(added) > 0 {
		changes["courses_added"] = change{New: added}
	}
	if len(updated) > 0 {
		changes["courses_updated"] = change{New: updated}
	}
	res.CoursesCopied = len(added)
	res.CoursesUpdated = len(updated)
	res.CoursesSkipped = len(courseIDs) - len(added) - len(updated)
	return nil
}

// logCopy writes the single activity entry for one copy.
func logCopy(tx *gorm.DB, universityID string, changes copyChanges) error {
	body, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	who := models.ActorFrom(tx.Statement.Context)
	return tx.Exec(`INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
		actor_is_platform, actor_user_name, actor_email, actor_avatar, changes)
		SELECT 'university', university_id, university_id, ?, updated_version, true, nullif(?, ''), nullif(?, ''), nullif(?, ''), ?::jsonb
		FROM university WHERE university_id = ?`,
		actionCopy, who.Name, who.Email, who.Avatar, string(body), universityID).Error
}
