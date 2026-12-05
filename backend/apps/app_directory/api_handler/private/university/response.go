package privateuniversity

import "time"

// UniversityResponse represents the complete university response.
type UniversityResponse struct {
	ID                          string                   `json:"id"`
	Slug                        string                   `json:"slug"`
	Name                        string                   `json:"name"`
	CountryISO                  string                   `json:"country_iso"`
	Status                      string                   `json:"status"`
	IsVerified                  bool                     `json:"is_verified"`
	IsAsterconsult              bool                     `json:"is_asterconsult"`
	CreatedByEnterpriseID       string                   `json:"created_by_enterprise_id"`
	CreatedByEnterpriseName     string                   `json:"created_by_enterprise_name"`
	LogoURL                     string                   `json:"logo_url,omitempty"`
	Website                     string                   `json:"website,omitempty"`
	BasicDescription            string                   `json:"basic_description,omitempty"`
	Email                       string                   `json:"email,omitempty"`
	Location                    string                   `json:"location,omitempty"`
	State                       string                   `json:"state,omitempty"`
	InstitutionServiceCountryID string                   `json:"institution_service_country_id,omitempty"`
	InstitutionID               string                   `json:"institution_id,omitempty"`
	DefaultDuration             string                   `json:"default_duration,omitempty"`
	DefaultStayBackDuration     string                   `json:"default_stay_back_duration,omitempty"`
	EducationLevels             []string                 `json:"education_levels"`
	Campuses                    []CampusPayload          `json:"campuses"`
	UniversityInfo              map[string]any           `json:"university_info,omitempty"`
	Properties                  map[string]any           `json:"properties,omitempty"`
	Details                     EnterpriseDetailsPayload `json:"details"`
	CreatedAt                   time.Time                `json:"created_at"`
	UpdatedAt                   time.Time                `json:"updated_at"`
	UpdatedVersion              int64                    `json:"updated_version"`
}

// UniversitySummaryResponse is the lighter row used in filter results.
type UniversitySummaryResponse struct {
	ID                      string    `json:"id"`
	Slug                    string    `json:"slug"`
	Name                    string    `json:"name"`
	CountryISO              string    `json:"country_iso"`
	CreatedByEnterpriseID   string    `json:"created_by_enterprise_id"`
	CreatedByEnterpriseName string    `json:"created_by_enterprise_name"`
	Status                  string    `json:"status"`
	IsVerified              bool      `json:"is_verified"`
	IsAsterconsult          bool      `json:"is_asterconsult"`
	LogoURL                 string    `json:"logo_url,omitempty"`
	Website                 string    `json:"website,omitempty"`
	EducationLevels         []string  `json:"education_levels"`
	OwnershipType           string    `json:"ownership_type,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedVersion          int64     `json:"updated_version"`
}

// FilterUniversityResponse is temporary until shared pagination types exist.
type FilterUniversityResponse struct {
	Items    []UniversitySummaryResponse `json:"items"`
	Total    int                         `json:"total"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"page_size"`
}

// ---------- Huma output wrappers ----------

// These wrappers provide the Body field required by Huma.

type UniversityOutput struct {
	Body UniversityResponse
}

type FilterUniversityOutput struct {
	Body FilterUniversityResponse
}

type DeleteUniversityOutput struct{}
