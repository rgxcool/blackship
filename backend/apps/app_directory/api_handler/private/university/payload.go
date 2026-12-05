package privateuniversity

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
	Intakes                map[string]any   `json:"intakes,omitempty"`
	Profile                map[string]any   `json:"profile,omitempty"`
	Contract               map[string]any   `json:"contract,omitempty"`
	Documents              map[string]any   `json:"documents,omitempty"`
}
