package framework

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Transformer provides common data transformation utilities for pipeline stages.
type Transformer struct{}

// NewTransformer creates a Transformer instance.
func NewTransformer() *Transformer {
	return &Transformer{}
}

// JSONPath performs a simple dot-notation lookup in a nested map.
// It does not implement the full JSONPath spec but covers the 80% use-case.
func (t *Transformer) JSONPath(data map[string]interface{}, path string) (interface{}, error) {
	if data == nil || path == "" {
		return nil, fmt.Errorf("nil data or empty path")
	}
	parts := strings.Split(path, ".")
	var current interface{} = data
	for _, part := range parts {
		if current == nil {
			return nil, fmt.Errorf("null intermediate at %q", part)
		}
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("expected map at %q", part)
		}
		current, ok = m[part]
		if !ok {
			return nil, fmt.Errorf("key %q not found", part)
		}
	}
	return current, nil
}

// XPath is a stub for XML XPath extraction.
func (t *Transformer) XPath(xmlData []byte, path string) (string, error) {
	if len(xmlData) == 0 || path == "" {
		return "", fmt.Errorf("empty xml or path")
	}
	return "", fmt.Errorf("XPath not implemented")
}

// RegExTransform applies a regular expression replacement.
func (t *Transformer) RegExTransform(input, pattern, replacement string) (string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", fmt.Errorf("invalid regex: %w", err)
	}
	return re.ReplaceAllString(input, replacement), nil
}

// MapFields renames fields according to the provided mapping.
func (t *Transformer) MapFields(src map[string]interface{}, mapping map[string]string) map[string]interface{} {
	if src == nil || mapping == nil {
		return src
	}
	out := make(map[string]interface{}, len(src))
	for k, v := range src {
		if newKey, ok := mapping[k]; ok {
			out[newKey] = v
		} else {
			out[k] = v
		}
	}
	return out
}

// CoerceType converts a value to the requested Go-like type name.
func (t *Transformer) CoerceType(value interface{}, targetType string) (interface{}, error) {
	switch strings.ToLower(targetType) {
	case "string":
		return fmt.Sprintf("%v", value), nil
	case "int":
		switch v := value.(type) {
		case int:
			return v, nil
		case float64:
			return int(v), nil
		case string:
			i, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("cannot coerce %q to int: %w", v, err)
			}
			return i, nil
		default:
			return nil, fmt.Errorf("cannot coerce %T to int", value)
		}
	case "float":
		switch v := value.(type) {
		case float64:
			return v, nil
		case int:
			return float64(v), nil
		case string:
			f, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, fmt.Errorf("cannot coerce %q to float: %w", v, err)
			}
			return f, nil
		default:
			return nil, fmt.Errorf("cannot coerce %T to float", value)
		}
	case "bool":
		switch v := value.(type) {
		case bool:
			return v, nil
		case string:
			b, err := strconv.ParseBool(v)
			if err != nil {
				return nil, fmt.Errorf("cannot coerce %q to bool: %w", v, err)
			}
			return b, nil
		default:
			return nil, fmt.Errorf("cannot coerce %T to bool", value)
		}
	default:
		return nil, fmt.Errorf("unsupported target type %q", targetType)
	}
}

// ToJSON serialises an interface{} to a JSON byte slice.
func (t *Transformer) ToJSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
