package models

type UniversityListFilter struct {
	Search                  string
	CountryISO              string
	EducationLevel          string
	State                   string
	City                    string
	IsAsterconsult          *bool
	OwnershipType           string
	Agreement               string
	OwnerRegistryIDs        []string
	ExcludeOwnerRegistryIDs []string
	Page                    int
	PageSize                int
}

type UniversityListResult struct {
	Items    []University
	Total    int
	Page     int
	PageSize int
}
