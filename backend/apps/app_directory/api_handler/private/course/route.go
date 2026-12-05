package privatecourse

import (
	"centralize-directory/packages/common"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	nethttp "net/http"
	"reflect"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	domain "centralize-directory/apps/app_directory/domain/course"
	port "centralize-directory/apps/app_directory/port/course_port"
)

const (
	apiPrefix   = "/api/v1"
	methodQuery = "QUERY"
)

type handler struct {
	api                 huma.API
	svc                 port.CourseUsecase
	listCoursesSchema   *huma.Schema
	filterOptionsSchema *huma.Schema
}

// RegisterRoutes attaches the course endpoints to a Huma API and the shared
// mux. The service and mux may be passed in either order.
func RegisterRoutes(api huma.API, deps ...any) {
	h := &handler{
		api:                 api,
		listCoursesSchema:   huma.SchemaFromType(api.OpenAPI().Components.Schemas, reflect.TypeOf(ListCoursesBody{})),
		filterOptionsSchema: huma.SchemaFromType(api.OpenAPI().Components.Schemas, reflect.TypeOf(GetCourseFilterOptionsBody{})),
	}
	var mux *nethttp.ServeMux
	for _, dep := range deps {
		switch v := dep.(type) {
		case port.CourseUsecase:
			h.svc = v
		case *nethttp.ServeMux:
			mux = v
		}
	}
	tags := []string{"Course"}

	huma.Register(api, huma.Operation{
		OperationID:   "createCourse",
		Method:        nethttp.MethodPost,
		Path:          "/create-course",
		Summary:       "Create a course",
		Tags:          tags,
		DefaultStatus: nethttp.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "updateCourse",
		Method:      nethttp.MethodPost,
		Path:        "/update-course/{id}",
		Summary:     "Update a course",
		Tags:        tags,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "deleteCourseById",
		Method:        nethttp.MethodPost,
		Path:          "/delete-course-by-id/{id}",
		Summary:       "Delete a course by id (soft delete, creator only)",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.delete)

	huma.Register(api, huma.Operation{
		OperationID: "getCourseById",
		Method:      nethttp.MethodGet,
		Path:        "/get-course-by-id/{id}",
		Summary:     "Get a course by id",
		Tags:        tags,
	}, h.getByID)

	huma.Register(api, huma.Operation{
		OperationID:   "setCoursePrivate",
		Method:        nethttp.MethodPost,
		Path:          "/set-course-private/{id}/{field}",
		Summary:       "Set one of your company's private fields on a course",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.setPrivate)

	huma.Register(api, huma.Operation{
		OperationID: "publishCourse",
		Method:      nethttp.MethodPost,
		Path:        "/publish-course/{id}",
		Summary:     "Publish a course",
		Tags:        tags,
	}, h.publish)

	huma.Register(api, huma.Operation{
		OperationID:   "filterCoursesPreflight",
		Method:        nethttp.MethodOptions,
		Path:          "/filter-courses",
		Summary:       "Preflight for filtering courses via QUERY",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.preflight)

	huma.Register(api, huma.Operation{
		OperationID:   "getCourseFilterOptionsPreflight",
		Method:        nethttp.MethodOptions,
		Path:          "/get-course-filter-options",
		Summary:       "Preflight for course filter options via QUERY",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.preflight)

	// Huma panics on Method: "QUERY", so the data routes go directly on mux.
	if mux != nil {
		mux.HandleFunc(methodQuery+" "+apiPrefix+"/filter-courses", h.filterQuery)
		mux.HandleFunc(methodQuery+" "+apiPrefix+"/get-course-filter-options", h.filterOptionsQuery)
	}
}

// ---------- handlers ----------

func (h *handler) create(ctx context.Context, in *common.Request[CreateCourseBody]) (*common.Response[CourseResponse], error) {
	c, err := h.svc.Create(ctx, in.Body.toInput(viewer(in.EnterpriseID)))
	if err != nil {
		return nil, toHumaError(err)
	}
	return &common.Response[CourseResponse]{Body: toResponse(c)}, nil
}

func (h *handler) update(ctx context.Context, in *common.RequestWithIDPath[UpdateCourseBody]) (*common.Response[CourseResponse], error) {
	c, err := h.svc.Update(ctx, in.Body.toInput(viewer(in.EnterpriseID), in.ID))
	if err != nil {
		return nil, toHumaError(err)
	}
	return &common.Response[CourseResponse]{Body: toResponse(c)}, nil
}

func (h *handler) delete(ctx context.Context, in *common.RequestWithIDPathOnly) (*common.EmptyResponse, error) {
	if err := h.svc.Delete(ctx, viewer(in.EnterpriseID), in.ID); err != nil {
		return nil, toHumaError(err)
	}
	return &common.EmptyResponse{}, nil
}

func (h *handler) getByID(ctx context.Context, in *common.RequestWithIDPathOnly) (*common.Response[CourseDetailResponse], error) {
	c, err := h.svc.Get(ctx, viewer(in.EnterpriseID), in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &common.Response[CourseDetailResponse]{Body: toDetailResponse(c)}, nil
}

func (h *handler) filterQuery(w nethttp.ResponseWriter, r *nethttp.Request) {
	ctx := humago.NewContext(nil, r, w)
	data, parsed, ok := readJSONQueryBody(h.api, ctx, r)
	if !ok {
		return
	}
	if errs := validateQueryBody(h.api, h.listCoursesSchema, parsed); len(errs) > 0 {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusUnprocessableEntity, "validation failed", errs...)
		return
	}

	in := common.Request[ListCoursesBody]{EnterpriseHeader: common.EnterpriseHeader{EnterpriseID: r.Header.Get("X-Enterprise-ID")}}
	if err := json.Unmarshal(data, &in.Body); err != nil {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusBadRequest, "invalid request body", err)
		return
	}
	in.Body.applyDefaults()

	res, err := h.svc.Search(r.Context(), viewer(in.EnterpriseID), in.Body.toFilter())
	if err != nil {
		writeHumaError(h.api, ctx, toHumaError(err))
		return
	}
	out := &common.Response[ListCoursesResponse]{Body: toListResponse(res.Items, res.Total, res.Page, res.Limit)}
	writeJSON(w, nethttp.StatusOK, out.Body)
}

func (h *handler) setPrivate(ctx context.Context, in *SetPrivateInput) (*common.EmptyResponse, error) {
	if err := h.svc.SetPrivate(ctx, viewer(in.EnterpriseID), in.ID, in.Field, in.Body.Value); err != nil {
		return nil, toHumaError(err)
	}
	return &common.EmptyResponse{}, nil
}

func (h *handler) publish(ctx context.Context, in *common.RequestWithIDPathOnly) (*common.Response[CourseResponse], error) {
	v := viewer(in.EnterpriseID)
	if err := h.svc.Publish(ctx, v, in.ID); err != nil {
		return nil, toHumaError(err)
	}
	c, err := h.svc.Get(ctx, v, in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &common.Response[CourseResponse]{Body: toResponse(c)}, nil
}

func (h *handler) filterOptionsQuery(w nethttp.ResponseWriter, r *nethttp.Request) {
	ctx := humago.NewContext(nil, r, w)
	data, parsed, ok := readJSONQueryBody(h.api, ctx, r)
	if !ok {
		return
	}
	if errs := validateQueryBody(h.api, h.filterOptionsSchema, parsed); len(errs) > 0 {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusUnprocessableEntity, "validation failed", errs...)
		return
	}

	in := common.Request[GetCourseFilterOptionsBody]{EnterpriseHeader: common.EnterpriseHeader{EnterpriseID: r.Header.Get("X-Enterprise-ID")}}
	if err := json.Unmarshal(data, &in.Body); err != nil {
		_ = huma.WriteErr(h.api, ctx, nethttp.StatusBadRequest, "invalid request body", err)
		return
	}

	levels, streams, err := h.svc.FilterOptions(r.Context(), viewer(in.EnterpriseID), in.Body.University)
	if err != nil {
		writeHumaError(h.api, ctx, toHumaError(err))
		return
	}
	out := &common.Response[CourseFilterOptionsResponse]{Body: toFilterOptionsResponse(levels, streams)}
	writeJSON(w, nethttp.StatusOK, out.Body)
}

func (h *handler) preflight(_ context.Context, _ *PreflightInput) (*PreflightOutput, error) {
	return &PreflightOutput{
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

func writeHumaError(api huma.API, ctx huma.Context, err error) {
	var statusErr huma.StatusError
	if errors.As(err, &statusErr) {
		_ = huma.WriteErr(api, ctx, statusErr.GetStatus(), statusErr.Error())
		return
	}
	_ = huma.WriteErr(api, ctx, nethttp.StatusInternalServerError, "something went wrong")
}

func writeJSON(w nethttp.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// mapping the domain error to HTTP status
func toHumaError(err error) error {
	var apiErr *domain.APIError
	if errors.As(err, &apiErr) {
		return huma.NewError(apiErr.Code, apiErr.Message)
	}
	slog.Error("course request failed", "error", err)
	return huma.Error500InternalServerError("something went wrong")
}
