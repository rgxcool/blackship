package universityinteractor

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"common/domainerror"
	port "directory/port/university_port"
	"models"
	applogger "pkg/infrastructure/logger"
)

type Interactor struct {
	repo   port.UniversityStore
	logger applogger.Logger
}

func NewInteractor(repo port.UniversityStore, logger applogger.Logger) *Interactor {
	if logger == nil {
		logger = applogger.NewNop()
	}
	return &Interactor{repo: repo, logger: logger}
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// slugify: "University of Melbourne" -> "university-of-melbourne"
func slugify(name string) string {
	s := nonSlugChars.ReplaceAllString(strings.ToLower(name), "-")
	return strings.Trim(s, "-")
}

// validID checks an enterprise ID is present and fits varchar(16).
func validID(id string) bool {
	return id != "" && len(id) <= 16
}

func validReadID(id string) bool {
	return len(id) <= 16
}

// uniqueSlug tries: name, name-country, name-country-2 ... name-country-9.
func (s *Interactor) uniqueSlug(ctx context.Context, ownerID, name, countryISO string) (string, error) {
	base := slugify(name)
	if base == "" {
		return "", domainerror.ErrUniversityInvalidInput
	}
	cc := strings.ToLower(countryISO)

	candidates := []string{base, base + "-" + cc}
	for i := 2; i <= 9; i++ {
		candidates = append(candidates, fmt.Sprintf("%s-%s-%d", base, cc, i))
	}

	for _, c := range candidates {
		taken, err := s.repo.SlugExists(ctx, ownerID, c)
		if err != nil {
			return "", err
		}
		if !taken {
			return c, nil
		}
	}
	return "", domainerror.ErrUniversitySlugTaken
}

func (s *Interactor) Create(ctx context.Context, in port.CreateInput) (*models.University, error) {
	if !in.IsPlatform && !validID(in.EnterpriseID) {
		return nil, domainerror.ErrUniversityInvalidInput
	}

	// New validates the basics and builds the match fields.
	u, err := models.NewUniversity(in.Name, in.CountryISO, in.EnterpriseID)
	if err != nil {
		return nil, err
	}

	exists, err := s.repo.MatchKeyExists(ctx, u.CreatedByEnterpriseID, u.MatchKey)
	if err != nil {
		s.logger.Error("university create duplicate check failed", "error", err)
		return nil, err
	}
	if exists {
		return nil, domainerror.ErrUniversityDuplicate
	}

	slug, err := s.uniqueSlug(ctx, u.CreatedByEnterpriseID, u.Name, u.CountryISO)
	if err != nil {
		s.logger.Error("university create slug allocation failed", "error", err)
		return nil, err
	}
	u.Slug = slug
	u.CreatedByEnterpriseName = strings.TrimSpace(in.CreatedByEnterpriseName)

	u.LogoURL = in.LogoURL
	u.Website = in.Website
	u.BasicDescription = in.BasicDescription
	u.Email = in.Email
	u.Location = in.Location
	u.State = in.State
	u.EducationLevels = in.EducationLevels
	u.Campuses = in.Campuses
	u.Details = in.Details

	if err := s.repo.Create(ctx, u); err != nil {
		s.logger.Error("university create failed", "error", err)
		return nil, err
	}
	s.logger.Info("university created", "university_id", u.ID, "slug", u.Slug)
	// version above 1 means a deleted record was restored: apply what the sync sent
	if u.UpdatedVersion > 1 {
		return s.applyResync(ctx, u, in)
	}
	return u, nil
}

func (s *Interactor) Get(ctx context.Context, enterpriseID, id string) (*models.University, error) {
	if !validReadID(enterpriseID) || id == "" {
		return nil, domainerror.ErrUniversityInvalidInput
	}
	university, err := s.repo.GetByID(ctx, enterpriseID, id)
	if err != nil {
		s.logger.Error("university get failed", "university_id", id, "error", err)
	}
	return university, err
}

func (s *Interactor) GetBySlug(ctx context.Context, enterpriseID, slug string) (*models.University, error) {
	if !validReadID(enterpriseID) || slug == "" {
		return nil, domainerror.ErrUniversityInvalidInput
	}
	university, err := s.repo.GetBySlug(ctx, enterpriseID, strings.ToLower(slug))
	if err != nil {
		s.logger.Error("university slug lookup failed", "error", err)
	}
	return university, err
}

func (s *Interactor) List(ctx context.Context, enterpriseID string, f port.ListFilter) (*port.ListResult, error) {
	if !validReadID(enterpriseID) {
		return nil, domainerror.ErrUniversityInvalidInput
	}

	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	f.Search = strings.TrimSpace(f.Search)
	f.Query = strings.TrimSpace(f.Query)
	f.Partner = strings.TrimSpace(f.Partner)

	items, total, err := s.repo.List(ctx, enterpriseID, f)
	if err != nil {
		s.logger.Error("university list failed", "error", err)
		return nil, err
	}
	return &port.ListResult{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *Interactor) Partners(ctx context.Context) ([]string, error) {
	names, err := s.repo.Partners(ctx)
	if err != nil {
		s.logger.Error("university partner list failed", "error", err)
		return nil, err
	}
	return names, nil
}

func (s *Interactor) Update(ctx context.Context, in port.UpdateInput) (*models.University, error) {
	allowedID := validID(in.EnterpriseID) || (models.ActorFrom(ctx).IsAdmin && validReadID(in.EnterpriseID))
	if !allowedID || in.ID == "" {
		return nil, domainerror.ErrUniversityInvalidInput
	}

	// Load the university (drafts are visible to every caller).
	u, err := s.repo.GetByID(ctx, in.EnterpriseID, in.ID)
	if err != nil {
		s.logger.Error("university update lookup failed", "university_id", in.ID, "error", err)
		return nil, err
	}

	// Shared fields and status belong to the creator; Details belong to everyone.
	isCreator := u.CreatedByEnterpriseID == in.EnterpriseID ||
		(u.IsAsterconsult && models.ActorFrom(ctx).IsAdmin)
	touchesShared := in.Name != nil || in.LogoURL != nil || in.Website != nil ||
		in.BasicDescription != nil || in.Email != nil || in.Location != nil ||
		in.State != nil || in.EducationLevels != nil || in.Campuses != nil ||
		in.Status != nil || in.CreatedByEnterpriseName != nil
	if touchesShared && !isCreator {
		return nil, domainerror.ErrUniversityForbidden
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, domainerror.ErrUniversityInvalidInput
		}
		newKey := models.BuildMatchKey(models.CurrentMatchVersion, name, u.CountryISO)
		if newKey != u.MatchKey {
			exists, err := s.repo.MatchKeyExists(ctx, u.CreatedByEnterpriseID, newKey)
			if err != nil {
				s.logger.Error("university update duplicate check failed", "university_id", in.ID, "error", err)
				return nil, err
			}
			if exists {
				return nil, domainerror.ErrUniversityDuplicate
			}
		}
		u.Name = name
		u.MatchVersion = models.CurrentMatchVersion
		u.MatchText = models.NormalizeName(name)
		u.MatchKey = newKey
		// the slug is never changed on rename
	}
	if in.CreatedByEnterpriseName != nil {
		u.CreatedByEnterpriseName = strings.TrimSpace(*in.CreatedByEnterpriseName)
	}

	if in.LogoURL != nil {
		u.LogoURL = *in.LogoURL
	}
	if in.Website != nil {
		u.Website = *in.Website
	}
	if in.BasicDescription != nil {
		u.BasicDescription = *in.BasicDescription
	}
	if in.Email != nil {
		u.Email = *in.Email
	}
	if in.Location != nil {
		u.Location = *in.Location
	}
	if in.State != nil {
		u.State = *in.State
	}
	if in.EducationLevels != nil {
		u.EducationLevels = *in.EducationLevels
	}
	if in.Campuses != nil {
		u.Campuses = *in.Campuses
	}
	if in.Status != nil {
		if !in.Status.IsValid() {
			return nil, domainerror.ErrUniversityInvalidStatus
		}
		u.Status = *in.Status
	}
	if in.Details != nil {
		u.Details = *in.Details
	}

	if err := s.repo.Update(ctx, in.EnterpriseID, u); err != nil {
		s.logger.Error("university update failed", "university_id", u.ID, "error", err)
		return nil, err
	}
	s.logger.Info("university updated", "university_id", u.ID)
	return u, nil
}

func (s *Interactor) Delete(ctx context.Context, enterpriseID, id string) error {
	// Platform users may delete without an enterprise ID.
	allowed := validID(enterpriseID) || (models.ActorFrom(ctx).IsAdmin && validReadID(enterpriseID))
	if !allowed || id == "" {
		return domainerror.ErrUniversityInvalidInput
	}
	if err := s.repo.Delete(ctx, enterpriseID, id); err != nil {
		s.logger.Error("university delete failed", "university_id", id, "error", err)
		return err
	}
	s.logger.Info("university deleted", "university_id", id)
	return nil
}

// CopyToAsterconsult is for platform admins only.
func (s *Interactor) CopyToAsterconsult(ctx context.Context, sourceID string, courseIDs, skipFields []string) (*models.UniversityCopyResult, error) {
	if !models.ActorFrom(ctx).IsAdmin {
		return nil, domainerror.ErrUniversityForbidden
	}
	if sourceID == "" {
		return nil, domainerror.ErrUniversityInvalidInput
	}
	res, err := s.repo.CopyToAsterconsult(ctx, sourceID, courseIDs, skipFields)
	if err != nil {
		s.logger.Error("university copy failed", "university_id", sourceID, "error", err)
		return nil, err
	}
	return res, nil
}

// applyResync overwrites only the fields the sync sent. Empty values keep the old ones.
func (s *Interactor) applyResync(ctx context.Context, u *models.University, in port.CreateInput) (*models.University, error) {
	up := port.UpdateInput{EnterpriseID: u.CreatedByEnterpriseID, ID: u.ID}
	for _, f := range []struct {
		value  string
		target **string
	}{
		{in.LogoURL, &up.LogoURL}, {in.Website, &up.Website}, {in.BasicDescription, &up.BasicDescription},
		{in.Email, &up.Email}, {in.Location, &up.Location}, {in.State, &up.State},
	} {
		if f.value != "" {
			v := f.value
			*f.target = &v
		}
	}
	if len(in.EducationLevels) > 0 {
		up.EducationLevels = &in.EducationLevels
	}
	if len(in.Campuses) > 0 {
		up.Campuses = &in.Campuses
	}
	details := u.Details
	sent, merged := reflect.ValueOf(in.Details), reflect.ValueOf(&details).Elem()
	for i := 0; i < sent.NumField(); i++ {
		if !sent.Field(i).IsZero() {
			merged.Field(i).Set(sent.Field(i))
		}
	}
	up.Details = &details
	return s.Update(ctx, up)
}
