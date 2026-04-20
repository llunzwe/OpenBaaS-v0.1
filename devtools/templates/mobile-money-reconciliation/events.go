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

type TransactionMatchedEvent struct {
	RecordID      string  `json:"recordId"`
	MobileTxID    string  `json:"mobileTxId"`
	LedgerEntryID string  `json:"ledgerEntryId"`
	Amount        float64 `json:"amount"`
}

type DiscrepancyFoundEvent struct {
	RecordID      string  `json:"recordId"`
	MobileTxID    string  `json:"mobileTxId"`
	LedgerEntryID string  `json:"ledgerEntryId"`
	Difference    float64 `json:"difference"`
	Reason        string  `json:"reason"`
}

type SettledEvent struct {
	RecordID      string  `json:"recordId"`
	MobileTxID    string  `json:"mobileTxId"`
	LedgerEntryID string  `json:"ledgerEntryId"`
	SettledAmount float64 `json:"settledAmount"`
}
