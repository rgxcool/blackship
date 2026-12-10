package activitylog

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoute(api huma.API, controller *Controller) {
	huma.Register(api, huma.Operation{
		OperationID: "listActivityLogs",
		Method:      http.MethodGet,
		Path:        "/activity-logs",
		Summary:     "List database activity logs",
		Tags:        []string{"Activity Log"},
	}, controller.HandleList)
}
