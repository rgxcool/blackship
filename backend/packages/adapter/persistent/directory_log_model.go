package persistent

import (
	"encoding/json"
	"time"
)

type directoryLogModel struct {
	ID                  int64                    `gorm:"column:log_id;primaryKey"`
	EntityType          string                   `gorm:"column:entity_type"`
	EntityID            string                   `gorm:"column:entity_id"`
	UniversityID        string                   `gorm:"column:university_id"`
	Action              string                   `gorm:"column:action"`
	Version             int64                    `gorm:"column:version"`
	OwnerEnterpriseID   *string                  `gorm:"column:owner_enterprise_id"`
	ActorEnterpriseID   *string                  `gorm:"column:actor_enterprise_id"`
	ActorEnterpriseName *string                  `gorm:"column:actor_enterprise_name"`
	ActorIsPlatform     bool                     `gorm:"column:actor_is_platform"`
	ActorUserName       *string                  `gorm:"column:actor_user_name"`
	ActorEmail          *string                  `gorm:"column:actor_email"`
	ActorAvatar         *string                  `gorm:"column:actor_avatar"`
	Changes             jsonCol[json.RawMessage] `gorm:"column:changes;type:jsonb"`
	ChangedAt           time.Time                `gorm:"column:changed_at;default:now()"`
}

func (directoryLogModel) TableName() string { return "directory_log" }
