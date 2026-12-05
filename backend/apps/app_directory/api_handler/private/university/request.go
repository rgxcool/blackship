package privateuniversity

// ---------- create ----------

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

type CreateUniversityRequest struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16" doc:"Calling company's ID"`
	Body         CreateUniversityPayload
}

// ---------- update ----------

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

type UpdateUniversityRequest struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         UpdateUniversityPayload
}

// ---------- delete ----------

type DeleteUniversityByIDPayload struct {
	ID string `json:"id" minLength:"1" maxLength:"16"`
}

type DeleteUniversityByIDRequest struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16"`
	Body         DeleteUniversityByIDPayload
}

// ---------- get ----------

type GetUniversityByIDRequest struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	ID           string `query:"id" required:"true" minLength:"1" maxLength:"16"`
}

type GetUniversityBySlugRequest struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16"`
	Slug         string `query:"slug" required:"true" minLength:"1" maxLength:"255" doc:"Old slugs still work"`
}

// ---------- filter ----------

type FilterUniversityRequest struct {
	EnterpriseID   string `header:"X-Enterprise-ID" maxLength:"16" doc:"Optional; without it, only published universities are visible"`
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
