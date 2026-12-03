package app

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"centralize-directory/internal/course/domain"
	"centralize-directory/internal/course/port"
)

type Service struct {
	repo port.Repository
}

func NewService(repo port.Repository) *Service { return &Service{repo: repo} }

// Compile-time check that Service fulfils the port.
var _ port.CourseService = (*Service)(nil)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(name string) string {
	s := nonSlugChars.ReplaceAllString(strings.ToLower(name), "-")
	return strings.Trim(s, "-")
}

func validID(id string) bool { return id != "" && len(id) <= 16 }

func (s *Service) Create(ctx context.Context, in port.CreateInput) (*domain.Course, error) {
	// Validate is_asterconsult / created_by_enterprise_id relationship
	isAsterconsult := in.Viewer.IsPlatform
	if isAsterconsult {
		// Platform users (Asterconsult) must not have enterprise ID
		if in.Viewer.EnterpriseID != "" {
			return nil, domain.ErrForbidden
		}
	} else {
		// Enterprise users must have valid enterprise ID
		if !validID(in.Viewer.EnterpriseID) {
			return nil, domain.ErrInvalid
		}
	}
	if in.UniversityID == "" || strings.TrimSpace(in.Name) == "" {
		return nil, domain.ErrInvalid
	}

	slug := slugify(in.Name)
	if slug == "" {
		return nil, domain.ErrInvalid
	}

	// Include tuition_fee and scholarship in private fields if provided
	private := in.Private
	if private == nil {
		private = make(map[string]json.RawMessage)
	}
	if len(in.TuitionFee) > 0 {
		private["tuition_fee"] = in.TuitionFee
	}
	if len(in.Scholarship) > 0 {
		private["scholarship"] = in.Scholarship
	}

	c := &domain.Course{
		UniversityID:          in.UniversityID,
		CreatedByEnterpriseID: in.Viewer.EnterpriseID,
		IsAsterconsult:        isAsterconsult,
		Name:                  strings.TrimSpace(in.Name),
		Code:                  in.Code,
		Status:                domain.StatusDraft,
		IsOnline:              in.IsOnline,
		Level:                 in.Level,
		LevelCode:             in.LevelCode,
		Degree:                in.Degree,
		Stream:                in.Stream,
		Faculty:               in.Faculty,
		FacultyCode:           in.FacultyCode,
		Language:              in.Language,
		Duration:              in.Duration,
		DurationUnit:          in.DurationUnit,
		DurationMonths:        in.DurationMonths,
		CoursePeriod:          in.CoursePeriod,
		InterviewRequired:     in.Interview,
		IntakeMonths:          in.IntakeMonths,
		FeeCurrency:           in.FeeCurrency,
		CountryServiceID:      in.CountryServiceID,
		BasicCourseDetails:    in.BasicCourseDetails,
		Info:                  in.Info,
		Specialization:        in.Specialization,
		CampusLocation:        in.CampusLocation,
		Tags:                  in.Tags,
		Pathway:               in.Pathway,
		CourseMetadata:        in.CourseMetadata,
		TuitionFee:            in.TuitionFee,
		Scholarship:           in.Scholarship,
	}

	if err := s.repo.Insert(ctx, c, slug, private); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Get(ctx context.Context, v domain.Viewer, id string) (*domain.Course, error) {
	if id == "" {
		return nil, domain.ErrInvalid
	}
	return s.repo.Get(ctx, v, id)
}

func (s *Service) Search(ctx context.Context, v domain.Viewer, f domain.Filter) (*port.ListResult, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 20
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	f.Query = strings.TrimSpace(f.Query)

	items, total, err := s.repo.Search(ctx, v, f)
	if err != nil {
		return nil, err
	}
	return &port.ListResult{Items: items, Total: total, Page: f.Page, Limit: f.Limit}, nil
}

func (s *Service) Update(ctx context.Context, in port.UpdateInput) (*domain.Course, error) {
	if in.ID == "" {
		return nil, domain.ErrInvalid
	}

	cur, err := s.repo.Get(ctx, in.Viewer, in.ID)
	if err != nil {
		return nil, err
	}

	// Validate is_asterconsult / created_by_enterprise_id relationship is maintained
	if cur.IsAsterconsult != in.Viewer.IsPlatform {
		return nil, domain.ErrForbidden
	}

	isCreator := cur.CreatedByEnterpriseID == in.Viewer.EnterpriseID || in.Viewer.IsPlatform
	touchesShared := in.Name != nil || in.Code != nil || in.IsOnline != nil || in.Level != nil ||
		in.LevelCode != nil || in.Degree != nil || in.Stream != nil || in.Faculty != nil ||
		in.FacultyCode != nil || in.Language != nil || in.Duration != nil || in.DurationUnit != nil ||
		in.DurationMonths != nil || in.CoursePeriod != nil || in.Interview != nil ||
		in.IntakeMonths != nil || in.FeeCurrency != nil || in.Status != nil
	if touchesShared && !isCreator {
		return nil, domain.ErrForbidden
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, domain.ErrInvalid
		}
		cur.Name = name
	}
	if in.Code != nil {
		cur.Code = *in.Code
	}
	if in.IsOnline != nil {
		cur.IsOnline = *in.IsOnline
	}
	if in.Level != nil {
		cur.Level = *in.Level
	}
	if in.LevelCode != nil {
		cur.LevelCode = *in.LevelCode
	}
	if in.Degree != nil {
		cur.Degree = *in.Degree
	}
	if in.Stream != nil {
		cur.Stream = *in.Stream
	}
	if in.Faculty != nil {
		cur.Faculty = *in.Faculty
	}
	if in.FacultyCode != nil {
		cur.FacultyCode = *in.FacultyCode
	}
	if in.Language != nil {
		cur.Language = *in.Language
	}
	if in.Duration != nil {
		cur.Duration = in.Duration
	}
	if in.DurationUnit != nil {
		cur.DurationUnit = *in.DurationUnit
	}
	if in.DurationMonths != nil {
		cur.DurationMonths = in.DurationMonths
	}
	if in.CoursePeriod != nil {
		cur.CoursePeriod = *in.CoursePeriod
	}
	if in.Interview != nil {
		cur.InterviewRequired = *in.Interview
	}
	if in.IntakeMonths != nil {
		cur.IntakeMonths = *in.IntakeMonths
	}
	if in.FeeCurrency != nil {
		cur.FeeCurrency = *in.FeeCurrency
	}
	if in.Status != nil {
		if *in.Status != domain.StatusDraft && *in.Status != domain.StatusPublished {
			return nil, domain.ErrInvalidStatus
		}
		cur.Status = *in.Status
	}
	if in.BasicCourseDetails != nil {
		cur.BasicCourseDetails = in.BasicCourseDetails
	}
	if in.Info != nil {
		cur.Info = in.Info
	}
	if in.Specialization != nil {
		cur.Specialization = in.Specialization
	}
	if in.CampusLocation != nil {
		cur.CampusLocation = in.CampusLocation
	}
	if in.Tags != nil {
		cur.Tags = in.Tags
	}
	if in.Pathway != nil {
		cur.Pathway = in.Pathway
	}
	if in.CourseMetadata != nil {
		cur.CourseMetadata = in.CourseMetadata
	}
	if in.TuitionFee != nil {
		cur.TuitionFee = *in.TuitionFee
	}
	if in.Scholarship != nil {
		cur.Scholarship = *in.Scholarship
	}

	if err := s.repo.Update(ctx, in.Viewer, cur); err != nil {
		return nil, err
	}
	return cur, nil
}

func (s *Service) SetPrivate(ctx context.Context, v domain.Viewer, id, field string, value json.RawMessage) error {
	return s.repo.SetPrivate(ctx, v, id, field, value)
}

func (s *Service) Publish(ctx context.Context, v domain.Viewer, id string) error {
	if id == "" {
		return domain.ErrInvalid
	}
	return s.repo.Publish(ctx, v, id)
}

func (s *Service) Delete(ctx context.Context, v domain.Viewer, id string) error {
	if id == "" {
		return domain.ErrInvalid
	}
	return s.repo.SoftDelete(ctx, v, id)
}

func (s *Service) FilterOptions(ctx context.Context, v domain.Viewer, university string) ([]string, []string, error) {
	return s.repo.FilterOptions(ctx, v, strings.TrimSpace(university))
}


