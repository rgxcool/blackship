package persistent

import (
	"bytes"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func recordIDColumn(table string) (string, error) {
	switch table {
	case "university":
		return "university_id", nil
	case "course":
		return "course_id", nil
	default:
		return "", fmt.Errorf("unsupported record table %q", table)
	}
}

func recordByID(tx *gorm.DB, table, id string) (map[string]any, error) {
	idColumn, err := recordIDColumn(table)
	if err != nil {
		return nil, err
	}
	var row map[string]any
	err = tx.Table(table).Where(idColumn+" = ?", id).Take(&row).Error
	if err != nil {
		return nil, err
	}
	return normalizeCopyRecord(table, row)
}

func lockedRecord(tx *gorm.DB, table, id string) (map[string]any, error) {
	idColumn, err := recordIDColumn(table)
	if err != nil {
		return nil, err
	}
	var row map[string]any
	err = tx.Table(table).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(idColumn+" = ?", id).Take(&row).Error
	if err != nil {
		return nil, err
	}
	return normalizeCopyRecord(table, row)
}

func normalizeRecord(row map[string]any) map[string]any {
	for key, value := range row {
		row[key] = normalizeRecordValue(value)
	}
	return row
}

func normalizeRecordValue(value any) any {
	switch v := value.(type) {
	case []byte:
		var decoded any
		decoder := json.NewDecoder(bytes.NewReader(v))
		decoder.UseNumber()
		if err := decoder.Decode(&decoded); err != nil {
			return string(v)
		}
		return normalizeRecordValue(decoded)
	case map[string]any:
		return normalizeRecord(v)
	case []any:
		for i := range v {
			v[i] = normalizeRecordValue(v[i])
		}
		return v
	default:
		return value
	}
}

func decodeRecord(body []byte) (map[string]any, error) {
	var row map[string]any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&row); err != nil {
		return nil, err
	}
	return normalizeRecord(row), nil
}

func recordString(row map[string]any, key string) string {
	value, _ := row[key].(string)
	return value
}

func recordStringPointer(value any) *string {
	text, ok := value.(string)
	if !ok || text == "" {
		return nil
	}
	return &text
}

func recordInt64(value any) int64 {
	switch n := value.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		parsed, _ := n.Int64()
		return parsed
	case string:
		parsed, _ := json.Number(n).Int64()
		return parsed
	default:
		return 0
	}
}
