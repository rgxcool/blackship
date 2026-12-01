package http

import (
	"context"
	"errors"
	"log/slog"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"centralize-directory/internal/university/domain"
	"centralize-directory/internal/university/port"
)

type handler struct {
	svc port.UniversityService
}

// RegisterRoutes attaches the university endpoints to a Huma API.
func RegisterRoutes(api huma.API, svc port.UniversityService) {
	h := &handler{svc: svc}
	tags := []string{"Universities"}

	huma.Register(api, huma.Operation{
		OperationID:   "create-university",
		Method:        nethttp.MethodPost,
		Path:          "/universities",
		Summary:       "Create a university",
		Tags:          tags,
		DefaultStatus: nethttp.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "list-universities",
		Method:      nethttp.MethodGet,
		Path:        "/universities",
		Summary:     "Search and filter universities",
		Tags:        tags,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "get-university-by-slug",
		Method:      nethttp.MethodGet,
		Path:        "/universities/slug/{slug}",
		Summary:     "Get a university by slug (old slugs still work)",
		Tags:        tags,
	}, h.getBySlug)

	huma.Register(api, huma.Operation{
		OperationID: "get-university",
		Method:      nethttp.MethodGet,
		Path:        "/universities/{id}",
		Summary:     "Get a university by ID",
		Tags:        tags,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "update-university",
		Method:      nethttp.MethodPatch,
		Path:        "/universities/{id}",
		Summary:     "Update a university",
		Tags:        tags,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-university",
		Method:        nethttp.MethodDelete,
		Path:          "/universities/{id}",
		Summary:       "Delete a university (soft delete, creator only)",
		Tags:          tags,
		DefaultStatus: nethttp.StatusNoContent,
	}, h.delete)
}

// ---------- handlers ----------

func (h *handler) create(ctx context.Context, in *CreateUniversityInput) (*UniversityOutput, error) {
	u, err := h.svc.Create(ctx, in.Body.toInput(in.EnterpriseID))
	if err != nil {
		return nil, toHumaError(err)
	}
	return &UniversityOutput{Body: toResponse(u)}, nil
}

func (h *handler) list(ctx context.Context, in *ListUniversitiesInput) (*ListUniversitiesOutput, error) {
	res, err := h.svc.List(ctx, in.EnterpriseID, in.toFilter())
	if err != nil {
		return nil, toHumaError(err)
	}
	return &ListUniversitiesOutput{Body: toListResponse(res)}, nil
}

func (h *handler) get(ctx context.Context, in *GetUniversityInput) (*UniversityOutput, error) {
	u, err := h.svc.Get(ctx, in.EnterpriseID, in.ID)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &UniversityOutput{Body: toResponse(u)}, nil
}

func (h *handler) getBySlug(ctx context.Context, in *GetUniversityBySlugInput) (*UniversityOutput, error) {
	u, err := h.svc.GetBySlug(ctx, in.EnterpriseID, in.Slug)
	if err != nil {
		return nil, toHumaError(err)
	}
	return &UniversityOutput{Body: toResponse(u)}, nil
}

func (h *handler) update(ctx context.Context, in *UpdateUniversityInput) (*UniversityOutput, error) {
	u, err := h.svc.Update(ctx, in.Body.toInput(in.EnterpriseID, in.ID))
	if err != nil {
		return nil, toHumaError(err)
	}
	return &UniversityOutput{Body: toResponse(u)}, nil
}

func (h *handler) delete(ctx context.Context, in *DeleteUniversityInput) (*DeleteUniversityOutput, error) {
	if err := h.svc.Delete(ctx, in.EnterpriseID, in.ID); err != nil {
		return nil, toHumaError(err)
	}
	return &DeleteUniversityOutput{}, nil
}

// ---------- domain error -> HTTP status ----------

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
