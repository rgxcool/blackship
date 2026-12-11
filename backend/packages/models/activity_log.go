package models

import (
	"encoding/json"
	"time"
)

type ActivityLog struct {
	ID                int64           `json:"id"`
	EntityType        string          `json:"entity_type"`
	EntityID          string          `json:"entity_id"`
	Action            string          `json:"action"`
	ActorEnterpriseID string          `json:"actor_enterprise_id,omitempty"`
	ActorName         string          `json:"actor_name"`
	ActorIsPlatform   bool            `json:"actor_is_platform"`
	ActorEmail        string          `json:"actor_email,omitempty"`
	ActorAvatar       string          `json:"actor_avatar,omitempty"`
	TargetName        string          `json:"target_name"`
	PartnerName       string          `json:"partner_name,omitempty"`
	UniversityID      string          `json:"university_id"`
	UniversityName    string          `json:"university_name,omitempty"`
	Changes           json.RawMessage `json:"changes"`
	ChangedAt         time.Time       `json:"changed_at"`
}

type ActivityLogFilter struct {
	EntityType string
	Action     string
	Enterprise string
	StartDate  string
	EndDate    string
	Page       int
	Limit      int
}
