package privatecourse

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"
)

// RegisterRoute attaches course endpoints; QUERY routes go on the shared mux.
func RegisterRoute(api huma.API, mux *nethttp.ServeMux, h *Controller) {
	tags := []string{"Course"}

	huma.Register(api, huma.Operation{
		OperationID: "createCourse",
		Method:      nethttp.MethodPost,
		Path:        "/create-course",
		Summary:     "Create a course",
		Tags:        tags,
	}, h.HandleCreateCourse)

	huma.Register(api, huma.Operation{
		OperationID: "updateCourse",
		Method:      nethttp.MethodPost,
		Path:        "/update-course/{id}",
		Summary:     "Update a course",
		Tags:        tags,
	}, h.HandleUpdateCourse)

	huma.Register(api, huma.Operation{
		OperationID: "deleteCourseById",
		Method:      nethttp.MethodPost,
		Path:        "/delete-course-by-id/{id}",
		Summary:     "Delete a course by id (soft delete, creator only)",
		Tags:        tags,
	}, h.HandleDeleteCourse)

	huma.Register(api, huma.Operation{
		OperationID: "getCourseById",
		Method:      nethttp.MethodGet,
		Path:        "/get-course-by-id/{id}",
		Summary:     "Get a course by id",
		Tags:        tags,
	}, h.HandleGetCourseByID)

	huma.Register(api, huma.Operation{
		OperationID: "setCoursePrivate",
		Method:      nethttp.MethodPost,
		Path:        "/set-course-private/{id}/{field}",
		Summary:     "Set one of your company's private fields on a course",
		Tags:        tags,
	}, h.HandleSetCoursePrivate)

	huma.Register(api, huma.Operation{
		OperationID: "publishCourse",
		Method:      nethttp.MethodPost,
		Path:        "/publish-course/{id}",
		Summary:     "Publish a course",
		Tags:        tags,
	}, h.HandlePublishCourse)

	huma.Register(api, huma.Operation{
		OperationID: "filterCoursesPreflight",
		Method:      nethttp.MethodOptions,
		Path:        "/filter-courses",
		Summary:     "Preflight for filtering courses via QUERY",
		Tags:        tags,
	}, h.HandlePreflight)

	huma.Register(api, huma.Operation{
		OperationID: "getCourseFilterOptionsPreflight",
		Method:      nethttp.MethodOptions,
		Path:        "/get-course-filter-options",
		Summary:     "Preflight for course filter options via QUERY",
		Tags:        tags,
	}, h.HandlePreflight)

	// Huma panics on Method: "QUERY", so the data routes go directly on mux.
	if mux != nil {
		mux.HandleFunc(methodQuery+" "+apiPrefix+"/filter-courses", h.HandleFilterCourses)
		mux.HandleFunc(methodQuery+" "+apiPrefix+"/get-course-filter-options", h.HandleGetCourseFilterOptions)
	}
}
