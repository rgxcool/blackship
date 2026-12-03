package app

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"centralize-directory/internal/university/domain"
	"centralize-directory/internal/university/port"
)

type Service struct {
	repo port.UniversityRepository
}

func NewService(repo port.UniversityRepository) *Service {
	return &Service{repo: repo}
}

// Compile-time check that Service fulfils the port.
var _ port.UniversityService = (*Service)(nil)

// ---------- helpers ----------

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
func (s *Service) uniqueSlug(ctx context.Context, name, countryISO string) (string, error) {
	base := slugify(name)
	if base == "" {
		return "", domain.ErrInvalidInput
	}
	cc := strings.ToLower(countryISO)

	candidates := []string{base, base + "-" + cc}
	for i := 2; i <= 9; i++ {
		candidates = append(candidates, fmt.Sprintf("%s-%s-%d", base, cc, i))
	}

	for _, c := range candidates {
		taken, err := s.repo.SlugExists(ctx, c)
		if err != nil {
			return "", err
		}
		if !taken {
			return c, nil
		}
	}
	return "", domain.ErrSlugTaken
}

// ---------- create ----------

func (s *Service) Create(ctx context.Context, in port.CreateInput) (*domain.University, error) {
	if !validID(in.EnterpriseID) {
		return nil, domain.ErrInvalidInput
	}

	// New validates the basics and builds the match fields.
	u, err := domain.New(in.Name, in.CountryISO, in.EnterpriseID)
	if err != nil {
		return nil, err
	}

	exists, err := s.repo.MatchKeyExists(ctx, u.MatchKey)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDuplicateUniversity
	}

	slug, err := s.uniqueSlug(ctx, u.Name, u.CountryISO)
	if err != nil {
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
		return nil, err
	}
	return u, nil
}

// ---------- read ----------

func (s *Service) Get(ctx context.Context, enterpriseID, id string) (*domain.University, error) {
	if !validReadID(enterpriseID) || id == "" {
		return nil, domain.ErrInvalidInput
	}
	return s.repo.GetByID(ctx, enterpriseID, id)
}

func (s *Service) GetBySlug(ctx context.Context, enterpriseID, slug string) (*domain.University, error) {
	if !validReadID(enterpriseID) || slug == "" {
		return nil, domain.ErrInvalidInput
	}
	return s.repo.GetBySlug(ctx, enterpriseID, strings.ToLower(slug))
}

func (s *Service) List(ctx context.Context, enterpriseID string, f port.ListFilter) (*port.ListResult, error) {
	if !validReadID(enterpriseID) {
		return nil, domain.ErrInvalidInput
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

	items, total, err := s.repo.List(ctx, enterpriseID, f)
	if err != nil {
		return nil, err
	}
	return &port.ListResult{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

// ---------- update ----------

func (s *Service) Update(ctx context.Context, in port.UpdateInput) (*domain.University, error) {
	if !validID(in.EnterpriseID) || in.ID == "" {
		return nil, domain.ErrInvalidInput
	}

	// Load what this caller can see (published, or their own draft).
	u, err := s.repo.GetByID(ctx, in.EnterpriseID, in.ID)
	if err != nil {
		return nil, err
	}

	// Shared fields and status belong to the creator; Details belong to everyone.
	isCreator := u.CreatedByEnterpriseID == in.EnterpriseID
	touchesShared := in.Name != nil || in.LogoURL != nil || in.Website != nil ||
		in.BasicDescription != nil || in.Email != nil || in.Location != nil ||
		in.State != nil || in.EducationLevels != nil || in.Campuses != nil ||
		in.Status != nil || in.CreatedByEnterpriseName != nil
	if touchesShared && !isCreator {
		return nil, domain.ErrForbidden
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, domain.ErrInvalidInput
		}
		newKey := domain.BuildMatchKey(domain.CurrentMatchVersion, name, u.CountryISO)
		if newKey != u.MatchKey {
			exists, err := s.repo.MatchKeyExists(ctx, newKey)
			if err != nil {
				return nil, err
			}
			if exists {
				return nil, domain.ErrDuplicateUniversity
			}
		}
		u.Name = name
		u.MatchVersion = domain.CurrentMatchVersion
		u.MatchText = domain.NormalizeName(name)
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
			return nil, domain.ErrInvalidStatus
		}
		u.Status = *in.Status
	}
	if in.Details != nil {
		u.Details = *in.Details
	}

	if err := s.repo.Update(ctx, in.EnterpriseID, u); err != nil {
		return nil, err
	}
	return u, nil
}

// ---------- delete ----------

func (s *Service) Delete(ctx context.Context, enterpriseID, id string) error {
	if !validID(enterpriseID) || id == "" {
		return domain.ErrInvalidInput
	}
	return s.repo.Delete(ctx, enterpriseID, id)
}
