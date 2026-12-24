package persistent

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

// Name, country, slug, and the fields not listed here are always copied.
var optionalUniversityFields = map[string]struct{}{
	"logo_url": {}, "website": {}, "basic_description": {}, "email": {}, "location": {}, "state": {},
	"education_levels": {}, "campuses": {}, "university_info": {}, "properties": {},
	"requirements": {}, "english_requirements": {}, "financial_requirements": {}, "key_dates": {}, "intakes": {},
}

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

func skipped(fields []string) ([]string, error) {
	for _, field := range fields {
		if _, ok := optionalUniversityFields[field]; !ok {
			return nil, domainerror.ErrUniversityInvalidInput
		}
	}
	return slices.Clone(fields), nil
}

// CopyToAsterconsult copies a partner's university and the chosen courses, or
// updates the Asterconsult copy that already exists. One activity entry
// describes everything that changed; a copy that changes nothing logs nothing.
func (r *UniversityRepository) CopyToAsterconsult(ctx context.Context, sourceID string, courseIDs, skipFields []string) (*models.UniversityCopyResult, error) {
	skippedFields, err := skipped(skipFields)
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

		// Lock every record for this identity in a stable order so concurrent copies
		// from different partners serialize without relying on PostgreSQL advisory SQL.
		var identityRows []universityModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("country_iso = ? AND deleted_at IS NULL AND (slug = ? OR match_key = ?)", src.CountryISO, src.Slug, src.MatchKey).
			Order("university_id").Find(&identityRows).Error; err != nil {
			return err
		}
		foundSource := false
		for _, row := range identityRows {
			if row.ID == sourceID {
				src = row
				foundSource = true
				break
			}
		}
		if !foundSource {
			return domainerror.ErrUniversityNotFound
		}

		// reuse Asterconsult's record if it already has this university
		if err := tx.Model(&universityModel{}).Select("university_id").
			Where("deleted_at IS NULL AND COALESCE(created_by_enterprise_id, '') = '' AND country_iso = ? AND (slug = ? OR match_key = ?)", src.CountryISO, src.Slug, src.MatchKey).
			Order(clause.Expr{SQL: "CASE WHEN slug = ? THEN 0 ELSE 1 END", Vars: []any{src.Slug}}).
			Limit(1).Scan(&res.UniversityID).Error; err != nil {
			return err
		}
		changes := copyChanges{}
		combine := false
		if res.UniversityID == "" {
			if err := createCopy(tx, src, partner, skippedFields, res); err != nil {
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

func createCopy(tx *gorm.DB, src universityModel, partner string, skippedFields []string, res *models.UniversityCopyResult) error {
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
	copy := asterconsultUniversity(src, partner, slug, skippedFields)
	if err := tx.Create(&copy).Error; err != nil {
		return translate(err)
	}
	res.UniversityID = copy.ID
	res.UniversityCreated = true
	return nil
}

func asterconsultUniversity(source universityModel, partner, slug string, skippedFields []string) universityModel {
	copy := source
	copy.ID = ""
	copy.CreatedByEnterpriseID = nil
	copy.CreatedByEnterpriseName = ""
	copy.IsAsterconsult = true
	copy.Slug = slug
	copy.Status = string(models.StatusDraft)
	copy.IsVerified = false
	copy.UpdatedVersion = 1
	copy.CreatedAt = time.Time{}
	copy.UpdatedAt = time.Time{}
	copy.DeletedAt = gorm.DeletedAt{}

	copy.OwnershipType = jsonMap{}
	copy.AgreementType = jsonMap{}
	copy.MarqueeStatus = jsonMap{}
	copy.IsPublishToProviderHub = jsonMap{}
	copy.Indirect = jsonMap{}
	copy.DirectContract = jsonMap{}
	copy.AgreementDetails = jsonMap{}
	copy.MarqueeDetails = jsonMap{}
	copy.Requirements = asterconsultPrivateValue(source.Requirements, partner)
	copy.EnglishRequirements = asterconsultPrivateValue(source.EnglishRequirements, partner)
	copy.FinancialRequirements = asterconsultPrivateValue(source.FinancialRequirements, partner)
	copy.KeyDates = asterconsultPrivateValue(source.KeyDates, partner)
	copy.Resources = jsonMap{}
	copy.CounsellingTerritories = jsonMap{}
	copy.Contacts = jsonMap{}
	copy.Admission = jsonMap{}
	copy.Intakes = asterconsultPrivateValue(source.Intakes, partner)
	copy.Profile = jsonMap{}
	copy.Contract = jsonMap{}
	copy.Documents = jsonMap{}
	for _, field := range skippedFields {
		switch field {
		case "logo_url":
			copy.LogoURL = nil
		case "website":
			copy.Website = nil
		case "basic_description":
			copy.BasicDescription = nil
		case "email":
			copy.Email = nil
		case "location":
			copy.Location = nil
		case "state":
			copy.State = nil
		case "education_levels":
			copy.EducationLevels = pq.StringArray{}
		case "campuses":
			copy.Campuses = jsonCol[[]models.Campus]{V: []models.Campus{}}
		case "university_info":
			copy.UniversityInfo = jsonCol[map[string]any]{V: map[string]any{}}
		case "properties":
			copy.Properties = jsonCol[map[string]any]{V: map[string]any{}}
		case "requirements":
			copy.Requirements = jsonMap{}
		case "english_requirements":
			copy.EnglishRequirements = jsonMap{}
		case "financial_requirements":
			copy.FinancialRequirements = jsonMap{}
		case "key_dates":
			copy.KeyDates = jsonMap{}
		case "intakes":
			copy.Intakes = jsonMap{}
		}
	}
	return copy
}

func asterconsultPrivateValue(source jsonMap, partner string) jsonMap {
	value, ok := source[partner]
	if !ok || len(value) == 0 {
		return jsonMap{}
	}
	return jsonMap{"": value}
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
	var logs []directoryLogModel
	if err := tx.Model(&directoryLogModel{}).Select("changes").
		Where("entity_type = ? AND entity_id = ? AND action = ?", "university", targetID, actionCopy).
		Find(&logs).Error; err != nil {
		return false, err
	}
	mine, created := 0, 0
	for _, entry := range logs {
		var changes map[string]json.RawMessage
		if err := json.Unmarshal(entry.Changes.V, &changes); err != nil {
			continue
		}
		if _, ok := changes["university_created"]; ok {
			created++
		}
		var source struct {
			New string `json:"new"`
		}
		if err := json.Unmarshal(changes["source_enterprise_id"], &source); err == nil && source.New == partner {
			mine++
		}
	}
	return created == 0 || mine != len(logs), nil
}

// jsonRows reads and locks rows through GORM. Table and condition are fixed by
// this package; request values are always bound parameters.
func jsonRows(tx *gorm.DB, table, where string, args ...any) ([]map[string]any, error) {
	idColumn, err := recordIDColumn(table)
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	if err := tx.Table(table).Clauses(clause.Locking{Strength: "UPDATE"}).Where(where, args...).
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
	switch table {
	case "university":
		arrayColumns = []string{"education_levels"}
	case "course":
		arrayColumns = []string{"intake_months"}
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
	dbPatch, err := databaseCopyValues(table, patch)
	if err != nil {
		return nil, err
	}
	idColumn, err := recordIDColumn(table)
	if err != nil {
		return nil, err
	}
	dbPatch["updated_at"] = gorm.Expr("now()")
	dbPatch["updated_version"] = gorm.Expr("updated_version + ?", 1)
	return diff, tx.Table(table).Where(idColumn+" = ?", id).Updates(dbPatch).Error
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

func refreshUniversity(tx *gorm.DB, sourceID, partner, targetID string, skipFields []string, combine bool, changes copyChanges) (bool, error) {
	src, err := jsonRows(tx, "university", "university_id = ?", sourceID)
	if err != nil {
		return false, err
	}
	dst, err := jsonRows(tx, "university", "university_id = ?", targetID)
	if err != nil {
		return false, err
	}
	if len(src) == 0 || len(dst) == 0 {
		return false, gorm.ErrRecordNotFound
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

	var added, updated []string
	for i, target := range matchCourses(src, dst) {
		source := src[i]
		name, _ := source["course_name"].(string)
		if target == nil {
			values, err := copiedCourseValues(source, partner, res.UniversityID)
			if err != nil {
				return err
			}
			if err := tx.Model(&courseRow{}).Create(values).Error; err != nil {
				return mapError(err)
			}
			added = append(added, name)
			continue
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
