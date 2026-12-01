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
		OperationID: "filterCourses",
		Method:      nethttp.MethodGet,
		Path:        "/filter-courses",
		Summary:     "Filter courses by fields and free text",
		Tags:        tags,
	}, h.filter)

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
		Summary:       "Publish a course",
		Tags:          tags,
	}, h.publish)

	huma.Register(api, huma.Operation{
		OperationID: "getCourseFilterOptions",
		Method:      nethttp.MethodGet,
		Path:        "/get-course-filter-options",
		Summary:     "Get the selectable options for the course filters",
		Tags:        tags,
	}, h.filterOptions)
}

// ---------- handlers ----------

func (h *handler) create(ctx context.Context, in *CreateCourseInput) (*CourseOutput, error) {
	c, err := h.svc.Create(ctx, in.Body.toInput(viewer(in.EnterpriseID)))
	if err != nil {
		return nil, toHumaError(err)
	}
	return &CourseOutput{Body: toResponse(c)}, nil
}

func (h *handler) update(ctx context.Context, in *UpdateCourseInput) (*CourseOutput, error) {
	c, err := h.svc.Update(ctx, in.Body.toInput(viewer(in.EnterpriseID), in.ID))
	if err != nil {
		return nil, toHumaError(err)
	}
	return &CourseOutput{Body: toResponse(c)}, nil
}

func (h *handler) delete(ctx context.Context, in *DeleteCourseInput) (*DeleteCourseOutput, error) {
	if err := h.svc.Delete(ctx, viewer(in.EnterpriseID), in.ID); err != nil {
		return nil, toHumaError(err)
	}
	return &DeleteCourseOutput{}, nil
}

func (h *handler) getByID(ctx context.Context, in *GetCourseInput) (*CourseDetailOutput, error) {
	c, err := h.svc.Get(ctx, viewer(in.EnterpriseID), in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &CourseDetailOutput{Body: toDetailResponse(c)}, nil
}

func (h *handler) filter(ctx context.Context, in *ListCoursesInput) (*ListCoursesOutput, error) {
	res, err := h.svc.Search(ctx, viewer(in.EnterpriseID), in.toFilter())
	if err != nil {
		return nil, toHumaError(err)
	}
	return &ListCoursesOutput{Body: toListResponse(res.Items, res.Total, res.Page, res.Limit)}, nil
}

func (h *handler) setPrivate(ctx context.Context, in *SetPrivateInput) (*SetPrivateOutput, error) {
	if err := h.svc.SetPrivate(ctx, viewer(in.EnterpriseID), in.ID, in.Field, in.Body.Value); err != nil {
		return nil, toHumaError(err)
	}
	return &SetPrivateOutput{}, nil
}

func (h *handler) publish(ctx context.Context, in *PublishCourseInput) (*PublishCourseOutput, error) {
	v := viewer(in.EnterpriseID)
	if err := h.svc.Publish(ctx, v, in.ID); err != nil {
		return nil, toHumaError(err)
	}
	c, err := h.svc.Get(ctx, v, in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &PublishCourseOutput{Body: toResponse(c)}, nil
}

func (h *handler) filterOptions(ctx context.Context, in *GetCourseFilterOptionsInput) (*GetCourseFilterOptionsOutput, error) {
	levels, streams, err := h.svc.FilterOptions(ctx, viewer(in.EnterpriseID), in.University)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &GetCourseFilterOptionsOutput{Body: toFilterOptionsResponse(levels, streams)}, nil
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