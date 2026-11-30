package http

import (
	"strings"
	"time"

	"centralize-directory/internal/university/domain"
	"centralize-directory/internal/university/port"
)

// ---------- shared pieces ----------

type CampusDTO struct {
	Name   string `json:"name" maxLength:"255"`
	IsMain bool   `json:"is_main"`
	State  string `json:"state,omitempty" maxLength:"100"`
	City   string `json:"city,omitempty" maxLength:"100"`
	Area   string `json:"area,omitempty" maxLength:"100"`
}

// EnterpriseDetailsDTO is the caller's own private slice. The API never
// shows other companies' data, so there is no enterprise key anywhere here.
type EnterpriseDetailsDTO struct {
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
	Intakes                map[string]any   `json:"intakes,omitempty"`
	Profile                map[string]any   `json:"profile,omitempty"`
	Contract               map[string]any   `json:"contract,omitempty"`
	Documents              map[string]any   `json:"documents,omitempty"`
}

// ---------- request bodies ----------

type CreateUniversityBody struct {
	Name             string                `json:"name" minLength:"1" maxLength:"255" doc:"University name"`
	CountryISO       string                `json:"country_iso" minLength:"3" maxLength:"3" pattern:"^[A-Za-z]{3}$" doc:"ISO3 country code, e.g. AUS"`
	LogoURL          string                `json:"logo_url,omitempty" maxLength:"2048"`
	Website          string                `json:"website,omitempty" maxLength:"2048"`
	BasicDescription string                `json:"basic_description,omitempty"`
	Email            string                `json:"email,omitempty" maxLength:"255"`
	Location         string                `json:"location,omitempty" maxLength:"255"`
	State            string                `json:"state,omitempty" maxLength:"100"`
	EducationLevels  []string              `json:"education_levels,omitempty"`
	Campuses         []CampusDTO           `json:"campuses,omitempty"`
	Details          *EnterpriseDetailsDTO `json:"details,omitempty" doc:"Your company's private data for this university"`
}

// UpdateUniversityBody: a field that is left out is left unchanged.
type UpdateUniversityBody struct {
	Name             *string               `json:"name,omitempty" minLength:"1" maxLength:"255"`
	LogoURL          *string               `json:"logo_url,omitempty" maxLength:"2048"`
	Website          *string               `json:"website,omitempty" maxLength:"2048"`
	BasicDescription *string               `json:"basic_description,omitempty"`
	Email            *string               `json:"email,omitempty" maxLength:"255"`
	Location         *string               `json:"location,omitempty" maxLength:"255"`
	State            *string               `json:"state,omitempty" maxLength:"100"`
	EducationLevels  *[]string             `json:"education_levels,omitempty"`
	Campuses         *[]CampusDTO          `json:"campuses,omitempty"`
	Status           *string               `json:"status,omitempty" enum:"DRAFT,PUBLISHED"`
	Details          *EnterpriseDetailsDTO `json:"details,omitempty" doc:"Replaces your company's private data for this university"`
}

// ---------- responses ----------

type UniversityResponse struct {
	ID                          string               `json:"id"`
	Slug                        string               `json:"slug"`
	Name                        string               `json:"name"`
	CountryISO                  string               `json:"country_iso"`
	Status                      string               `json:"status"`
	IsVerified                  bool                 `json:"is_verified"`
	IsAsterconsult              bool                 `json:"is_asterconsult"`
	CreatedByEnterpriseID       string               `json:"created_by_enterprise_id"`
	LogoURL                     string               `json:"logo_url,omitempty"`
	Website                     string               `json:"website,omitempty"`
	BasicDescription            string               `json:"basic_description,omitempty"`
	Email                       string               `json:"email,omitempty"`
	Location                    string               `json:"location,omitempty"`
	State                       string               `json:"state,omitempty"`
	InstitutionServiceCountryID string               `json:"institution_service_country_id,omitempty"`
	InstitutionID               string               `json:"institution_id,omitempty"`
	DefaultDuration             string               `json:"default_duration,omitempty"`
	DefaultStayBackDuration     string               `json:"default_stay_back_duration,omitempty"`
	EducationLevels             []string             `json:"education_levels"`
	Campuses                    []CampusDTO          `json:"campuses"`
	UniversityInfo              map[string]any       `json:"university_info,omitempty"`
	Properties                  map[string]any       `json:"properties,omitempty"`
	Details                     EnterpriseDetailsDTO `json:"details"`
	CreatedAt                   time.Time            `json:"created_at"`
	UpdatedAt                   time.Time            `json:"updated_at"`
}

// UniversityListItem is the slimmer shape used in search results.
type UniversityListItem struct {
	ID              string    `json:"id"`
	Slug            string    `json:"slug"`
	Name            string    `json:"name"`
	CountryISO      string    `json:"country_iso"`
	Status          string    `json:"status"`
	IsVerified      bool      `json:"is_verified"`
	IsAsterconsult  bool      `json:"is_asterconsult"`
	LogoURL         string    `json:"logo_url,omitempty"`
	Website         string    `json:"website,omitempty"`
	EducationLevels []string  `json:"education_levels"`
	OwnershipType   string    `json:"ownership_type,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type ListUniversitiesResponse struct {
	Items    []UniversityListItem `json:"items"`
	Total    int                  `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}

// ---------- huma operation inputs / outputs ----------
// The enterprise ID comes from a header for now (a stand-in for real auth).

type CreateUniversityInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16" doc:"Calling company's ID"`
	Body         CreateUniversityBody
}

type GetUniversityInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
}

type GetUniversityBySlugInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Slug         string `path:"slug" maxLength:"255"`
}

type ListUniversitiesInput struct {
	EnterpriseID   string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Search         string `query:"search" maxLength:"255" doc:"Matches part of the name"`
	CountryISO     string `query:"country_iso" maxLength:"3"`
	EducationLevel string `query:"education_level"`
	State          string `query:"state" doc:"Campus state"`
	City           string `query:"city" doc:"Campus city"`
	IsAsterconsult string `query:"is_asterconsult" enum:"true,false"`
	OwnershipType  string `query:"ownership_type" enum:"dependent,direct"`
	Page           int    `query:"page" default:"1" minimum:"1"`
	PageSize       int    `query:"page_size" default:"20" minimum:"1" maximum:"100"`
}

type UpdateUniversityInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
	Body         UpdateUniversityBody
}

type DeleteUniversityInput struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	ID           string `path:"id" maxLength:"16"`
}

type UniversityOutput struct {
	Body UniversityResponse
}

type ListUniversitiesOutput struct {
	Body ListUniversitiesResponse
}

type DeleteUniversityOutput struct{}

// ---------- DTO -> port (requests) ----------

func (b CreateUniversityBody) toInput(enterpriseID string) port.CreateInput {
	in := port.CreateInput{
		EnterpriseID:     enterpriseID,
		Name:             b.Name,
		CountryISO:       b.CountryISO,
		LogoURL:          b.LogoURL,
		Website:          b.Website,
		BasicDescription: b.BasicDescription,
		Email:            b.Email,
		Location:         b.Location,
		State:            b.State,
		EducationLevels:  b.EducationLevels,
		Campuses:         campusesToDomain(b.Campuses),
	}
	if b.Details != nil {
		in.Details = detailsToDomain(*b.Details)
	}
	return in
}

func (b UpdateUniversityBody) toInput(enterpriseID, id string) port.UpdateInput {
	in := port.UpdateInput{
		EnterpriseID:     enterpriseID,
		ID:               id,
		Name:             b.Name,
		LogoURL:          b.LogoURL,
		Website:          b.Website,
		BasicDescription: b.BasicDescription,
		Email:            b.Email,
		Location:         b.Location,
		State:            b.State,
		EducationLevels:  b.EducationLevels,
	}
	if b.Campuses != nil {
		c := campusesToDomain(*b.Campuses)
		in.Campuses = &c
	}
	if b.Status != nil {
		s := domain.Status(*b.Status)
		in.Status = &s
	}
	if b.Details != nil {
		d := detailsToDomain(*b.Details)
		in.Details = &d
	}
	return in
}

func (q ListUniversitiesInput) toFilter() port.ListFilter {
	f := port.ListFilter{
		Search:         q.Search,
		CountryISO:     q.CountryISO,
		EducationLevel: q.EducationLevel,
		State:          q.State,
		City:           q.City,
		OwnershipType:  q.OwnershipType,
		Page:           q.Page,
		PageSize:       q.PageSize,
	}
	switch strings.ToLower(q.IsAsterconsult) {
	case "true":
		t := true
		f.IsAsterconsult = &t
	case "false":
		t := false
		f.IsAsterconsult = &t
	}
	return f
}

// ---------- domain -> DTO (responses) ----------

func toResponse(u *domain.University) UniversityResponse {
	return UniversityResponse{
		ID:                          u.ID,
		Slug:                        u.Slug,
		Name:                        u.Name,
		CountryISO:                  u.CountryISO,
		Status:                      string(u.Status),
		IsVerified:                  u.IsVerified,
		IsAsterconsult:              u.IsAsterconsult,
		CreatedByEnterpriseID:       u.CreatedByEnterpriseID,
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
		EducationLevels:             nonNilStrings(u.EducationLevels),
		Campuses:                    campusesToDTO(u.Campuses),
		UniversityInfo:              u.UniversityInfo,
		Properties:                  u.Properties,
		Details:                     detailsToDTO(u.Details),
		CreatedAt:                   u.CreatedAt,
		UpdatedAt:                   u.UpdatedAt,
	}
}

func toListItem(u domain.University) UniversityListItem {
	return UniversityListItem{
		ID:              u.ID,
		Slug:            u.Slug,
		Name:            u.Name,
		CountryISO:      u.CountryISO,
		Status:          string(u.Status),
		IsVerified:      u.IsVerified,
		IsAsterconsult:  u.IsAsterconsult,
		LogoURL:         u.LogoURL,
		Website:         u.Website,
		EducationLevels: nonNilStrings(u.EducationLevels),
		OwnershipType:   u.Details.OwnershipType,
		CreatedAt:       u.CreatedAt,
	}
}

func toListResponse(r *port.ListResult) ListUniversitiesResponse {
	items := make([]UniversityListItem, 0, len(r.Items))
	for _, u := range r.Items {
		items = append(items, toListItem(u))
	}
	return ListUniversitiesResponse{
		Items:    items,
		Total:    r.Total,
		Page:     r.Page,
		PageSize: r.PageSize,
	}
}

// ---------- small converters ----------

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func campusesToDomain(in []CampusDTO) []domain.Campus {
	out := make([]domain.Campus, 0, len(in))
	for _, c := range in {
		out = append(out, domain.Campus{
			Name: c.Name, IsMain: c.IsMain, State: c.State, City: c.City, Area: c.Area,
		})
	}
	return out
}

func campusesToDTO(in []domain.Campus) []CampusDTO {
	out := make([]CampusDTO, 0, len(in))
	for _, c := range in {
		out = append(out, CampusDTO{
			Name: c.Name, IsMain: c.IsMain, State: c.State, City: c.City, Area: c.Area,
		})
	}
	return out
}

func detailsToDomain(d EnterpriseDetailsDTO) domain.EnterpriseDetails {
	return domain.EnterpriseDetails{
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

func detailsToDTO(d domain.EnterpriseDetails) EnterpriseDetailsDTO {
	return EnterpriseDetailsDTO{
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
