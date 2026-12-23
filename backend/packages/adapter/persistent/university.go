package persistent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"common/domainerror"
	"models"
)

type UniversityRepository struct {
	db *gorm.DB
}

func NewUniversityRepository(db *gorm.DB) *UniversityRepository { return &UniversityRepository{db: db} }

// translate turns database errors into domain errors.
func translate(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domainerror.ErrUniversityNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique violation
			switch pgErr.ConstraintName {
			case "university_slug_key":
				return domainerror.ErrUniversitySlugTaken
			case "university_match_key_key":
				return domainerror.ErrUniversityDuplicate
			}
		case "23503": // foreign key violation, e.g. unknown country_iso
			return domainerror.ErrUniversityInvalidInput
		}
	}
	return err
}

func (r *UniversityRepository) Create(ctx context.Context, u *models.University) error {
	m := toModel(u, universityModel{}, u.CreatedByEnterpriseID)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if m.CreatedByEnterpriseName == "" && u.CreatedByEnterpriseID != "" {
			if err := tx.Table("enterprise").Select("name").Where("enterprise_id = ?", u.CreatedByEnterpriseID).
				Scan(&m.CreatedByEnterpriseName).Error; err != nil {
				return err
			}
		}
		// a partner sending a deleted university again undoes the delete: same ID and slug
		if u.CreatedByEnterpriseID != "" {
			var id string
			if err := tx.Raw(`SELECT university_id FROM university WHERE created_by_enterprise_id = ? AND match_key = ?
				AND deleted_at IS NOT NULL ORDER BY deleted_at DESC LIMIT 1`, u.CreatedByEnterpriseID, m.MatchKey).
				Scan(&id).Error; err != nil {
				return err
			}
			if id != "" {
				if err := tx.Exec(`UPDATE course SET deleted_at = NULL, updated_at = now(), updated_version = updated_version + 1
					WHERE university_id = ? AND deleted_at = (SELECT deleted_at FROM university WHERE university_id = ?)`, id, id).Error; err != nil {
					return err
				}
				if err := tx.Exec(`UPDATE university SET deleted_at = NULL, updated_at = now(), updated_version = updated_version + 1
					WHERE university_id = ?`, id).Error; err != nil {
					return translate(err)
				}
				var old universityModel
				if err := tx.Where("university_id = ?", id).Take(&old).Error; err != nil {
					return err
				}
				// Updates skips zero fields, so only what the sync sent is overwritten
				if err := tx.Model(&universityModel{}).Where("university_id = ?", id).
					Updates(resyncChanges(u, old)).Error; err != nil {
					return translate(err)
				}
				m = universityModel{}
				if err := tx.Where("university_id = ?", id).Take(&m).Error; err != nil {
					return err
				}
				return gormLog(tx, "university", id, actionUpdate, nil, u.CreatedByEnterpriseID, false)
			}
		}
		if err := tx.Create(&m).Error; err != nil {
			return translate(err)
		}
		return gormLog(tx, "university", m.ID, actionCreate, nil, u.CreatedByEnterpriseID, false)
	})
	if err != nil {
		return err
	}
	*u = toDomain(m, u.CreatedByEnterpriseID) // now has the DB-generated ID
	return nil
}

func (r *UniversityRepository) GetByID(ctx context.Context, enterpriseID, id string) (*models.University, error) {
	var m universityModel
	err := r.db.WithContext(ctx).
		Where("university_id = ?", id).
		Take(&m).Error
	if err != nil {
		return nil, translate(err)
	}
	u := toDomain(m, enterpriseID)
	if err := r.fillCountryName(ctx, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UniversityRepository) GetBySlug(ctx context.Context, enterpriseID, slug string) (*models.University, error) {
	var m universityModel
	err := r.db.WithContext(ctx).
		Where("slug = ?", slug).
		Order(clause.OrderBy{Expression: clause.Expr{
			SQL:  "CASE COALESCE(created_by_enterprise_id, '') WHEN ? THEN 0 WHEN '' THEN 1 ELSE 2 END, created_at",
			Vars: []any{enterpriseID},
		}}).
		Take(&m).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// not a current slug: try the alias table (old or merged slugs)
		var id string
		if e := r.db.WithContext(ctx).
			Table("university_slug_alias").
			Select("university_id").
			Where("slug = ?", slug).
			Limit(1).
			Scan(&id).Error; e != nil {
			return nil, e
		}
		if id == "" {
			return nil, domainerror.ErrUniversityNotFound
		}
		return r.GetByID(ctx, enterpriseID, id)
	}
	if err != nil {
		return nil, translate(err)
	}
	u := toDomain(m, enterpriseID)
	if err := r.fillCountryName(ctx, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UniversityRepository) List(ctx context.Context, enterpriseID string, f models.UniversityListFilter) ([]models.University, int, error) {
	page, size := f.Page, f.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}

	q := r.db.WithContext(ctx).Model(&universityModel{})

	if f.Search != "" {
		q = q.Where("name ILIKE ?", "%"+f.Search+"%")
	}
	if f.Query != "" {
		like := likePattern(f.Query)
		cond := "name ILIKE @like OR slug ILIKE @like OR country_iso ILIKE @like OR created_by_enterprise_name ILIKE @like" +
			" OR EXISTS (SELECT 1 FROM country co WHERE co.country_iso = university.country_iso AND co.name ILIKE @like)"
		if matchesAsterconsult(f.Query) {
			// only universities that are displayed as "Asterconsult"
			cond += " OR (is_asterconsult AND COALESCE(created_by_enterprise_id, '') = '' AND created_by_enterprise_name = '')"
		}
		q = q.Where("("+cond+")", sql.Named("like", like))
	}
	if f.Partner != "" {
		cond := "created_by_enterprise_name ILIKE ?"
		if matchesAsterconsult(f.Partner) {
			cond += " OR (is_asterconsult AND COALESCE(created_by_enterprise_id, '') = '')"
		}
		q = q.Where("("+cond+")", likePattern(f.Partner))
	}
	if f.CountryISO != "" {
		q = q.Where("country_iso = ?", strings.ToUpper(f.CountryISO))
	}
	if f.EducationLevel != "" {
		q = q.Where("? = ANY(education_levels)", f.EducationLevel)
	}
	if f.State != "" || f.City != "" {
		campus := map[string]string{}
		if f.State != "" {
			campus["state"] = f.State
		}
		if f.City != "" {
			campus["city"] = f.City
		}
		b, _ := json.Marshal([]map[string]string{campus})
		q = q.Where("campuses @> ?::jsonb", string(b))
	}
	if f.IsAsterconsult != nil {
		q = q.Where("is_asterconsult = ?", *f.IsAsterconsult)
	}
	if f.OwnershipType != "" {
		q = q.Where("ownership_type ->> ? = ?", enterpriseID, f.OwnershipType)
	}
	if len(f.OwnerRegistryIDs) > 0 {
		q = q.Where(offeredByEnterprisesSQL, f.OwnerRegistryIDs, f.OwnerRegistryIDs)
	}
	if len(f.ExcludeOwnerRegistryIDs) > 0 {
		q = q.Where("NOT "+offeredByEnterprisesSQL, f.ExcludeOwnerRegistryIDs, f.ExcludeOwnerRegistryIDs)
	}
	if f.Agreement != "" {
		q = q.Where("EXISTS (SELECT 1 FROM jsonb_each_text(agreement_type) a WHERE a.value = ?)", f.Agreement)
	}

	q = q.Session(&gorm.Session{}) // safe to reuse for both count and find

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []universityModel
	if err := q.Order("name ASC").Limit(size).Offset((page - 1) * size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	out := make([]models.University, 0, len(rows))
	isos := make([]string, 0, len(rows))
	for _, m := range rows {
		out = append(out, toDomain(m, enterpriseID))
		isos = append(isos, m.CountryISO)
	}

	// One indexed lookup for the whole page, so clients never need a
	// separate countries call just to display names.
	names, err := r.countryNames(ctx, isos)
	if err != nil {
		return nil, 0, err
	}
	for i := range out {
		out[i].CountryName = names[strings.ToUpper(out[i].CountryISO)]
	}
	return out, int(total), nil
}

// Partners returns the distinct partner names shown in the university list.
func (r *UniversityRepository) Partners(ctx context.Context) ([]string, error) {
	names := []string{}
	if err := r.db.WithContext(ctx).Model(&universityModel{}).
		Where("btrim(created_by_enterprise_name) <> ''").
		Distinct().
		Order("1").
		Pluck("btrim(created_by_enterprise_name)", &names).Error; err != nil {
		return nil, err
	}
	var n int64
	if err := r.db.WithContext(ctx).Model(&universityModel{}).
		Where("is_asterconsult AND COALESCE(created_by_enterprise_id, '') = ''").Limit(1).Count(&n).Error; err != nil {
		return nil, err
	}
	if n > 0 && !slices.Contains(names, "Asterconsult") {
		names = append(names, "Asterconsult")
	}
	return names, nil
}

// countryNames returns country_iso -> display name for the given ISO codes.
func (r *UniversityRepository) countryNames(ctx context.Context, isos []string) (map[string]string, error) {
	names := make(map[string]string, len(isos))
	unique := make([]string, 0, len(isos))
	for _, iso := range isos {
		iso = strings.ToUpper(strings.TrimSpace(iso))
		if iso == "" {
			continue
		}
		if _, seen := names[iso]; !seen {
			names[iso] = ""
			unique = append(unique, iso)
		}
	}
	if len(unique) == 0 {
		return names, nil
	}

	var rows []struct {
		CountryISO string
		Name       string
	}
	if err := r.db.WithContext(ctx).
		Table("country").
		Select("country_iso, name").
		Where("country_iso IN ?", unique).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		names[strings.ToUpper(row.CountryISO)] = row.Name
	}
	return names, nil
}

func (r *UniversityRepository) fillCountryName(ctx context.Context, u *models.University) error {
	names, err := r.countryNames(ctx, []string{u.CountryISO})
	if err != nil {
		return err
	}
	u.CountryName = names[strings.ToUpper(u.CountryISO)]
	return nil
}

func (r *UniversityRepository) Update(ctx context.Context, enterpriseID string, u *models.University) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur universityModel
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("university_id = ?", u.ID).
			Take(&cur).Error
		if err != nil {
			return translate(err)
		}
		old, err := gormSnapshot(tx, "university", u.ID)
		if err != nil {
			return err
		}

		// merge: other enterprises' keys in the private maps stay untouched
		m := toModel(u, cur, enterpriseID)
		if err := tx.Save(&m).Error; err != nil {
			return translate(err)
		}
		if err := gormLog(tx, "university", m.ID, actionUpdate, old, enterpriseID, false); err != nil {
			return err
		}
		*u = toDomain(m, enterpriseID)
		return nil
	})
}

func (r *UniversityRepository) Delete(ctx context.Context, enterpriseID, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		old, err := gormSnapshot(tx, "university", id)
		if err != nil {
			return err
		}
		q := tx.Model(&universityModel{}).Where("university_id = ?", id)
		if models.ActorFrom(ctx).IsAdmin {
			q = q.Where("(is_asterconsult OR created_by_enterprise_id = ?) AND deleted_at IS NULL", enterpriseID)
		} else if enterpriseID == "" {
			q = q.Where("(created_by_enterprise_id IS NULL OR created_by_enterprise_id = '')")
		} else {
			q = q.Where("created_by_enterprise_id = ?", enterpriseID)
		}
		res := q.Updates(map[string]any{
			"deleted_at":      time.Now(),
			"updated_version": gorm.Expr("updated_version + 1"),
		})
		if res.Error != nil {
			return translate(res.Error)
		}
		if res.RowsAffected == 0 {
			return domainerror.ErrUniversityNotFound
		}
		// a deleted university takes its courses with it
		var courseIDs []string
		if err := tx.Raw(`UPDATE course SET deleted_at = (SELECT deleted_at FROM university WHERE university_id = ?), updated_at = now(), updated_version = updated_version + 1
			WHERE university_id = ? AND deleted_at IS NULL RETURNING course_id`, id, id).Scan(&courseIDs).Error; err != nil {
			return err
		}
		for _, courseID := range courseIDs {
			if err := gormLog(tx, "course", courseID, actionDelete, nil, enterpriseID, false); err != nil {
				return err
			}
		}
		return gormLog(tx, "university", id, actionDelete, old, enterpriseID, false)
	})
}

const sameOwnerSQL = "COALESCE(created_by_enterprise_id, '') = ?"

func (r *UniversityRepository) SlugExists(ctx context.Context, ownerID, slug string) (bool, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&universityModel{}).
		Where(sameOwnerSQL, ownerID).Where("slug = ?", slug).Count(&n).Error; err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// old slugs still resolve, so they count as taken too
	if err := r.db.WithContext(ctx).Table("university_slug_alias").
		Where("slug = ? AND university_id IN (SELECT university_id FROM university WHERE "+sameOwnerSQL+")", slug, ownerID).
		Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *UniversityRepository) MatchKeyExists(ctx context.Context, ownerID, matchKey string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&universityModel{}).
		Where(sameOwnerSQL, ownerID).Where("match_key = ?", matchKey).Count(&n).Error
	return n > 0, err
}

const offeredByEnterprisesSQL = `(COALESCE(created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE god_registry_id IN ?), false)
	OR jsonb_exists_any(agreement_details, ARRAY(SELECT enterprise_id FROM enterprise WHERE god_registry_id IN ?)))`
