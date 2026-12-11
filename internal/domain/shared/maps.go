package shared

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
)

type Map map[string]any

func (r Map) Value() (driver.Value, error) {
	return json.Marshal(r)
}

func (r *Map) Scan(value any) error {
	b, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(b, &r)
}

func ScanInterfaceToMap(src interface{}) (map[string]interface{}, error) {
	if src != nil {
		configMap, ok := src.(map[string]interface{})
		if ok {
			return configMap, nil
		} else {
			var dst map[string]interface{}
			jsonStr := string(src.([]uint8))
			if jsonStr != "" {
				if err := json.Unmarshal([]byte(jsonStr), &dst); err != nil {
					return nil, err
				}
			}
			return dst, nil
		}
	}
	return nil, nil
}

func JSONStringToMap(input interface{}) (map[string]interface{}, error) {
	// Step 1: Assert input type
	jsonStr, ok := input.(string)
	if !ok {
		return nil, errors.New("input must be a JSON string")
	}

	if jsonStr == "" {
		return nil, errors.New("input JSON string is empty")
	}

	// Step 2: Decode JSON safely
	decoder := json.NewDecoder(bytes.NewBufferString(jsonStr))
	decoder.UseNumber() // safer for numbers (avoid float64 precision issues)

	var result map[string]interface{}
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Step 3: Ensure JSON is a single object (no trailing data)
	if decoder.More() {
		return nil, errors.New("invalid JSON: multiple JSON values found")
	}

	return result, nil
}
