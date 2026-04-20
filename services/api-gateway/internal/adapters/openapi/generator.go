package openapi

import (
	"fmt"

	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
)

// Generator creates OpenAPI 3.0 specifications from chaincode metadata.
type Generator struct{}

// NewGenerator creates a new OpenAPI generator.
func NewGenerator() *Generator {
	return &Generator{}
}

// GenerateSpec builds an OpenAPI 3.0 spec for the given chaincode metadata.
func (g *Generator) GenerateSpec(channelID, chaincodeID string, meta *domain.ChaincodeMetadata) (*domain.OpenAPISpec, error) {
	spec := &domain.OpenAPISpec{
		OpenAPIVersion: "3.0.3",
		Title:          fmt.Sprintf("%s Chaincode API", chaincodeID),
		Description:    fmt.Sprintf("Auto-generated REST API for %s on channel %s", chaincodeID, channelID),
		Version:        meta.Version,
		Paths:          make([]domain.OpenAPIPath, 0, len(meta.Functions)),
		Schemas:        make([]domain.OpenAPISchema, 0, len(meta.Functions)*2),
		SecuritySchemes: map[string]interface{}{
			"bearerAuth": map[string]interface{}{
				"type":         "http",
				"scheme":       "bearer",
				"bearerFormat": "JWT",
			},
		},
	}

	for _, fn := range meta.Functions {
		path := domain.OpenAPIPath{
			Path:        fmt.Sprintf("/v1/{tenant}/channels/%s/chaincodes/%s/%s", channelID, chaincodeID, fn.Name),
			Method:      "POST",
			Summary:     fn.Description,
			OperationID: fmt.Sprintf("%s_%s", chaincodeID, fn.Name),
			Parameters: []domain.OpenAPIParameter{
				{
					Name:        "tenant",
					InLocation:  "path",
					Type:        "string",
					Required:    true,
					Description: "Tenant identifier",
				},
			},
		}

		if fn.IsQuery {
			path.Method = "GET"
			path.Path = fmt.Sprintf("/v1/{tenant}/channels/%s/chaincodes/%s/%s/query", channelID, chaincodeID, fn.Name)
		}

		// Request schema
		reqSchemaName := fmt.Sprintf("%sRequest", fn.Name)
		reqSchema := map[string]interface{}{
			"type": "object",
		}
		if len(fn.Parameters) > 0 {
			properties := make(map[string]interface{})
			var required []string
			for _, p := range fn.Parameters {
				properties[p.Name] = BuildJSONSchema(p)
				if p.Required {
					required = append(required, p.Name)
				}
			}
			reqSchema["properties"] = properties
			if len(required) > 0 {
				reqSchema["required"] = required
			}
		}
		spec.Schemas = append(spec.Schemas, domain.OpenAPISchema{
			Name:       reqSchemaName,
			JSONSchema: reqSchema,
		})
		path.RequestSchemaRef = "#/components/schemas/" + reqSchemaName

		// Response schema
		respSchemaName := fmt.Sprintf("%sResponse", fn.Name)
		respSchema := map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"result": map[string]interface{}{"type": "string"},
			},
		}
		spec.Schemas = append(spec.Schemas, domain.OpenAPISchema{
			Name:       respSchemaName,
			JSONSchema: respSchema,
		})
		path.ResponseSchemaRef = "#/components/schemas/" + respSchemaName

		spec.Paths = append(spec.Paths, path)
	}

	return spec, nil
}
