package persistent

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	"models"

	"gorm.io/gorm"
)

const (
	actionCreate = "CREATE"
	actionUpdate = "UPDATE"
	actionDelete = "DELETE"
	actionCopy   = "COPY"
)

// For GORM. Call these only with a transaction.
func gormSnapshot(tx *gorm.DB, table, id string) (*string, error) {
	row, err := lockedRecord(tx, table, id)
	if isNoRows(err) {
		return nil, nil // the write itself reports "not found"
	}
	if err != nil {
		return nil, err
	}
	old, err := json.Marshal(row)
	if err != nil {
		return nil, err
	}
	snapshot := string(old)
	return &snapshot, nil
}

func gormLog(tx *gorm.DB, table, id, action string, old *string, actor string, platform bool) error {
	current, err := recordByID(tx, table, id)
	if isNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if action == actionUpdate && old == nil {
		return nil
	}

	var before map[string]any
	if old != nil {
		before, err = decodeRecord([]byte(*old))
		if err != nil {
			return err
		}
	}
	changes := map[string]change{}
	for field, value := range current {
		if slices.Contains(auditIgnoredColumns, field) {
			continue
		}
		previous, exists := before[field]
		if old == nil {
			if action == actionCreate {
				changes[field] = change{New: value}
			}
			continue
		}
		if !exists || !reflect.DeepEqual(previous, value) {
			changes[field] = change{Old: previous, New: value}
		}
	}
	if action == actionUpdate && len(changes) == 0 {
		return nil
	}

	who := models.ActorFrom(tx.Statement.Context)
	if who.IsAdmin {
		actor, platform = "", true
	}
	logAction := action
	if who.BulkImport && action != actionDelete {
		logAction = "IMPORT"
	}
	changeJSON, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	var actorEnterpriseName string
	if actor != "" {
		if err := tx.Table("enterprise").Select("name").Where("enterprise_id = ?", actor).
			Scan(&actorEnterpriseName).Error; err != nil {
			return err
		}
	}
	log := directoryLogModel{
		EntityType: table, EntityID: id,
		UniversityID: recordString(current, "university_id"),
		Action: logAction, Version: recordInt64(current["updated_version"]),
		OwnerEnterpriseID: recordStringPointer(current["created_by_enterprise_id"]),
		ActorEnterpriseID: stringPointer(actor), ActorEnterpriseName: stringPointer(actorEnterpriseName),
		ActorIsPlatform: platform, ActorUserName: stringPointer(who.Name),
		ActorEmail: stringPointer(who.Email), ActorAvatar: stringPointer(who.Avatar),
		Changes: jsonCol[json.RawMessage]{V: changeJSON},
	}
	return tx.Create(&log).Error
}

var auditIgnoredColumns = []string{"created_at", "updated_at", "updated_version", "match_key", "match_text"}

func stringPointer(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}
