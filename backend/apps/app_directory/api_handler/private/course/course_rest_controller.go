package privatecourse

import (
	"common"
	"context"
	"encoding/json"
	"io"
	"mime"
	"models"
	nethttp "net/http"
	"reflect"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	port "directory/port/course_port"
	"mapper/rest_mapper"
)

const (
	apiPrefix   = "/api/v1"
	methodQuery = "QUERY"
)

type Controller struct {
	api                 huma.API
	svc                 port.CourseUsecase
	listCoursesSchema   *huma.Schema
	filterOptionsSchema *huma.Schema
}

func (h *Controller) HandleCreateCourse(ctx context.Context, in *common.Request[rest_mapper.CreateCourseBody]) (*common.Response[rest_mapper.CourseResponse], error) {
	c, err := h.svc.Create(ctx, toCreateInput(in.Body, viewer(in.EnterpriseID)))
	if err != nil {
		return nil, err
	}
	return common.OK(rest_mapper.ToCourseResponse(c)), nil
}

func (h *Controller) HandleUpdateCourse(ctx context.Context, in *common.RequestWithIDPath[rest_mapper.UpdateCourseBody]) (*common.Response[rest_mapper.CourseResponse], error) {
	c, err := h.svc.Update(ctx, toUpdateInput(in.Body, viewer(in.EnterpriseID), in.ID))
	if err != nil {
		return nil, err
	}
	return common.OK(rest_mapper.ToCourseResponse(c)), nil
}

func (h *Controller) HandleDeleteCourse(ctx context.Context, in *common.RequestWithIDPathOnly) (*common.Response[common.Empty], error) {
	if err := h.svc.Delete(ctx, viewer(in.EnterpriseID), in.ID); err != nil {
		return nil, err
	}
	return common.OK(common.Empty{}), nil
}

func (h *Controller) HandleGetCourseByID(ctx context.Context, in *rest_mapper.GetCourseByIDRequest) (*common.Response[rest_mapper.CourseDetailResponse], error) {
	c, err := h.svc.Get(ctx, viewer(in.EnterpriseID), in.ID)
	if err != nil {
		return nil, err
	}
	if in.DetailsOfOwner && c.CreatedByEnterpriseID != "" && c.CreatedByEnterpriseID != in.EnterpriseID {
		if owned, err := h.svc.Get(ctx, viewer(c.CreatedByEnterpriseID), in.ID); err == nil {
			c = owned
		}
	}
	return common.OK(rest_mapper.ToCourseDetailResponse(c)), nil
}

func (h *Controller) HandleFilterCourses(w nethttp.ResponseWriter, r *nethttp.Request) {
	ctx := humago.NewContext(nil, r, w)
	data, parsed, ok := readJSONQueryBody(h.api, ctx, r)
	if !ok {
		return
	}
	if errs := validateQueryBody(h.api, h.listCoursesSchema, parsed); len(errs) > 0 {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusUnprocessableEntity, "validation failed", errs...)
		return
	}

	in := common.Request[rest_mapper.ListCoursesBody]{EnterpriseHeader: common.EnterpriseHeader{EnterpriseID: r.Header.Get("X-Enterprise-ID")}}
	if err := json.Unmarshal(data, &in.Body); err != nil {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusBadRequest, "invalid request body", err)
		return
	}
	in.Body.ApplyDefaults()

	res, err := h.svc.Search(r.Context(), viewer(in.EnterpriseID), in.Body.ToFilter())
	if err != nil {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusInternalServerError, "unexpected error occurred", err)
		return
	}
	out := common.OK(rest_mapper.ToListCoursesResponse(res.Items, res.Total, res.Page, res.Limit))
	writeJSON(w, nethttp.StatusOK, out.Body)
}

func (h *Controller) HandleSetCoursePrivate(ctx context.Context, in *rest_mapper.SetPrivateInput) (*common.Response[common.Empty], error) {
	if err := h.svc.SetPrivate(ctx, viewer(in.EnterpriseID), in.ID, in.Field, in.Body.Value); err != nil {
		return nil, err
	}
	return common.OK(common.Empty{}), nil
}

func (h *Controller) HandlePublishCourse(ctx context.Context, in *common.RequestWithIDPathOnly) (*common.Response[rest_mapper.CourseResponse], error) {
	v := viewer(in.EnterpriseID)
	if err := h.svc.Publish(ctx, v, in.ID); err != nil {
		return nil, err
	}
	c, err := h.svc.Get(ctx, v, in.ID)
	if err != nil {
		return nil, err
	}
	return common.OK(rest_mapper.ToCourseResponse(c)), nil
}

func (h *Controller) HandleGetCourseFilterOptions(w nethttp.ResponseWriter, r *nethttp.Request) {
	ctx := humago.NewContext(nil, r, w)
	data, parsed, ok := readJSONQueryBody(h.api, ctx, r)
	if !ok {
		return
	}
	if errs := validateQueryBody(h.api, h.filterOptionsSchema, parsed); len(errs) > 0 {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusUnprocessableEntity, "validation failed", errs...)
		return
	}

	in := common.Request[rest_mapper.GetCourseFilterOptionsBody]{EnterpriseHeader: common.EnterpriseHeader{EnterpriseID: r.Header.Get("X-Enterprise-ID")}}
	if err := json.Unmarshal(data, &in.Body); err != nil {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusBadRequest, "invalid request body", err)
		return
	}

	levels, streams, err := h.svc.FilterOptions(r.Context(), viewer(in.EnterpriseID), in.Body.University)
	if err != nil {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusInternalServerError, "unexpected error occurred", err)
		return
	}
	out := common.OK(rest_mapper.ToCourseFilterOptionsResponse(levels, streams))
	writeJSON(w, nethttp.StatusOK, out.Body)
}

func (h *Controller) HandlePreflight(_ context.Context, _ *rest_mapper.PreflightInput) (*rest_mapper.PreflightOutput, error) {
	return &rest_mapper.PreflightOutput{
		Allow:       "QUERY, OPTIONS",
		AcceptQuery: "application/json",
	}, nil
}

func readJSONQueryBody(api huma.API, ctx huma.Context, r *nethttp.Request) ([]byte, any, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || !strings.EqualFold(mediaType, "application/json") {
		_ = huma.WriteErr(api, ctx, nethttp.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return nil, nil, false
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		_ = huma.WriteErr(api, ctx, nethttp.StatusBadRequest, "could not read request body", err)
		return nil, nil, false
	}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		_ = huma.WriteErr(api, ctx, nethttp.StatusBadRequest, "invalid request body", err)
		return nil, nil, false
	}
	return data, parsed, true
}

func validateQueryBody(api huma.API, schema *huma.Schema, body any) []error {
	pb := huma.NewPathBuffer([]byte{}, 0)
	pb.Push("body")
	res := &huma.ValidateResult{}
	huma.Validate(api.OpenAPI().Components.Schemas, schema, pb, huma.ModeWriteToServer, body, res)
	return res.Errors
}

func writeJSON(w nethttp.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func NewController(api huma.API, uc port.CourseUsecase) *Controller {
	return &Controller{
		api:                 api,
		svc:                 uc,
		listCoursesSchema:   huma.SchemaFromType(api.OpenAPI().Components.Schemas, reflect.TypeOf(rest_mapper.ListCoursesBody{})),
		filterOptionsSchema: huma.SchemaFromType(api.OpenAPI().Components.Schemas, reflect.TypeOf(rest_mapper.GetCourseFilterOptionsBody{})),
	}
}

func toCreateInput(b rest_mapper.CreateCourseBody, viewer models.Viewer) port.CreateInput {
	return port.CreateInput{
		Viewer:             viewer,
		UniversityID:       b.UniversityID,
		Name:               b.Name,
		Code:               b.Code,
		IsOnline:           b.IsOnline,
		Level:              b.Level,
		LevelCode:          b.LevelCode,
		Degree:             b.Degree,
		Stream:             b.Stream,
		Faculty:            b.Faculty,
		FacultyCode:        b.FacultyCode,
		Language:           b.Language,
		Duration:           b.Duration,
		DurationUnit:       b.DurationUnit,
		DurationMonths:     b.DurationMonths,
		CoursePeriod:       b.CoursePeriod,
		Interview:          b.Interview,
		IntakeMonths:       b.IntakeMonths,
		FeeCurrency:        b.FeeCurrency,
		CountryServiceID:   b.CountryServiceID,
		BasicCourseDetails: b.BasicCourseDetails,
		Info:               b.Info,
		Specialization:     b.Specialization,
		CampusLocation:     b.CampusLocation,
		Tags:               b.Tags,
		Pathway:            b.Pathway,
		CourseMetadata:     b.CourseMetadata,
		TuitionFee:         b.TuitionFee,
		Scholarship:        b.Scholarship,
		Private:            b.Private,
	}
}

func toUpdateInput(b rest_mapper.UpdateCourseBody, viewer models.Viewer, id string) port.UpdateInput {
	in := port.UpdateInput{
		Viewer:             viewer,
		ID:                 id,
		Name:               b.Name,
		Code:               b.Code,
		IsOnline:           b.IsOnline,
		Level:              b.Level,
		LevelCode:          b.LevelCode,
		Degree:             b.Degree,
		Stream:             b.Stream,
		Faculty:            b.Faculty,
		FacultyCode:        b.FacultyCode,
		Language:           b.Language,
		Duration:           b.Duration,
		DurationUnit:       b.DurationUnit,
		DurationMonths:     b.DurationMonths,
		CoursePeriod:       b.CoursePeriod,
		Interview:          b.Interview,
		IntakeMonths:       b.IntakeMonths,
		FeeCurrency:        b.FeeCurrency,
		BasicCourseDetails: b.BasicCourseDetails,
		Info:               b.Info,
		Specialization:     b.Specialization,
		CampusLocation:     b.CampusLocation,
		Tags:               b.Tags,
		Pathway:            b.Pathway,
		CourseMetadata:     b.CourseMetadata,
		TuitionFee:         b.TuitionFee,
		Scholarship:        b.Scholarship,
	}
	if b.Status != nil {
		s := models.Status(*b.Status)
		in.Status = &s
	}
	return in
}

// viewer builds the caller's viewer from the enterprise header.
func viewer(enterpriseID string) models.Viewer {
	return models.Viewer{EnterpriseID: enterpriseID}
}
