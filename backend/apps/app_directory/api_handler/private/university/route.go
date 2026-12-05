package privateuniversity

import (
	"centralize-directory/packages/common"
	"context"
	"errors"
	"log/slog"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	domain "centralize-directory/apps/app_directory/domain/university"
	port "centralize-directory/apps/app_directory/port/university_port"
)

type handler struct {
	svc port.UniversityUsecase
}

// RegisterRoutes attaches the university endpoints to a Huma API.
func RegisterRoutes(api huma.API, svc port.UniversityUsecase) {
	h := &handler{svc: svc}
	tags := []string{"University"}

	huma.Register(api, huma.Operation{
		OperationID:   "createUniversity",
		Method:        nethttp.MethodPost,
		Path:          "/create-university",
		Summary:       "Create a university",
		Tags:          tags,
		DefaultStatus: nethttp.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "updateUniversity",
		Method:      nethttp.MethodPost,
		Path:        "/update-university",
		Summary:     "Update a university",
		Tags:        tags,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "deleteUniversityById",
		Method:        nethttp.MethodPost,
		Path:          "/delete-university-by-id",
		Summary:       "Delete a university (soft delete, creator only)",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.delete)

	huma.Register(api, huma.Operation{
		OperationID: "getUniversityById",
		Method:      nethttp.MethodGet,
		Path:        "/get-university-by-id",
		Summary:     "Get a university by ID",
		Tags:        tags,
	}, h.getByID)

	huma.Register(api, huma.Operation{
		OperationID: "getUniversityBySlug",
		Method:      nethttp.MethodGet,
		Path:        "/get-university-by-slug",
		Summary:     "Get a university by slug (old slugs still work)",
		Tags:        tags,
	}, h.getBySlug)

	huma.Register(api, huma.Operation{
		OperationID: "filterUniversities",
		Method:      nethttp.MethodGet,
		Path:        "/filter-universities",
		Summary:     "Filter universities by fields and free text",
		Tags:        tags,
	}, h.filter)
}

// ---------- handlers ----------

func newUniversityOutput(u *domain.University) *common.Response[UniversityResponse] {
	out := &common.Response[UniversityResponse]{}
	out.Body.FromModel(u)
	return out
}

func (h *handler) create(ctx context.Context, in *common.EnterpriseRequest[CreateUniversityPayload]) (*common.Response[UniversityResponse], error) {
	u, err := h.svc.Create(ctx, toCreateInput(in))
	if err != nil {
		return nil, toHumaError(err)
	}
	return newUniversityOutput(u), nil
}

func (h *handler) update(ctx context.Context, in *common.EnterpriseRequest[UpdateUniversityPayload]) (*common.Response[UniversityResponse], error) {
	u, err := h.svc.Update(ctx, toUpdateInput(in))
	if err != nil {
		return nil, toHumaError(err)
	}
	return newUniversityOutput(u), nil
}

func (h *handler) delete(ctx context.Context, in *common.EnterpriseRequest[DeleteUniversityByIDPayload]) (*common.EmptyResponse, error) {
	if err := h.svc.Delete(ctx, in.EnterpriseID, in.Body.ID); err != nil {
		return nil, toHumaError(err)
	}
	return &common.EmptyResponse{}, nil
}

func (h *handler) getByID(ctx context.Context, in *GetUniversityByIDRequest) (*common.Response[UniversityResponse], error) {
	u, err := h.svc.Get(ctx, in.EnterpriseID, in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	return newUniversityOutput(u), nil
}

func (h *handler) getBySlug(ctx context.Context, in *GetUniversityBySlugRequest) (*common.Response[UniversityResponse], error) {
	u, err := h.svc.GetBySlug(ctx, in.EnterpriseID, in.Slug)
	if err != nil {
		return nil, toHumaError(err)
	}
	return newUniversityOutput(u), nil
}

func (h *handler) filter(ctx context.Context, in *FilterUniversityRequest) (*common.Response[FilterUniversityResponse], error) {
	res, err := h.svc.List(ctx, in.EnterpriseID, in.ToInput())
	if err != nil {
		return nil, toHumaError(err)
	}
	out := &common.Response[FilterUniversityResponse]{}
	toFilterResponse(&out.Body, res)
	return out, nil
}

func toHumaError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return huma.Error404NotFound("university not found")
	case errors.Is(err, domain.ErrForbidden):
		return huma.Error403Forbidden("you are not allowed to change this university")
	case errors.Is(err, domain.ErrSlugTaken), errors.Is(err, domain.ErrDuplicateUniversity):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidStatus):
		return huma.Error422UnprocessableEntity(err.Error())
	default:
		// Log the real error, but never show database details to the client.
		slog.Error("university request failed", "error", err)
		return huma.Error500InternalServerError("something went wrong")
	}
}
