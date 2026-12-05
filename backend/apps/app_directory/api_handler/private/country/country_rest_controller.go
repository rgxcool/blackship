package privatecountry

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"common"
	countryservice "directory/service/country_service"
	"mapper/rest_mapper"
	"models"
)

type Controller struct {
	service *countryservice.Service
}

func NewController(service *countryservice.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) HandleGetCountries(ctx context.Context, input *rest_mapper.CountryListRequest) (*common.Response[rest_mapper.CountryListResponse], error) {
	countries, err := c.service.List(ctx)
	if err != nil {
		return nil, huma.Error502BadGateway("country service is unavailable")
	}
	return common.OK(filterCountries(countries, input)), nil
}

func filterCountries(countries []models.Country, input *rest_mapper.CountryListRequest) rest_mapper.CountryListResponse {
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
	filtered := make([]models.Country, 0, len(countries))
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
	items := append([]models.Country(nil), filtered[start:end]...)
	return rest_mapper.CountryListResponse{
		Items: items,
		Pagination: rest_mapper.CountryPagination{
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
