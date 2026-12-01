package http

import (
	"context"
	"errors"
	"log/slog"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"centralize-directory/internal/course/domain"
	"centralize-directory/internal/course/port"
)

type handler struct {
	svc port.CourseService
}

// RegisterRoutes attaches the course endpoints to a Huma API.
func RegisterRoutes(api huma.API, svc port.CourseService) {
	h := &handler{svc: svc}
	tags := []string{"Courses"}

	huma.Register(api, huma.Operation{
		OperationID:   "create-course",
		Method:        nethttp.MethodPost,
		Path:          "/create-course",
		Summary:       "Create a course",
		Tags:          tags,
		DefaultStatus: nethttp.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "find-courses",
		Method:      nethttp.MethodGet,
		Path:        "/find-courses",
		Summary:     "Find courses (scope and paging only)",
		Tags:        tags,
	}, h.find)

	huma.Register(api, huma.Operation{
		OperationID: "filter-courses",
		Method:      nethttp.MethodGet,
		Path:        "/filter-courses",
		Summary:     "Filter courses by typed fields",
		Tags:        tags,
	}, h.filter)

	huma.Register(api, huma.Operation{
		OperationID: "get-course-by-id",
		Method:      nethttp.MethodGet,
		Path:        "/get-course-by-id",
		Summary:     "Get a course by id",
		Tags:        tags,
	}, h.getById)

	huma.Register(api, huma.Operation{
		OperationID: "update-course",
		Method:      nethttp.MethodPost,
		Path:        "/update-course",
		Summary:     "Update a course",
		Tags:        tags,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "set-course-private",
		Method:        nethttp.MethodPost,
		Path:          "/set-course-private",
		Summary:       "Set one of your company's private fields on a course",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.setPrivate)

	huma.Register(api, huma.Operation{
		OperationID: "publish-course",
		Method:      nethttp.MethodPost,
		Path:        "/publish-course",
		Summary:     "Publish a course",
		Tags:        tags,
	}, h.publish)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-course-by-id",
		Method:        nethttp.MethodPost,
		Path:          "/delete-course-by-id",
		Summary:       "Delete a course by id (soft delete, creator only)",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.delete)
}

// ---------- handlers ----------

func (h *handler) create(ctx context.Context, in *CreateCourseInput) (*CourseOutput, error) {
	c, err := h.svc.Create(ctx, in.Body.ToModel(viewer(in.EnterpriseID)))
	if err != nil {
		return nil, toHumaError(err)
	}
	var out CourseOutput
	out.Body.FromModel(c)
	return &out, nil
}

func (h *handler) find(ctx context.Context, in *FindCoursesInput) (*CoursePageOutput, error) {
	res, err := h.svc.FindCourses(ctx, port.FindCoursesInput{
		Viewer: viewer(in.EnterpriseID),
		Page:   in.Page,
		Limit:  in.Limit,
	})
	if err != nil {
		return nil, toHumaError(err)
	}
	var out CoursePageOutput
	out.Body.FromModel(res.Items, res.Total, res.Page, res.Limit)
	return &out, nil
}

func (h *handler) filter(ctx context.Context, in *FilterCoursesInput) (*CoursePageOutput, error) {
	res, err := h.svc.FilterCourses(ctx, port.FilterCoursesInput{
		Viewer: viewer(in.EnterpriseID),
		Filter: in.ToModel(),
	})
	if err != nil {
		return nil, toHumaError(err)
	}
	var out CoursePageOutput
	out.Body.FromModel(res.Items, res.Total, res.Page, res.Limit)
	return &out, nil
}

func (h *handler) filterOptions(ctx context.Context, in *GetCourseFilterOptionsInput) (*GetCourseFilterOptionsOutput, error) {
	res, err := h.svc.FilterOptions(ctx, viewer(in.EnterpriseID), in.University)
	if err != nil {
		return nil, toHumaError(err)
	}
	var out GetCourseFilterOptionsOutput
	out.Body.FromModel(res)
	return &out, nil
}

func (h *handler) getById(ctx context.Context, in *GetCourseByIdInput) (*CourseOutput, error) {
	c, err := h.svc.Get(ctx, viewer(in.EnterpriseID), in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	var out CourseOutput
	out.Body.FromModel(c)
	return &out, nil
}

func (h *handler) update(ctx context.Context, in *UpdateCourseInput) (*CourseOutput, error) {
	c, err := h.svc.Update(ctx, in.Body.ToModel(viewer(in.EnterpriseID)))
	if err != nil {
		return nil, toHumaError(err)
	}
	var out CourseOutput
	out.Body.FromModel(c)
	return &out, nil
}

func (h *handler) setPrivate(ctx context.Context, in *SetCoursePrivateInput) (*SetCoursePrivateOutput, error) {
	if err := h.svc.SetPrivate(ctx, viewer(in.EnterpriseID), in.Body.ID, in.Body.Field, in.Body.Value); err != nil {
		return nil, toHumaError(err)
	}
	return &SetCoursePrivateOutput{}, nil
}

func (h *handler) publish(ctx context.Context, in *PublishCourseInput) (*PublishCourseOutput, error) {
	v := viewer(in.EnterpriseID)
	if err := h.svc.Publish(ctx, v, in.Body.ID); err != nil {
		return nil, toHumaError(err)
	}
	c, err := h.svc.Get(ctx, v, in.Body.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	var out PublishCourseOutput
	out.Body.FromModel(c)
	return &out, nil
}

func (h *handler) delete(ctx context.Context, in *DeleteCourseByIdInput) (*DeleteCourseOutput, error) {
	if err := h.svc.Delete(ctx, viewer(in.EnterpriseID), in.Body.ID); err != nil {
		return nil, toHumaError(err)
	}
	return &DeleteCourseOutput{}, nil
}

// ---------- domain error -> HTTP status ----------

func toHumaError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return huma.Error404NotFound("course not found")
	case errors.Is(err, domain.ErrUniversityNotFound):
		return huma.Error404NotFound("university not found or not visible")
	case errors.Is(err, domain.ErrForbidden):
		return huma.Error403Forbidden("you are not allowed to change this course")
	case errors.Is(err, domain.ErrSlugTaken):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, domain.ErrInvalid),
		errors.Is(err, domain.ErrInvalidStatus),
		errors.Is(err, domain.ErrUnknownField),
		errors.Is(err, domain.ErrInvalidPrivateValue):
		return huma.Error422UnprocessableEntity(err.Error())
	default:
		slog.Error("course request failed", "error", err)
		return huma.Error500InternalServerError("something went wrong")
	}
}
