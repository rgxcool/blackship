package privatecountry

import (
	"testing"

	countryservice "centralize-directory/apps/app_directory/service/country_service"
)

func TestFilterCountriesMatchesISOAndCountryName(t *testing.T) {
	countries := []countryservice.Country{
		{ID: 1, Name: "Canada", ISO2: "CA", ISO3: "CAN"},
		{ID: 2, Name: "Japan", ISO2: "JP", ISO3: "JPN"},
	}
	response := filterCountries(countries, &listInput{Page: 1, Limit: 10, Query: "can", ISO3: "CAN"})
	if response.Pagination.Total != 1 || len(response.Items) != 1 || response.Items[0].Name != "Canada" {
		t.Fatalf("filtered response = %#v, want Canada", response)
	}
}
