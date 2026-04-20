// Package main implements an agricultural provenance chaincode.
//
// Tracks coffee, tea, and tobacco batches from farm to export,
// enabling ZimTrade export documentation and EU Deforestation Regulation compliance.
//
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// txTimestamp returns the deterministic transaction timestamp from the ordering service.
// This must be used instead of time.Now() to ensure deterministic execution across peers.
func txTimestamp(ctx contractapi.TransactionContextInterface) (string, error) {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", fmt.Errorf("get tx timestamp: %w", err)
	}
	return ts.AsTime().UTC().Format(time.RFC3339), nil
}

// ProvenanceChaincode implements the Fabric contract interface.
type ProvenanceChaincode struct {
	contractapi.Contract
}

// Batch represents an agricultural product batch.
type Batch struct {
	ID             string   `json:"id"`
	ProductType    string   `json:"product_type"`     // coffee, tea, tobacco
	FarmID         string   `json:"farm_id"`
	FarmerID       string   `json:"farmer_id"`
	QuantityKg     float64  `json:"quantity_kg"`
	Grade          string   `json:"grade"`
	Certifications []string `json:"certifications"`   // organic, fair_trade, rainforest
	CurrentStage   string   `json:"current_stage"`    // harvested, processed, graded, packed, exported
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
	GeoLocation    string   `json:"geo_location"`     // lat,long
	TenantID       string   `json:"tenant_id"`
}

// StageTransition records a movement between supply chain stages.
type StageTransition struct {
	BatchID   string `json:"batch_id"`
	FromStage string `json:"from_stage"`
	ToStage   string `json:"to_stage"`
	ActorID   string `json:"actor_id"`
	ActorRole string `json:"actor_role"` // farmer, processor, exporter, regulator
	Timestamp string `json:"timestamp"`
	Location  string `json:"location"`
	Notes     string `json:"notes"`
}

// InitLedger initializes the ledger with demo data.
func (c *ProvenanceChaincode) InitLedger(ctx contractapi.TransactionContextInterface) error {
	return nil
}

// CreateBatch registers a new agricultural batch.
func (c *ProvenanceChaincode) CreateBatch(ctx contractapi.TransactionContextInterface, id, productType, farmID, farmerID string, quantityKg float64, grade, geoLocation, tenantID string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if farmID == "" {
		return fmt.Errorf("farmID is required")
	}
	if farmerID == "" {
		return fmt.Errorf("farmerID is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if quantityKg < 0 {
		return fmt.Errorf("quantityKg must be non-negative")
	}
	if err := assertRole(ctx, RoleFarmer, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.batchExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("batch %s already exists", id)
	}

	createdAt, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	batch := Batch{
		ID:             id,
		ProductType:    productType,
		FarmID:         farmID,
		FarmerID:       farmerID,
		QuantityKg:     quantityKg,
		Grade:          grade,
		Certifications: []string{},
		CurrentStage:   "harvested",
		CreatedAt:      createdAt,
		UpdatedAt:      createdAt,
		GeoLocation:    geoLocation,
		TenantID:       tenantID,
	}

	batchJSON, err := json.Marshal(batch)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(id, batchJSON); err != nil {
		return err
	}

	// Emit event
	return ctx.GetStub().SetEvent("BatchCreated", batchJSON)
}

// TransitionStage moves a batch to the next supply chain stage.
func (c *ProvenanceChaincode) TransitionStage(ctx contractapi.TransactionContextInterface, batchID, toStage, actorID, actorRole, location, notes string) error {
	if batchID == "" {
		return fmt.Errorf("batchID is required")
	}
	if err := assertRole(ctx, RoleFarmer, RoleProcessor, RoleExporter, RoleRegulator); err != nil {
		return err
	}

	batchJSON, err := ctx.GetStub().GetState(batchID)
	if err != nil {
		return err
	}
	if batchJSON == nil {
		return fmt.Errorf("batch %s not found", batchID)
	}

	var batch Batch
	if err := json.Unmarshal(batchJSON, &batch); err != nil {
		return err
	}

	ts, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	transition := StageTransition{
		BatchID:   batchID,
		FromStage: batch.CurrentStage,
		ToStage:   toStage,
		ActorID:   actorID,
		ActorRole: actorRole,
		Timestamp: ts,
		Location:  location,
		Notes:     notes,
	}

	batch.CurrentStage = toStage
	batch.UpdatedAt = transition.Timestamp

	newBatchJSON, err := json.Marshal(batch)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(batchID, newBatchJSON); err != nil {
		return err
	}

	transitionJSON, err := json.Marshal(transition)
	if err != nil {
		return err
	}

	key, err := ctx.GetStub().CreateCompositeKey("TRANSITION", []string{batchID, transition.Timestamp})
	if err != nil {
		return fmt.Errorf("create composite key: %w", err)
	}
	if err := ctx.GetStub().PutState(key, transitionJSON); err != nil {
		return err
	}

	return ctx.GetStub().SetEvent("StageTransitioned", transitionJSON)
}

// AddCertification attaches a certification to a batch.
func (c *ProvenanceChaincode) AddCertification(ctx contractapi.TransactionContextInterface, batchID, certification string) error {
	if batchID == "" {
		return fmt.Errorf("batchID is required")
	}
	if certification == "" {
		return fmt.Errorf("certification is required")
	}
	if err := assertRole(ctx, RoleRegulator, RoleCertifier); err != nil {
		return err
	}

	batchJSON, err := ctx.GetStub().GetState(batchID)
	if err != nil {
		return err
	}
	if batchJSON == nil {
		return fmt.Errorf("batch %s not found", batchID)
	}

	var batch Batch
	if err := json.Unmarshal(batchJSON, &batch); err != nil {
		return err
	}

	batch.Certifications = append(batch.Certifications, certification)
	ts, err := txTimestamp(ctx)
	if err != nil {
		return err
	}
	batch.UpdatedAt = ts

	newBatchJSON, err := json.Marshal(batch)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(batchID, newBatchJSON); err != nil {
		return err
	}

	return ctx.GetStub().SetEvent("Certified", newBatchJSON)
}

// QueryBatch returns a single batch by ID.
func (c *ProvenanceChaincode) QueryBatch(ctx contractapi.TransactionContextInterface, batchID string) (*Batch, error) {
	if batchID == "" {
		return nil, fmt.Errorf("batchID is required")
	}

	batchJSON, err := ctx.GetStub().GetState(batchID)
	if err != nil {
		return nil, err
	}
	if batchJSON == nil {
		return nil, fmt.Errorf("batch %s not found", batchID)
	}

	var batch Batch
	if err := json.Unmarshal(batchJSON, &batch); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, batch.TenantID); err != nil {
		return nil, err
	}
	return &batch, nil
}

// QueryBatchHistory returns all stage transitions for a batch.
func (c *ProvenanceChaincode) QueryBatchHistory(ctx contractapi.TransactionContextInterface, batchID string) ([]StageTransition, error) {
	if batchID == "" {
		return nil, fmt.Errorf("batchID is required")
	}

	batchJSON, err := ctx.GetStub().GetState(batchID)
	if err != nil {
		return nil, err
	}
	if batchJSON == nil {
		return nil, fmt.Errorf("batch %s not found", batchID)
	}
	var batch Batch
	if err := json.Unmarshal(batchJSON, &batch); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, batch.TenantID); err != nil {
		return nil, err
	}

	resultsIterator, err := ctx.GetStub().GetStateByPartialCompositeKey("TRANSITION", []string{batchID})
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var transitions []StageTransition
	for resultsIterator.HasNext() {
		response, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}
		var t StageTransition
		if err := json.Unmarshal(response.Value, &t); err != nil {
			return nil, err
		}
		transitions = append(transitions, t)
	}
	return transitions, nil
}

func (c *ProvenanceChaincode) batchExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	batchJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, err
	}
	return batchJSON != nil, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&ProvenanceChaincode{})
	if err != nil {
		panic(err)
	}
	if err := chaincode.Start(); err != nil {
		panic(err)
	}
}
