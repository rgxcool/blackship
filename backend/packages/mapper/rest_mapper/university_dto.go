package rest_mapper

import (
	"strings"
	"time"

	"common"
	"models"
)

// CampusPayload represents a university campus in HTTP requests/responses.
type CampusPayload struct {
	Name   string `json:"name" maxLength:"255"`
	IsMain bool   `json:"is_main"`
	State  string `json:"state,omitempty" maxLength:"100"`
	City   string `json:"city,omitempty" maxLength:"100"`
	Area   string `json:"area,omitempty" maxLength:"100"`
}

// EnterpriseDetailsPayload represents the calling enterprise's
// private details for a university.
type EnterpriseDetailsPayload struct {
	OwnershipType          string           `json:"ownership_type,omitempty" enum:"dependent,direct" doc:"dependent or direct"`
	AgreementType          string           `json:"agreement_type,omitempty" maxLength:"100"`
	MarqueeStatus          bool             `json:"marquee_status,omitempty"`
	IsPublishToProviderHub bool             `json:"is_publish_to_provider_hub,omitempty"`
	Indirect               map[string]any   `json:"indirect,omitempty"`
	DirectContract         map[string]any   `json:"direct_contract,omitempty"`
	AgreementDetails       map[string]any   `json:"agreement_details,omitempty"`
	MarqueeDetails         map[string]any   `json:"marquee_details,omitempty"`
	Requirements           map[string]any   `json:"requirements,omitempty"`
	EnglishRequirements    map[string]any   `json:"english_requirements,omitempty"`
	FinancialRequirements  map[string]any   `json:"financial_requirements,omitempty"`
	KeyDates               []map[string]any `json:"key_dates,omitempty"`
	Resources              []map[string]any `json:"resources,omitempty"`
	CounsellingTerritories []string         `json:"counselling_territories,omitempty"`
	Contacts               []map[string]any `json:"contacts,omitempty"`
	Admission              map[string]any   `json:"admission,omitempty"`
	Intakes                any              `json:"intakes,omitempty"`
	Profile                map[string]any   `json:"profile,omitempty"`
	Contract               map[string]any   `json:"contract,omitempty"`
	Documents              map[string]any   `json:"documents,omitempty"`
}

type CreateUniversityPayload struct {
	Name                    string                    `json:"name" minLength:"1" maxLength:"255" doc:"University name"`
	CreatedByEnterpriseName string                    `json:"created_by_enterprise_name,omitempty" maxLength:"255"`
	CountryISO              string                    `json:"country_iso" minLength:"3" maxLength:"3" pattern:"^[A-Za-z]{3}$" doc:"ISO3 country code, e.g. AUS"`
	LogoURL                 string                    `json:"logo_url,omitempty" maxLength:"2048"`
	Website                 string                    `json:"website,omitempty" maxLength:"2048"`
	BasicDescription        string                    `json:"basic_description,omitempty"`
	Email                   string                    `json:"email,omitempty" maxLength:"255"`
	Location                string                    `json:"location,omitempty" maxLength:"255"`
	State                   string                    `json:"state,omitempty" maxLength:"100"`
	EducationLevels         []string                  `json:"education_levels,omitempty"`
	Campuses                []CampusPayload           `json:"campuses,omitempty"`
	Details                 *EnterpriseDetailsPayload `json:"details,omitempty" doc:"Your company's private data for this university"`
}

// A field that is left out is left unchanged.
type UpdateUniversityPayload struct {
	ID                      string                    `json:"id" minLength:"1" maxLength:"16" doc:"ID of the university to update"`
	CreatedByEnterpriseName *string                   `json:"created_by_enterprise_name,omitempty" maxLength:"255"`
	Name                    *string                   `json:"name,omitempty" minLength:"1" maxLength:"255"`
	LogoURL                 *string                   `json:"logo_url,omitempty" maxLength:"2048"`
	Website                 *string                   `json:"website,omitempty" maxLength:"2048"`
	BasicDescription        *string                   `json:"basic_description,omitempty"`
	Email                   *string                   `json:"email,omitempty" maxLength:"255"`
	Location                *string                   `json:"location,omitempty" maxLength:"255"`
	State                   *string                   `json:"state,omitempty" maxLength:"100"`
	EducationLevels         *[]string                 `json:"education_levels,omitempty"`
	Campuses                *[]CampusPayload          `json:"campuses,omitempty"`
	Status                  *string                   `json:"status,omitempty" enum:"DRAFT,PUBLISHED"`
	Details                 *EnterpriseDetailsPayload `json:"details,omitempty" doc:"Replaces your company's private data for this university"`
}

type DeleteUniversityByIDPayload struct {
	ID string `json:"id" minLength:"1" maxLength:"16"`
}

type GetUniversityByIDRequest struct {
	common.EnterpriseHeader
	ID string `query:"id" required:"true" minLength:"1" maxLength:"16"`
}

type GetUniversityBySlugRequest struct {
	common.EnterpriseHeader
	Slug           string `query:"slug" required:"true" minLength:"1" maxLength:"255" doc:"Old slugs still work"`
	DetailsOfOwner bool   `query:"details_of_owner" doc:"Return the owner's details instead of the caller's"`
}

type FilterUniversityRequest struct {
	common.EnterpriseHeader
	Search                  string `query:"search" maxLength:"255" doc:"Matches part of the name"`
	Q                       string `query:"q" maxLength:"255" doc:"Broad search over name, slug, country code or name, and partner name"`
	Partner                 string `query:"partner" maxLength:"255" doc:"Partner name (substring); also matches Asterconsult-owned universities"`
	CountryISO              string `query:"country_iso" maxLength:"3"`
	EducationLevel          string `query:"education_level"`
	State                   string `query:"state" doc:"Campus state"`
	City                    string `query:"city" doc:"Campus city"`
	IsAsterconsult          string `query:"is_asterconsult" enum:"true,false"`
	OwnershipType           string `query:"ownership_type" enum:"dependent,direct"`
	Agreement               string `query:"agreement" enum:"direct,indirect" doc:"Only universities with this agreement type"`
	ExcludeOwnerRegistryIDs string `query:"exclude_owner_registry_ids" doc:"Comma-separated GOD registry ids; drops universities owned by those enterprises"`
	OwnerRegistryIDs        string `query:"owner_registry_ids" doc:"Comma-separated GOD registry ids; only universities owned by those enterprises"`
	Page                    int    `query:"page" default:"1" minimum:"1"`
	PageSize                int    `query:"page_size" default:"20" minimum:"1" maximum:"100"`
}

// UniversityResponse represents the complete university response.
type UniversityResponse struct {
	ID                          string                   `json:"id"`
	Slug                        string                   `json:"slug"`
	Name                        string                   `json:"name"`
	CountryISO                  string                   `json:"country_iso"`
	CountryName                 string                   `json:"country_name,omitempty"`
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
	CountryName             string    `json:"country_name,omitempty"`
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
	UpdatedAt               time.Time `json:"updated_at"`
	UpdatedVersion          int64     `json:"updated_version"`
}

type FilterUniversityResponse = common.PaginatedResult[UniversitySummaryResponse]

// UniversityPartnersResponse lists the partner names usable as a filter.
type UniversityPartnersResponse struct {
	Items []string `json:"items"`
}

func (r *FilterUniversityRequest) ToInput() models.UniversityListFilter {
	f := models.UniversityListFilter{
		Search:                  r.Search,
		Query:                   r.Q,
		Partner:                 r.Partner,
		CountryISO:              r.CountryISO,
		EducationLevel:          r.EducationLevel,
		State:                   r.State,
		City:                    r.City,
		OwnershipType:           r.OwnershipType,
		Agreement:               r.Agreement,
		OwnerRegistryIDs:        splitCSV(r.OwnerRegistryIDs),
		ExcludeOwnerRegistryIDs: splitCSV(r.ExcludeOwnerRegistryIDs),
		Page:                    r.Page,
		PageSize:                r.PageSize,
	}

	switch strings.ToLower(r.IsAsterconsult) {
	case "true":
		t := true
		f.IsAsterconsult = &t

	case "false":
		t := false
		f.IsAsterconsult = &t
	}

	return f
}

func (r *UniversityResponse) FromModel(u *models.University) {
	*r = UniversityResponse{
		ID:                          u.ID,
		Slug:                        u.Slug,
		Name:                        u.Name,
		CountryISO:                  u.CountryISO,
		CountryName:                 u.CountryName,
		Status:                      string(u.Status),
		IsVerified:                  u.IsVerified,
		IsAsterconsult:              u.IsAsterconsult,
		CreatedByEnterpriseID:       u.CreatedByEnterpriseID,
		CreatedByEnterpriseName:     u.CreatedByEnterpriseName,
		LogoURL:                     u.LogoURL,
		Website:                     u.Website,
		BasicDescription:            u.BasicDescription,
		Email:                       u.Email,
		Location:                    u.Location,
		State:                       u.State,
		InstitutionServiceCountryID: u.InstitutionServiceCountryID,
		InstitutionID:               u.InstitutionID,
		DefaultDuration:             u.DefaultDuration,
		DefaultStayBackDuration:     u.DefaultStayBackDuration,
		EducationLevels:             NonNilStrings(u.EducationLevels),
		Campuses:                    campusesToPayload(u.Campuses),
		UniversityInfo:              u.UniversityInfo,
		Properties:                  u.Properties,
		Details:                     detailsToPayload(u.Details),
		CreatedAt:                   u.CreatedAt,
		UpdatedAt:                   u.UpdatedAt,
		UpdatedVersion:              u.UpdatedVersion,
	}
}

func (r *UniversitySummaryResponse) FromModel(u *models.University) {
	*r = UniversitySummaryResponse{
		ID:                      u.ID,
		Slug:                    u.Slug,
		Name:                    u.Name,
		CountryISO:              u.CountryISO,
		CountryName:             u.CountryName,
		CreatedByEnterpriseID:   u.CreatedByEnterpriseID,
		CreatedByEnterpriseName: u.CreatedByEnterpriseName,
		Status:                  string(u.Status),
		IsVerified:              u.IsVerified,
		IsAsterconsult:          u.IsAsterconsult,
		LogoURL:                 u.LogoURL,
		Website:                 u.Website,
		EducationLevels:         NonNilStrings(u.EducationLevels),
		OwnershipType:           u.Details.OwnershipType,
		CreatedAt:               u.CreatedAt,
		UpdatedAt:               u.UpdatedAt,
		UpdatedVersion:          u.UpdatedVersion,
	}
}

func ToFilterUniversityResponse(r *FilterUniversityResponse, res *models.UniversityListResult) {
	items := make([]UniversitySummaryResponse, len(res.Items))

	for i := range res.Items {
		items[i].FromModel(&res.Items[i])
	}

	*r = FilterUniversityResponse{
		Items:    items,
		Total:    res.Total,
		Page:     res.Page,
		PageSize: res.PageSize,
	}
}

func campusesToPayload(in []models.Campus) []CampusPayload {
	out := make([]CampusPayload, 0, len(in))

	for _, c := range in {
		out = append(out, CampusPayload{
			Name:   c.Name,
			IsMain: c.IsMain,
			State:  c.State,
			City:   c.City,
			Area:   c.Area,
		})
	}

	return out
}

func detailsToPayload(d models.EnterpriseDetails) EnterpriseDetailsPayload {
	return EnterpriseDetailsPayload{
		OwnershipType:          d.OwnershipType,
		AgreementType:          d.AgreementType,
		MarqueeStatus:          d.MarqueeStatus,
		IsPublishToProviderHub: d.IsPublishToProviderHub,
		Indirect:               d.Indirect,
		DirectContract:         d.DirectContract,
		AgreementDetails:       d.AgreementDetails,
		MarqueeDetails:         d.MarqueeDetails,
		Requirements:           d.Requirements,
		EnglishRequirements:    d.EnglishRequirements,
		FinancialRequirements:  d.FinancialRequirements,
		KeyDates:               d.KeyDates,
		Resources:              d.Resources,
		CounsellingTerritories: d.CounsellingTerritories,
		Contacts:               d.Contacts,
		Admission:              d.Admission,
		Intakes:                d.Intakes,
		Profile:                d.Profile,
		Contract:               d.Contract,
		Documents:              d.Documents,
	}
}

func splitCSV(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
