package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// EventPayload is a generic wrapper for compliance engine mirroring
type EventPayload struct {
	EventType string      `json:"eventType"`
	TenantID  string      `json:"tenantId"`
	Payload   interface{} `json:"payload"`
}

func emitEvent(ctx contractapi.TransactionContextInterface, eventType, tenantID string, payload interface{}) error {
	ep := EventPayload{
		EventType: eventType,
		TenantID:  tenantID,
		Payload:   payload,
	}
	data, err := json.Marshal(ep)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}
	return ctx.GetStub().SetEvent(eventType, data)
}

// Event structs for strong typing

type BatchCreatedEvent struct {
	BatchID     string `json:"batchId"`
	ProductType string `json:"productType"`
	FarmID      string `json:"farmId"`
}

type StageTransitionedEvent struct {
	BatchID      string     `json:"batchId"`
	FromStage    BatchStage `json:"fromStage"`
	ToStage      BatchStage `json:"toStage"`
	Actor        string     `json:"actor"`
}

type CertifiedEvent struct {
	BatchID         string `json:"batchId"`
	CertificationType string `json:"certificationType"`
	Issuer          string `json:"issuer"`
}
