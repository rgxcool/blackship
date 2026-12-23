package persistent

import (
	"context"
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

func (r *UniversityRepository) CopyToAsterconsult(ctx context.Context, sourceID string, courseIDs []string) (*models.UniversityCopyResult, error) {
	res := &models.UniversityCopyResult{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var src universityModel
		if err := tx.Where("university_id = ?", sourceID).Take(&src).Error; err != nil {
			return translate(err)
		}
		if deref(src.CreatedByEnterpriseID) == "" {
			return domainerror.ErrUniversityInvalidInput // already Asterconsult's
		}

		// reuse Asterconsult's record if it already has this university
		if err := tx.Raw(`SELECT university_id FROM university
			WHERE deleted_at IS NULL AND COALESCE(created_by_enterprise_id, '') = '' AND (slug = ? OR match_key = ?)
			ORDER BY (slug = ?) DESC LIMIT 1`, src.Slug, src.MatchKey, src.Slug).Scan(&res.UniversityID).Error; err != nil {
			return err
		}
		if res.UniversityID == "" {
			q := `INSERT INTO university SELECT (jsonb_populate_record(s, ` +
				overrides("university_id", copiedUniversityPrivate, emptyUniversityPrivate) +
				` || jsonb_build_object('created_by_enterprise_name', ''))).* 
				FROM university s WHERE s.university_id = ? RETURNING university_id`
			if err := tx.Raw(q, sourceID).Scan(&res.UniversityID).Error; err != nil {
				return translate(err)
			}
			res.UniversityCreated = true
			if err := gormLog(tx, "university", res.UniversityID, actionCreate, nil, "", true); err != nil {
				return err
			}
		}

		if len(courseIDs) == 0 {
			return nil
		}
		q := `INSERT INTO course SELECT (jsonb_populate_record(s, ` +
			overrides("course_id", copiedCoursePrivate, emptyCoursePrivate) +
			` || jsonb_build_object('university_id', CAST(@target AS text), 'course_metadata', s.course_metadata - 'partner' - 'partners'))).* 
			FROM course s
			WHERE s.university_id = @source AND s.course_id IN @ids AND s.deleted_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM course t WHERE t.university_id = @target AND t.slug = s.slug AND t.deleted_at IS NULL)
			RETURNING course_id`
		var created []string
		if err := tx.Raw(q, map[string]any{"target": res.UniversityID, "source": sourceID, "ids": courseIDs}).
			Scan(&created).Error; err != nil {
			return err
		}
		for _, id := range created {
			if err := gormLog(tx, "course", id, actionCreate, nil, "", true); err != nil {
				return err
			}
		}
		res.CoursesCopied = len(created)
		res.CoursesSkipped = len(courseIDs) - len(created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}
