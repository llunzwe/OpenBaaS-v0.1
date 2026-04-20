package openapi

import (
	"strings"

	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
)

// BuildJSONSchema constructs a JSON Schema fragment from a function parameter.
func BuildJSONSchema(param domain.FunctionParameter) map[string]interface{} {
	schema := map[string]interface{}{
		"description": param.Description,
	}

	switch strings.ToLower(param.Type) {
	case "string":
		schema["type"] = "string"
	case "int", "int32", "int64", "integer", "uint", "uint32", "uint64":
		schema["type"] = "integer"
	case "bool", "boolean":
		schema["type"] = "boolean"
	case "array", "slice":
		schema["type"] = "array"
	case "object", "map", "struct":
		schema["type"] = "object"
	default:
		if strings.HasPrefix(param.Type, "[]") {
			schema["type"] = "array"
			itemType := strings.TrimPrefix(param.Type, "[]")
			schema["items"] = map[string]interface{}{"type": mapJSONType(itemType)}
		} else if strings.HasPrefix(param.Type, "map[") {
			schema["type"] = "object"
			schema["additionalProperties"] = map[string]interface{}{"type": "string"}
		} else {
			schema["type"] = "string"
		}
	}

	if format := inferFormat(param); format != "" {
		schema["format"] = format
	}

	return schema
}

func mapJSONType(t string) string {
	switch strings.ToLower(t) {
	case "int", "int32", "int64", "integer", "uint", "uint32", "uint64":
		return "integer"
	case "bool", "boolean":
		return "boolean"
	case "string":
		return "string"
	default:
		return "string"
	}
}

func inferFormat(param domain.FunctionParameter) string {
	nameLower := strings.ToLower(param.Name)
	typeLower := strings.ToLower(param.Type)

	if strings.Contains(nameLower, "time") || strings.Contains(nameLower, "date") || strings.HasSuffix(nameLower, "_at") {
		return "date-time"
	}
	if strings.Contains(nameLower, "id") && typeLower == "string" {
		return "uuid"
	}
	if strings.Contains(nameLower, "signature") || strings.Contains(nameLower, "hash") || strings.Contains(nameLower, "cert") || typeLower == "bytes" || strings.HasPrefix(typeLower, "[]byte") {
		return "base64"
	}
	return ""
}
