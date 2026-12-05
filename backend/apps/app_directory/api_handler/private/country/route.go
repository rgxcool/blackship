package privatecountry

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	countryservice "centralize-directory/apps/app_directory/service/country_service"
)

type listInput struct {
	Page  int    `query:"page" default:"1" minimum:"1"`
	Limit int    `query:"limit" default:"100" minimum:"1" maximum:"250"`
	Query string `query:"q"`
	ISO2  string `query:"iso2"`
	ISO3  string `query:"iso3"`
}

type countryPagination struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"totalPages"`
	HasNext    bool `json:"hasNext"`
	HasPrev    bool `json:"hasPrev"`
}

type listResponse struct {
	Success    bool                     `json:"success"`
	Data       []countryservice.Country `json:"data"`
	Pagination countryPagination        `json:"pagination"`
}

type listOutput struct {
	Body listResponse
}

// RegisterRoutes exposes the cached country data through the application API.
func RegisterRoutes(api huma.API, service *countryservice.Service) {
	huma.Register(api, huma.Operation{
		OperationID: "getCountries",
		Method:      http.MethodGet,
		Path:        "/countries",
		Summary:     "Get countries from the country service",
		Tags:        []string{"Country"},
	}, func(ctx context.Context, input *listInput) (*listOutput, error) {
		countries, err := service.List(ctx)
		if err != nil {
			return nil, huma.Error502BadGateway("country service is unavailable")
		}
		return &listOutput{Body: filterCountries(countries, input)}, nil
	})
}

func filterCountries(countries []countryservice.Country, input *listInput) listResponse {
	page := input.Page
	if page < 1 {
		page = 1
	}
	limit := input.Limit
	if limit < 1 {
		limit = 100
	} else if limit > 250 {
		limit = 250
	}

	query := strings.ToLower(strings.TrimSpace(input.Query))
	iso2 := codeSet(input.ISO2)
	iso3 := codeSet(input.ISO3)
	filtered := make([]countryservice.Country, 0, len(countries))
	for _, country := range countries {
		if len(iso2) > 0 && !iso2[strings.ToUpper(country.ISO2)] {
			continue
		}
		if len(iso3) > 0 && !iso3[strings.ToUpper(country.ISO3)] {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(country.Name), query) &&
			!strings.Contains(strings.ToLower(country.ISO2), query) &&
			!strings.Contains(strings.ToLower(country.ISO3), query) {
			continue
		}
		filtered = append(filtered, country)
	}

	total := len(filtered)
	totalPages := (total + limit - 1) / limit
	start := total
	if page <= totalPages {
		start = (page - 1) * limit
	}
	end := start + limit
	if end > total {
		end = total
	}
	items := append([]countryservice.Country(nil), filtered[start:end]...)
	return listResponse{
		Success: true,
		Data:    items,
		Pagination: countryPagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
			HasNext:    page < totalPages,
			HasPrev:    page > 1 && total > 0,
		},
	}
}

func codeSet(codes string) map[string]bool {
	set := make(map[string]bool)
	for _, code := range strings.Split(codes, ",") {
		if code = strings.ToUpper(strings.TrimSpace(code)); code != "" {
			set[code] = true
		}
	}
	return set
}
