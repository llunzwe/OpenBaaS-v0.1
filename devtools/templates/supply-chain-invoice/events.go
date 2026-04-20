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

type OrderPlacedEvent struct {
	OrderID    string  `json:"orderId"`
	BuyerID    string  `json:"buyerId"`
	SupplierID string  `json:"supplierId"`
	TotalAmount float64 `json:"totalAmount"`
}

type DeliveryConfirmedEvent struct {
	OrderID    string `json:"orderId"`
	TrackingNumber string `json:"trackingNumber"`
}

type InvoicePaidEvent struct {
	OrderID    string  `json:"orderId"`
	InvoiceNumber string `json:"invoiceNumber"`
	PaidAmount float64 `json:"paidAmount"`
}
