package courseinteractor

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"common/domainerror"
	port "directory/port/course_port"
	"models"
	applogger "pkg/infrastructure/logger"
)

type Interactor struct {
	repo   port.CourseStore
	logger applogger.Logger
}

func NewInteractor(repo port.CourseStore, logger applogger.Logger) *Interactor {
	if logger == nil {
		logger = applogger.NewNop()
	}
	return &Interactor{repo: repo, logger: logger}
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(name string) string {
	s := nonSlugChars.ReplaceAllString(strings.ToLower(name), "-")
	return strings.Trim(s, "-")
}

func validID(id string) bool    { return id != "" && len(id) <= 16 }
func optionalID(id string) bool { return len(id) <= 16 }

func (s *Interactor) Create(ctx context.Context, in port.CreateInput) (*models.Course, error) {
	// Frontend users / platform create as Asterconsult with no enterprise id.
	isAsterconsult := in.Viewer.IsPlatform || strings.TrimSpace(in.Viewer.EnterpriseID) == ""
	if in.Viewer.EnterpriseID = strings.TrimSpace(in.Viewer.EnterpriseID); isAsterconsult {
		in.Viewer.EnterpriseID = ""
	} else if !validID(in.Viewer.EnterpriseID) {
		return nil, domainerror.ErrCourseInvalid
	}
	if in.UniversityID == "" || strings.TrimSpace(in.Name) == "" {
		return nil, domainerror.ErrCourseInvalid
	}

	slug := slugify(in.Name)
	if slug == "" {
		return nil, domainerror.ErrCourseInvalid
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

	c := &models.Course{
		UniversityID:          in.UniversityID,
		CreatedByEnterpriseID: in.Viewer.EnterpriseID,
		IsAsterconsult:        isAsterconsult,
		Name:                  strings.TrimSpace(in.Name),
		Code:                  in.Code,
		Status:                models.StatusDraft,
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
		StartDate:             in.StartDate,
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
		s.logger.Error("course create failed", "error", err)
		return nil, err
	}
	// version above 1 means a deleted course was restored: apply what the sync sent
	if c.UpdatedVersion > 1 {
		return s.applyResync(ctx, c.ID, in)
	}
	s.logger.Info("course created", "course_id", c.ID)
	return c, nil
}

func (s *Interactor) Get(ctx context.Context, v models.Viewer, id string) (*models.Course, error) {
	if id == "" {
		return nil, domainerror.ErrCourseInvalid
	}
	course, err := s.repo.Get(ctx, v, id)
	if err != nil {
		s.logger.Error("course get failed", "course_id", id, "error", err)
	}
	return course, err
}

func (s *Interactor) Search(ctx context.Context, v models.Viewer, f models.CourseFilter) (*port.ListResult, error) {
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
		s.logger.Error("course search failed", "error", err)
		return nil, err
	}
	return &port.ListResult{Items: items, Total: total, Page: f.Page, Limit: f.Limit}, nil
}

func (s *Interactor) Update(ctx context.Context, in port.UpdateInput) (*models.Course, error) {
	if in.ID == "" {
		return nil, domainerror.ErrCourseInvalid
	}
	if !in.Viewer.IsPlatform && !optionalID(in.Viewer.EnterpriseID) {
		return nil, domainerror.ErrCourseForbidden
	}

	cur, err := s.repo.Get(ctx, in.Viewer, in.ID)
	if err != nil {
		s.logger.Error("course update lookup failed", "course_id", in.ID, "error", err)
		return nil, err
	}

	if !in.Viewer.IsPlatform && cur.CreatedByEnterpriseID != in.Viewer.EnterpriseID {
		return nil, domainerror.ErrCourseForbidden
	}

	isCreator := cur.CreatedByEnterpriseID == in.Viewer.EnterpriseID || in.Viewer.IsPlatform
	touchesShared := in.Name != nil || in.Code != nil || in.IsOnline != nil || in.Level != nil ||
		in.LevelCode != nil || in.Degree != nil || in.Stream != nil || in.Faculty != nil ||
		in.FacultyCode != nil || in.Language != nil || in.Duration != nil || in.DurationUnit != nil ||
		in.DurationMonths != nil || in.CoursePeriod != nil || in.Interview != nil ||
		in.IntakeMonths != nil || in.FeeCurrency != nil || in.Status != nil || in.StartDate != nil
	if touchesShared && !isCreator {
		return nil, domainerror.ErrCourseForbidden
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, domainerror.ErrCourseInvalid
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
	if in.StartDate != nil {
		cur.StartDate = in.StartDate
	}
	if in.Status != nil {
		if *in.Status != models.StatusDraft && *in.Status != models.StatusPublished {
			return nil, domainerror.ErrCourseInvalidStatus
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
		s.logger.Error("course update failed", "course_id", cur.ID, "error", err)
		return nil, err
	}
	s.logger.Info("course updated", "course_id", cur.ID)
	return cur, nil
}

func (s *Interactor) SetPrivate(ctx context.Context, v models.Viewer, id, field string, value json.RawMessage) error {
	if !v.IsPlatform && !validID(v.EnterpriseID) {
		return domainerror.ErrCourseForbidden
	}
	if err := s.repo.SetPrivate(ctx, v, id, field, value); err != nil {
		s.logger.Error("course private field update failed", "course_id", id, "error", err)
		return err
	}
	s.logger.Info("course private field updated", "course_id", id)
	return nil
}

func (s *Interactor) Publish(ctx context.Context, v models.Viewer, id string) error {
	if id == "" {
		return domainerror.ErrCourseInvalid
	}
	if !v.IsPlatform && !validID(v.EnterpriseID) {
		return domainerror.ErrCourseForbidden
	}
	if err := s.repo.Publish(ctx, v, id); err != nil {
		s.logger.Error("course publish failed", "course_id", id, "error", err)
		return err
	}
	s.logger.Info("course published", "course_id", id)
	return nil
}

func (s *Interactor) Delete(ctx context.Context, v models.Viewer, id string) error {
	if id == "" {
		return domainerror.ErrCourseInvalid
	}
	if !v.IsPlatform && !optionalID(v.EnterpriseID) {
		return domainerror.ErrCourseForbidden
	}
	if err := s.repo.SoftDelete(ctx, v, id); err != nil {
		s.logger.Error("course delete failed", "course_id", id, "error", err)
		return err
	}
	s.logger.Info("course deleted", "course_id", id)
	return nil
}

func (s *Interactor) FilterOptions(ctx context.Context, v models.Viewer, university string) ([]string, []string, error) {
	levels, faculties, err := s.repo.FilterOptions(ctx, v, strings.TrimSpace(university))
	if err != nil {
		s.logger.Error("course filter options lookup failed", "error", err)
	}
	return levels, faculties, err
}

// applyResync overwrites only the fields the sync sent. Empty values keep the old ones.
func (s *Interactor) applyResync(ctx context.Context, id string, in port.CreateInput) (*models.Course, error) {
	up := port.UpdateInput{
		Viewer: in.Viewer, ID: id, Duration: in.Duration, DurationMonths: in.DurationMonths, StartDate: in.StartDate,
		BasicCourseDetails: in.BasicCourseDetails, Info: in.Info, Specialization: in.Specialization,
		CampusLocation: in.CampusLocation, Tags: in.Tags, Pathway: in.Pathway, CourseMetadata: in.CourseMetadata,
	}
	for _, f := range []struct {
		value  string
		target **string
	}{
		{in.Name, &up.Name}, {in.Code, &up.Code}, {in.Level, &up.Level}, {in.LevelCode, &up.LevelCode},
		{in.Degree, &up.Degree}, {in.Stream, &up.Stream}, {in.Faculty, &up.Faculty}, {in.FacultyCode, &up.FacultyCode},
		{in.Language, &up.Language}, {in.DurationUnit, &up.DurationUnit}, {in.CoursePeriod, &up.CoursePeriod},
		{in.FeeCurrency, &up.FeeCurrency},
	} {
		if f.value != "" {
			v := f.value
			*f.target = &v
		}
	}
	if in.IsOnline {
		up.IsOnline = &in.IsOnline
	}
	if in.Interview {
		up.Interview = &in.Interview
	}
	if len(in.IntakeMonths) > 0 {
		up.IntakeMonths = &in.IntakeMonths
	}
	if len(in.TuitionFee) > 0 {
		up.TuitionFee = &in.TuitionFee
	}
	if len(in.Scholarship) > 0 {
		up.Scholarship = &in.Scholarship
	}
	if _, err := s.Update(ctx, up); err != nil {
		return nil, err
	}
	for field, value := range in.Private {
		if field == "tuition_fee" || field == "scholarship" || len(value) == 0 {
			continue
		}
		if err := s.SetPrivate(ctx, in.Viewer, id, field, value); err != nil {
			return nil, err
		}
	}
	return s.repo.Get(ctx, in.Viewer, id)
}
