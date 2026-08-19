package execution

import (
	"encoding/json"
	"fmt"
)

func MarshalRecord(record Record) ([]byte, error) { return json.Marshal(record) }

func UnmarshalRecord(data []byte) (Record, error) {
	var record Record
	if len(data) == 0 {
		return record, fmt.Errorf("empty execution record")
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return record, fmt.Errorf("decode execution record: %w", err)
	}
	if record.ID == "" {
		return record, fmt.Errorf("execution record id is required")
	}
	if record.Chain == "" {
		return record, fmt.Errorf("execution record chain is required")
	}
	return record, nil
}

func MarshalNode(record NodeRecord) ([]byte, error) { return json.Marshal(record) }

func UnmarshalNode(data []byte) (NodeRecord, error) {
	var record NodeRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return record, err
	}
	if record.Node == "" {
		return record, fmt.Errorf("node record name is required")
	}
	return record, nil
}
