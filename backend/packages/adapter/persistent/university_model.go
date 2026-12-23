package persistent

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"models"
)

// jsonMap is a jsonb column keyed by enterprise ID:
// { "<enterprise_id>": <that enterprise's value> }
type jsonMap map[string]json.RawMessage

func (m jsonMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (m *jsonMap) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*m = jsonMap{}
		return nil
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("jsonMap: unsupported type %T", src)
	}
	return json.Unmarshal(raw, m)
}

// pick reads one enterprise's value out of a keyed map (zero value if missing).
func pick[T any](m jsonMap, enterpriseID string) T {
	var out T
	if raw, ok := m[enterpriseID]; ok {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

// put writes one enterprise's value into a keyed map, leaving other keys alone.
// A value the caller did not send (nil or "") keeps what is stored; {} and [] still clear it.
// Marshalling can't realistically fail here: the values come from JSON or basic types.
func put[T any](m jsonMap, enterpriseID string, v T) jsonMap {
	if m == nil {
		m = jsonMap{}
	}
	if b, err := json.Marshal(v); err == nil && string(b) != "null" && string(b) != `""` {
		m[enterpriseID] = b
	}
	return m
}

// jsonCol is a plain (not enterprise-keyed) jsonb column.
type jsonCol[T any] struct{ V T }

func (j jsonCol[T]) Value() (driver.Value, error) {
	b, err := json.Marshal(j.V)
	if err != nil {
		return nil, err
	}
	if string(b) == "null" { // nil slice/map: store the column's empty default
		if reflect.ValueOf(&j.V).Elem().Kind() == reflect.Slice {
			return "[]", nil
		}
		return "{}", nil
	}
	return string(b), nil
}

func (j *jsonCol[T]) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		return nil
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("jsonCol: unsupported type %T", src)
	}
	return json.Unmarshal(raw, &j.V)
}

type universityModel struct {
	ID                          string `gorm:"column:university_id;primaryKey;default:left(replace(gen_random_uuid()::text, '-', ''), 16)"`
	CreatedByEnterpriseID       *string
	CreatedByEnterpriseName     string
	CountryISO                  string
	IsAsterconsult              bool
	Name                        string
	MatchVersion                int16
	MatchKey                    string
	MatchText                   string
	Slug                        string
	UpdatedVersion              int64 `gorm:"column:updated_version;not null;default:1"`
	Status                      string
	IsVerified                  bool
	LogoURL                     *string
	Website                     *string
	BasicDescription            *string
	Email                       *string
	Location                    *string
	State                       *string
	InstitutionServiceCountryID *string
	InstitutionID               *string
	DefaultDuration             *string
	DefaultStayBackDuration     *string
	EducationLevels             pq.StringArray           `gorm:"type:text[]"`
	Campuses                    jsonCol[[]models.Campus] `gorm:"type:jsonb"`
	UniversityInfo              jsonCol[map[string]any]  `gorm:"type:jsonb"`
	Properties                  jsonCol[map[string]any]  `gorm:"type:jsonb"`

	// PRIVATE maps, keyed by enterprise ID
	OwnershipType          jsonMap `gorm:"type:jsonb"`
	AgreementType          jsonMap `gorm:"type:jsonb"`
	MarqueeStatus          jsonMap `gorm:"type:jsonb"`
	IsPublishToProviderHub jsonMap `gorm:"type:jsonb"`
	Indirect               jsonMap `gorm:"type:jsonb"`
	DirectContract         jsonMap `gorm:"type:jsonb"`
	AgreementDetails       jsonMap `gorm:"type:jsonb"`
	MarqueeDetails         jsonMap `gorm:"type:jsonb"`
	Requirements           jsonMap `gorm:"type:jsonb"`
	EnglishRequirements    jsonMap `gorm:"type:jsonb"`
	FinancialRequirements  jsonMap `gorm:"type:jsonb"`
	KeyDates               jsonMap `gorm:"type:jsonb"`
	Resources              jsonMap `gorm:"type:jsonb"`
	CounsellingTerritories jsonMap `gorm:"type:jsonb"`
	Contacts               jsonMap `gorm:"type:jsonb"`
	Admission              jsonMap `gorm:"type:jsonb"`
	Intakes                jsonMap `gorm:"type:jsonb"`
	Profile                jsonMap `gorm:"type:jsonb"`
	Contract               jsonMap `gorm:"type:jsonb"`
	Documents              jsonMap `gorm:"type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

func (universityModel) TableName() string { return "university" }

func toDomain(m universityModel, eid string) models.University {
	u := models.University{
		ID:                          m.ID,
		CreatedByEnterpriseID:       deref(m.CreatedByEnterpriseID),
		CreatedByEnterpriseName:     m.CreatedByEnterpriseName,
		CountryISO:                  m.CountryISO,
		IsAsterconsult:              m.IsAsterconsult,
		Name:                        m.Name,
		MatchVersion:                m.MatchVersion,
		MatchKey:                    m.MatchKey,
		MatchText:                   m.MatchText,
		Slug:                        m.Slug,
		UpdatedVersion:              m.UpdatedVersion,
		Status:                      models.Status(m.Status),
		IsVerified:                  m.IsVerified,
		LogoURL:                     deref(m.LogoURL),
		Website:                     deref(m.Website),
		BasicDescription:            deref(m.BasicDescription),
		Email:                       deref(m.Email),
		Location:                    deref(m.Location),
		State:                       deref(m.State),
		InstitutionServiceCountryID: deref(m.InstitutionServiceCountryID),
		InstitutionID:               deref(m.InstitutionID),
		DefaultDuration:             deref(m.DefaultDuration),
		DefaultStayBackDuration:     deref(m.DefaultStayBackDuration),
		EducationLevels:             []string(m.EducationLevels),
		Campuses:                    m.Campuses.V,
		UniversityInfo:              m.UniversityInfo.V,
		Properties:                  m.Properties.V,
		Details: models.EnterpriseDetails{
			OwnershipType:          pick[string](m.OwnershipType, eid),
			AgreementType:          pick[string](m.AgreementType, eid),
			MarqueeStatus:          pick[bool](m.MarqueeStatus, eid),
			IsPublishToProviderHub: pick[bool](m.IsPublishToProviderHub, eid),
			Indirect:               pick[map[string]any](m.Indirect, eid),
			DirectContract:         pick[map[string]any](m.DirectContract, eid),
			AgreementDetails:       pick[map[string]any](m.AgreementDetails, eid),
			MarqueeDetails:         pick[map[string]any](m.MarqueeDetails, eid),
			Requirements:           pick[map[string]any](m.Requirements, eid),
			EnglishRequirements:    pick[map[string]any](m.EnglishRequirements, eid),
			FinancialRequirements:  pick[map[string]any](m.FinancialRequirements, eid),
			KeyDates:               pick[[]map[string]any](m.KeyDates, eid),
			Resources:              pick[[]map[string]any](m.Resources, eid),
			CounsellingTerritories: pick[[]string](m.CounsellingTerritories, eid),
			Contacts:               pick[[]map[string]any](m.Contacts, eid),
			Admission:              pick[map[string]any](m.Admission, eid),
			Intakes:                pick[any](m.Intakes, eid),
			Profile:                pick[map[string]any](m.Profile, eid),
			Contract:               pick[map[string]any](m.Contract, eid),
			Documents:              pick[map[string]any](m.Documents, eid),
		},
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		u.DeletedAt = &t
	}
	return u
}

// base is the existing row when updating, or an empty model when creating.
func toModel(u *models.University, base universityModel, eid string) universityModel {
	m := base
	if base.UpdatedVersion < 1 {
		m.UpdatedVersion = 1
	} else {
		m.UpdatedVersion = base.UpdatedVersion + 1
	}

	m.ID = u.ID
	m.CreatedByEnterpriseID = nilIfEmpty(u.CreatedByEnterpriseID)
	m.CreatedByEnterpriseName = u.CreatedByEnterpriseName
	m.CountryISO = u.CountryISO
	if base.ID == "" {
		m.IsAsterconsult = u.IsAsterconsult
	}
	m.Name = u.Name
	m.MatchVersion = u.MatchVersion
	m.MatchKey = u.MatchKey
	m.MatchText = u.MatchText
	m.Slug = u.Slug
	m.Status = string(u.Status)
	m.IsVerified = u.IsVerified
	m.LogoURL = nilIfEmpty(u.LogoURL)
	m.Website = nilIfEmpty(u.Website)
	m.BasicDescription = nilIfEmpty(u.BasicDescription)
	m.Email = nilIfEmpty(u.Email)
	m.Location = nilIfEmpty(u.Location)
	m.State = nilIfEmpty(u.State)
	m.InstitutionServiceCountryID = nilIfEmpty(u.InstitutionServiceCountryID)
	m.InstitutionID = nilIfEmpty(u.InstitutionID)
	m.DefaultDuration = nilIfEmpty(u.DefaultDuration)
	m.DefaultStayBackDuration = nilIfEmpty(u.DefaultStayBackDuration)

	levels := u.EducationLevels
	if levels == nil {
		levels = []string{}
	}
	m.EducationLevels = pq.StringArray(levels)
	m.Campuses = jsonCol[[]models.Campus]{V: u.Campuses}
	m.UniversityInfo = jsonCol[map[string]any]{V: u.UniversityInfo}
	m.Properties = jsonCol[map[string]any]{V: u.Properties}

	d := u.Details
	m.OwnershipType = put(m.OwnershipType, eid, d.OwnershipType)
	m.AgreementType = put(m.AgreementType, eid, d.AgreementType)
	m.MarqueeStatus = put(m.MarqueeStatus, eid, d.MarqueeStatus)
	m.IsPublishToProviderHub = put(m.IsPublishToProviderHub, eid, d.IsPublishToProviderHub)
	m.Indirect = put(m.Indirect, eid, d.Indirect)
	m.DirectContract = put(m.DirectContract, eid, d.DirectContract)
	m.AgreementDetails = put(m.AgreementDetails, eid, d.AgreementDetails)
	m.MarqueeDetails = put(m.MarqueeDetails, eid, d.MarqueeDetails)
	m.Requirements = put(m.Requirements, eid, d.Requirements)
	m.EnglishRequirements = put(m.EnglishRequirements, eid, d.EnglishRequirements)
	m.FinancialRequirements = put(m.FinancialRequirements, eid, d.FinancialRequirements)
	m.KeyDates = put(m.KeyDates, eid, d.KeyDates)
	m.Resources = put(m.Resources, eid, d.Resources)
	m.CounsellingTerritories = put(m.CounsellingTerritories, eid, d.CounsellingTerritories)
	m.Contacts = put(m.Contacts, eid, d.Contacts)
	m.Admission = put(m.Admission, eid, d.Admission)
	m.Intakes = put(m.Intakes, eid, d.Intakes)
	m.Profile = put(m.Profile, eid, d.Profile)
	m.Contract = put(m.Contract, eid, d.Contract)
	m.Documents = put(m.Documents, eid, d.Documents)

	return m
}

// resyncChanges holds only the values a sync sent for a restored university.
// Everything else stays zero, which GORM's Updates leaves as stored.
func resyncChanges(u *models.University, old universityModel) universityModel {
	eid, d := u.CreatedByEnterpriseID, u.Details
	c := universityModel{
		LogoURL:          nilIfEmpty(u.LogoURL),
		Website:          nilIfEmpty(u.Website),
		BasicDescription: nilIfEmpty(u.BasicDescription),
		Email:            nilIfEmpty(u.Email),
		Location:         nilIfEmpty(u.Location),
		State:            nilIfEmpty(u.State),

		OwnershipType:          sent(old.OwnershipType, eid, d.OwnershipType),
		AgreementType:          sent(old.AgreementType, eid, d.AgreementType),
		MarqueeStatus:          sent(old.MarqueeStatus, eid, d.MarqueeStatus),
		IsPublishToProviderHub: sent(old.IsPublishToProviderHub, eid, d.IsPublishToProviderHub),
		Indirect:               sent(old.Indirect, eid, d.Indirect),
		DirectContract:         sent(old.DirectContract, eid, d.DirectContract),
		AgreementDetails:       sent(old.AgreementDetails, eid, d.AgreementDetails),
		MarqueeDetails:         sent(old.MarqueeDetails, eid, d.MarqueeDetails),
		Requirements:           sent(old.Requirements, eid, d.Requirements),
		EnglishRequirements:    sent(old.EnglishRequirements, eid, d.EnglishRequirements),
		FinancialRequirements:  sent(old.FinancialRequirements, eid, d.FinancialRequirements),
		KeyDates:               sent(old.KeyDates, eid, d.KeyDates),
		Resources:              sent(old.Resources, eid, d.Resources),
		CounsellingTerritories: sent(old.CounsellingTerritories, eid, d.CounsellingTerritories),
		Contacts:               sent(old.Contacts, eid, d.Contacts),
		Admission:              sent(old.Admission, eid, d.Admission),
		Intakes:                sent(old.Intakes, eid, d.Intakes),
		Profile:                sent(old.Profile, eid, d.Profile),
		Contract:               sent(old.Contract, eid, d.Contract),
		Documents:              sent(old.Documents, eid, d.Documents),
	}
	if len(u.EducationLevels) > 0 {
		c.EducationLevels = pq.StringArray(u.EducationLevels)
	}
	if len(u.Campuses) > 0 {
		c.Campuses = jsonCol[[]models.Campus]{V: u.Campuses}
	}
	return c
}

// sent puts one enterprise's value into a copy of the stored map, keeping other
// enterprises' keys. A value that was not sent gives nil, so the column is skipped.
func sent[T any](old jsonMap, enterpriseID string, v T) jsonMap {
	if reflect.ValueOf(&v).Elem().IsZero() {
		return nil
	}
	return put(maps.Clone(old), enterpriseID, v)
}
