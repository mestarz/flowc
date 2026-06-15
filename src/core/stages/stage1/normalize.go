package stage1

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func readAgentJSONFiles(dir string, handle func([]byte) error) error {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("agent output directory has no json files: %s", dir)
	}
	sort.Strings(paths)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := handle(data); err != nil {
			return err
		}
	}
	return nil
}

func unmarshalAgentJSON(data string, out any) error {
	normalized, err := normalizeAgentJSON([]byte(data))
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, out)
}

func normalizeAgentJSON(data []byte) ([]byte, error) {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	normalizeJSONValue(value, "")
	return json.Marshal(value)
}

func normalizeJSONValue(value any, key string) {
	switch current := value.(type) {
	case map[string]any:
		for field, nested := range current {
			if field == "evidence" {
				current[field] = normalizeEvidenceValue(nested)
				normalizeJSONValue(current[field], field)
				continue
			}
			if field == "lines" {
				current[field] = normalizeLinesValue(nested)
				continue
			}
			normalizeJSONValue(nested, field)
		}
	case []any:
		for _, nested := range current {
			normalizeJSONValue(nested, key)
		}
	}
}

func normalizeEvidenceValue(value any) any {
	switch value.(type) {
	case map[string]any:
		return []any{value}
	default:
		return value
	}
}

func normalizeLinesValue(value any) any {
	switch current := value.(type) {
	case float64:
		return []any{current, current}
	case []any:
		if len(current) == 1 {
			return []any{current[0], current[0]}
		}
		return current
	default:
		return value
	}
}
