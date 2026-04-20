package openapi_test

import (
	"testing"

	"github.com/sovereign-baas-kernel/services/api-gateway/internal/adapters/openapi"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
)

func TestGenerator_GenerateSpec(t *testing.T) {
	gen := openapi.NewGenerator()

	meta := &domain.ChaincodeMetadata{
		ChannelID:   "test-channel",
		ChaincodeID: "test-cc",
		Version:     "1.0.0",
		Functions: []domain.ChaincodeFunction{
			{
				Name:        "CreateAsset",
				Description: "Create an asset on the ledger",
				Parameters: []domain.FunctionParameter{
					{Name: "id", Type: "string", Description: "Unique asset ID", Required: true},
					{Name: "value", Type: "integer", Description: "Asset value", Required: false},
				},
				ReturnType: "string",
				IsQuery:    false,
			},
			{
				Name:        "ReadAsset",
				Description: "Read an asset from the ledger",
				Parameters: []domain.FunctionParameter{
					{Name: "id", Type: "string", Description: "Unique asset ID", Required: true},
				},
				ReturnType: "object",
				IsQuery:    true,
			},
		},
	}

	spec, err := gen.GenerateSpec("test-channel", "test-cc", meta)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if spec.OpenAPIVersion != "3.0.3" {
		t.Errorf("expected openapi version 3.0.3, got %s", spec.OpenAPIVersion)
	}
	if spec.Title != "test-cc Chaincode API" {
		t.Errorf("unexpected title: %s", spec.Title)
	}
	if len(spec.Paths) != 2 {
		t.Errorf("expected 2 paths, got %d", len(spec.Paths))
	}
	if len(spec.Schemas) != 4 {
		t.Errorf("expected 4 schemas, got %d", len(spec.Schemas))
	}
	if spec.SecuritySchemes == nil {
		t.Error("expected security schemes to be present")
	}
}

func TestBuildJSONSchema(t *testing.T) {
	tests := []struct {
		name     string
		param    domain.FunctionParameter
		wantType string
		wantFmt  string
	}{
		{"string", domain.FunctionParameter{Name: "name", Type: "string"}, "string", ""},
		{"integer", domain.FunctionParameter{Name: "count", Type: "int"}, "integer", ""},
		{"boolean", domain.FunctionParameter{Name: "active", Type: "bool"}, "boolean", ""},
		{"array", domain.FunctionParameter{Name: "items", Type: "[]string"}, "array", ""},
		{"object", domain.FunctionParameter{Name: "meta", Type: "map[string]string"}, "object", ""},
		{"date-time", domain.FunctionParameter{Name: "created_at", Type: "string"}, "string", "date-time"},
		{"uuid", domain.FunctionParameter{Name: "asset_id", Type: "string"}, "string", "uuid"},
		{"base64", domain.FunctionParameter{Name: "signature", Type: "bytes"}, "string", "base64"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := openapi.BuildJSONSchema(tt.param)
			if got := schema["type"]; got != tt.wantType {
				t.Errorf("expected type %s, got %v", tt.wantType, got)
			}
			if tt.wantFmt != "" {
				if got := schema["format"]; got != tt.wantFmt {
					t.Errorf("expected format %s, got %v", tt.wantFmt, got)
				}
			}
		})
	}
}
