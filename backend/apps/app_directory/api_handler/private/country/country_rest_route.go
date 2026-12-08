package privatecountry

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// RegisterRoute exposes the cached country data through the application API.
func RegisterRoute(api huma.API, c *Controller) {
	huma.Register(api, huma.Operation{
		OperationID: "getCountries",
		Method:      http.MethodGet,
		Path:        "/countries",
		Summary:     "Get countries from the country service",
		Tags:        []string{"Country"},
	}, c.HandleGetCountries)
}
