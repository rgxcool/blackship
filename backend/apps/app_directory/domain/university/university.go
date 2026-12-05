package university

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusPublished Status = "PUBLISHED"
)

func (s Status) IsValid() bool {
	return s == StatusDraft || s == StatusPublished
}

type Campus struct {
	Name   string `json:"name"`
	IsMain bool   `json:"is_main"`
	State  string `json:"state"`
	City   string `json:"city"`
	Area   string `json:"area"`
}
type EnterpriseDetails struct {
	OwnershipType          string // "dependent" or "direct"
	AgreementType          string
	MarqueeStatus          bool
	IsPublishToProviderHub bool
	Indirect               map[string]any
	DirectContract         map[string]any
	AgreementDetails       map[string]any
	MarqueeDetails         map[string]any
	Requirements           map[string]any
	EnglishRequirements    map[string]any
	FinancialRequirements  map[string]any
	KeyDates               []map[string]any
	Resources              []map[string]any
	CounsellingTerritories []string
	Contacts               []map[string]any
	Admission              map[string]any
	Intakes                map[string]any
	Profile                map[string]any
	Contract               map[string]any
	Documents              map[string]any
}
type University struct {
	ID                          string // empty until saved; the DB generates it
	CreatedByEnterpriseID       string
	CreatedByEnterpriseName     string
	CountryISO                  string
	IsAsterconsult              bool
	Name                        string
	MatchVersion                int16
	MatchKey                    string
	MatchText                   string
	Slug                        string
	UpdatedVersion              int64
	Status                      Status
	IsVerified                  bool
	LogoURL                     string
	Website                     string
	BasicDescription            string
	Email                       string
	Location                    string
	State                       string
	InstitutionServiceCountryID string
	InstitutionID               string
	DefaultDuration             string
	DefaultStayBackDuration     string
	EducationLevels             []string
	Campuses                    []Campus
	UniversityInfo              map[string]any
	Properties                  map[string]any

	Details EnterpriseDetails // the caller's private slice only

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time // nil = not deleted
}

func New(name, countryISO, createdBy string) (*University, error) {
	name = strings.TrimSpace(name)
	countryISO = strings.ToUpper(strings.TrimSpace(countryISO))
	createdBy = strings.TrimSpace(createdBy)

	if name == "" || len(countryISO) != 3 || createdBy == "" || len(createdBy) > 16 {
		return nil, ErrInvalidInput
	}

	return &University{
		Name:                  name,
		CountryISO:            countryISO,
		CreatedByEnterpriseID: createdBy,
		Status:                StatusDraft,
		MatchVersion:          CurrentMatchVersion,
		MatchText:             NormalizeName(name),
		MatchKey:              BuildMatchKey(CurrentMatchVersion, name, countryISO),
	}, nil
}

const CurrentMatchVersion int16 = 1

// NormalizeName lowercases, trims and collapses repeated spaces.
func NormalizeName(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(name)), " ")
}

// BuildMatchKey hashes the rule-set version, normalised name and country.
func BuildMatchKey(version int16, name, countryISO string) string {
	raw := fmt.Sprintf("%d|%s|%s", version, NormalizeName(name), strings.ToUpper(countryISO))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
