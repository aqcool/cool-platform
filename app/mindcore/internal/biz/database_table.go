package biz

import (
	"encoding/json"
)

// OnlineRecordsConfigKey stores published row data inside online_databases.config_json.
const OnlineRecordsConfigKey = "records"

func IsOnlineTableType(tableType int32) bool {
	return tableType == 1 // DATABASE_TABLE_TYPE_ONLINE
}

func ExtractOnlineRecords(configJSON string) []*DatabaseRecord {
	if configJSON == "" {
		return []*DatabaseRecord{}
	}
	var cfg map[string]json.RawMessage
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return []*DatabaseRecord{}
	}
	raw, ok := cfg[OnlineRecordsConfigKey]
	if !ok || len(raw) == 0 {
		return []*DatabaseRecord{}
	}
	var records []*DatabaseRecord
	if err := json.Unmarshal(raw, &records); err != nil {
		return []*DatabaseRecord{}
	}
	return records
}

func EmbedOnlineRecords(configJSON string, records []*DatabaseRecord) string {
	cfg := map[string]any{}
	if configJSON != "" {
		_ = json.Unmarshal([]byte(configJSON), &cfg)
	}
	cfg[OnlineRecordsConfigKey] = records
	data, err := json.Marshal(cfg)
	if err != nil {
		return configJSON
	}
	return string(data)
}

// MergeDatabaseRecords applies add/alter/delete patches to existing rows.
func MergeDatabaseRecords(existing []*DatabaseRecord, add, alter, toDelete []*DatabaseRecord) []*DatabaseRecord {
	byID := make(map[string]*DatabaseRecord, len(existing))
	for _, r := range existing {
		if r == nil || r.ID == "" {
			continue
		}
		byID[r.ID] = r
	}
	for _, r := range toDelete {
		if r != nil && r.ID != "" {
			delete(byID, r.ID)
		}
	}
	for _, r := range alter {
		if r != nil && r.ID != "" {
			byID[r.ID] = r
		}
	}
	for _, r := range add {
		if r == nil {
			continue
		}
		if r.ID != "" {
			byID[r.ID] = r
		}
	}
	merged := make([]*DatabaseRecord, 0, len(byID))
	for _, r := range byID {
		merged = append(merged, r)
	}
	return merged
}
