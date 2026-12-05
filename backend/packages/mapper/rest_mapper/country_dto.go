package rest_mapper

import "models"

type CountryListRequest struct {
	Page  int    `query:"page" default:"1" minimum:"1"`
	Limit int    `query:"limit" default:"100" minimum:"1" maximum:"250"`
	Query string `query:"q"`
	ISO2  string `query:"iso2"`
	ISO3  string `query:"iso3"`
}

type CountryPagination struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"totalPages"`
	HasNext    bool `json:"hasNext"`
	HasPrev    bool `json:"hasPrev"`
}

type CountryListResponse struct {
	Items      []models.Country  `json:"items"`
	Pagination CountryPagination `json:"pagination"`
}
