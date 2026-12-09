package persistent

import (
	"context"
	"encoding/json"
	"errors"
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

func directoryVisible(db *gorm.DB) *gorm.DB { return db }

// writableBy: published rows can be updated by an enterprise; drafts only by their creator.
func writableBy(enterpriseID string) func(*gorm.DB) *gorm.DB {
	if enterpriseID == "" {
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", string(models.StatusPublished))
		}
	}

	return func(db *gorm.DB) *gorm.DB {
		return db.Where("(status = ? OR created_by_enterprise_id = ?)",
			string(models.StatusPublished), enterpriseID)
	}
}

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
		Scopes(directoryVisible).
		Where("university_id = ?", id).
		Take(&m).Error
	if err != nil {
		return nil, translate(err)
	}
	u := toDirectoryDomain(m, enterpriseID)
	return &u, nil
}

func (r *UniversityRepository) GetBySlug(ctx context.Context, enterpriseID, slug string) (*models.University, error) {
	var m universityModel
	query := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&universityModel{}).Scopes(directoryVisible).Where("slug = ?", slug)
	}
	var err error
	if enterpriseID != "" {
		err = query().Where("created_by_enterprise_id = ?", enterpriseID).Take(&m).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = query().Order("created_by_enterprise_id ASC NULLS FIRST").Take(&m).Error
		}
	} else {
		err = query().Order("created_by_enterprise_id ASC NULLS FIRST").Take(&m).Error
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// not a current slug: try the alias table (old or merged slugs)
		var id string
		aliasQuery := r.db.WithContext(ctx).
			Table("university_slug_alias AS alias").
			Select("alias.university_id").
			Where("alias.slug = ?", slug)
		if enterpriseID != "" {
			aliasQuery = aliasQuery.Order(clause.Expr{
				SQL:  "CASE WHEN alias.created_by_enterprise_id = ? THEN 0 ELSE 1 END",
				Vars: []any{enterpriseID},
			})
		}
		aliasQuery = aliasQuery.Order("alias.created_by_enterprise_id ASC NULLS FIRST").Order("alias.university_id ASC")
		if e := aliasQuery.Limit(1).Scan(&id).Error; e != nil {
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
	u := toDirectoryDomain(m, enterpriseID)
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

	q := r.db.WithContext(ctx).Model(&universityModel{}).Scopes(directoryVisible)

	if f.Search != "" {
		q = q.Where("name ILIKE ?", "%"+f.Search+"%")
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
		if enterpriseID == "" {
			q = q.Where("EXISTS (SELECT 1 FROM jsonb_each_text(ownership_type) AS details(key, value) WHERE details.value = ?)", f.OwnershipType)
		} else {
			q = q.Where("ownership_type ->> ? = ?", enterpriseID, f.OwnershipType)
		}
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
	for _, m := range rows {
		out = append(out, toDirectoryDomain(m, enterpriseID))
	}
	return out, int(total), nil
}

func (r *UniversityRepository) Update(ctx context.Context, enterpriseID string, u *models.University) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur universityModel
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Scopes(writableBy(enterpriseID)).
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
		res := tx.Model(&universityModel{}).
			Where("university_id = ? AND created_by_enterprise_id = ?", id, enterpriseID).
			Updates(map[string]any{
				"deleted_at":      time.Now(),
				"updated_version": gorm.Expr("updated_version + 1"),
			})
		if res.Error != nil {
			return translate(res.Error)
		}
		if res.RowsAffected == 0 {
			return domainerror.ErrUniversityNotFound
		}
		return gormLog(tx, "university", id, actionDelete, old, enterpriseID, false)
	})
}

func (r *UniversityRepository) SlugExists(ctx context.Context, enterpriseID, slug string) (bool, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&universityModel{}).
		Where("slug = ? AND created_by_enterprise_id = ?", slug, enterpriseID).Count(&n).Error; err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// old slugs still resolve, so they count as taken too
	if err := r.db.WithContext(ctx).Table("university_slug_alias").
		Where("slug = ? AND created_by_enterprise_id = ?", slug, enterpriseID).Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *UniversityRepository) MatchKeyExists(ctx context.Context, enterpriseID, matchKey string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&universityModel{}).
		Where("match_key = ? AND created_by_enterprise_id = ?", matchKey, enterpriseID).Count(&n).Error
	return n > 0, err
}
