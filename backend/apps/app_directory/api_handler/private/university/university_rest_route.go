package privateuniversity

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"
)

// RegisterRoute attaches the university endpoints to a Huma API.
func RegisterRoute(api huma.API, h *Controller) {
	tags := []string{"University"}

	huma.Register(api, huma.Operation{
		OperationID: "createUniversity",
		Method:      nethttp.MethodPost,
		Path:        "/create-university",
		Summary:     "Create a university",
		Tags:        tags,
	}, h.HandleCreateUniversity)

	huma.Register(api, huma.Operation{
		OperationID: "updateUniversity",
		Method:      nethttp.MethodPost,
		Path:        "/update-university",
		Summary:     "Update a university",
		Tags:        tags,
	}, h.HandleUpdateUniversity)

	huma.Register(api, huma.Operation{
		OperationID: "deleteUniversityById",
		Method:      nethttp.MethodPost,
		Path:        "/delete-university-by-id",
		Summary:     "Delete a university (soft delete, creator only)",
		Tags:        tags,
	}, h.HandleDeleteUniversity)

	huma.Register(api, huma.Operation{
		OperationID: "copyUniversity",
		Method:      nethttp.MethodPost,
		Path:        "/copy-university",
		Summary:     "Copy a university and its courses to Asterconsult (admin only)",
		Tags:        tags,
	}, h.HandleCopyUniversity)

	huma.Register(api, huma.Operation{
		OperationID: "compareUniversity",
		Method:      nethttp.MethodGet,
		Path:        "/compare-university",
		Summary:     "Compare every partner's version of a university (admin only)",
		Tags:        tags,
	}, h.HandleCompareUniversity)

	huma.Register(api, huma.Operation{
		OperationID: "saveUniversitySummary",
		Method:      nethttp.MethodPost,
		Path:        "/save-university-summary",
		Summary:     "Save the best values from every partner to Asterconsult (admin only)",
		Tags:        tags,
	}, h.HandleSaveUniversitySummary)

	huma.Register(api, huma.Operation{
		OperationID: "getUniversityById",
		Method:      nethttp.MethodGet,
		Path:        "/get-university-by-id",
		Summary:     "Get a university by ID",
		Tags:        tags,
	}, h.HandleGetUniversityByID)

	huma.Register(api, huma.Operation{
		OperationID: "getUniversityBySlug",
		Method:      nethttp.MethodGet,
		Path:        "/get-university-by-slug",
		Summary:     "Get a university by slug (old slugs still work)",
		Tags:        tags,
	}, h.HandleGetUniversityBySlug)

	huma.Register(api, huma.Operation{
		OperationID: "filterUniversities",
		Method:      nethttp.MethodGet,
		Path:        "/filter-universities",
		Summary:     "Filter universities by fields and free text",
		Tags:        tags,
	}, h.HandleFilterUniversities)

	huma.Register(api, huma.Operation{
		OperationID: "getUniversityPartners",
		Method:      nethttp.MethodGet,
		Path:        "/get-university-partners",
		Summary:     "List partner names for filtering",
		Tags:        tags,
	}, h.HandleGetUniversityPartners)
}
