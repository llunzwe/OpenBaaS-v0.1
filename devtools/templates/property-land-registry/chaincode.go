// Package main implements a property land registry chaincode.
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

type LandRegistryChaincode struct{ contractapi.Contract }

type TitleDeed struct {
	DeedNumber string `json:"deed_number"`
	PropertyID string `json:"property_id"`
	OwnerID    string `json:"owner_id"`
	OwnerName  string `json:"owner_name"`
	AreaSqM    uint64 `json:"area_sq_m"`
	District   string `json:"district"`
	Province   string `json:"province"`
	SurveyDate string `json:"survey_date"`
	Status     string `json:"status"` // active, transferred, encumbered
	CreatedAt  string `json:"created_at"`
	TenantID   string `json:"tenant_id"`
}

type TransferRecord struct {
	DeedNumber   string `json:"deed_number"`
	FromOwnerID  string `json:"from_owner_id"`
	ToOwnerID    string `json:"to_owner_id"`
	ToOwnerName  string `json:"to_owner_name"`
	TransferDate string `json:"transfer_date"`
	ApprovedBy   string `json:"approved_by"`
}

func (c *LandRegistryChaincode) RegisterDeed(ctx contractapi.TransactionContextInterface, deedNumber, propertyID, ownerID, ownerName string, areaSqM uint64, district, province, surveyDate, tenantID string) error {
	if deedNumber == "" {
		return fmt.Errorf("deedNumber is required")
	}
	if propertyID == "" {
		return fmt.Errorf("propertyID is required")
	}
	if ownerID == "" {
		return fmt.Errorf("ownerID is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if err := assertRole(ctx, RoleRegistrar, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.deedExists(ctx, deedNumber)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("deed %s already exists", deedNumber)
	}

	createdAt, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	deed := TitleDeed{DeedNumber: deedNumber, PropertyID: propertyID, OwnerID: ownerID, OwnerName: ownerName, AreaSqM: areaSqM, District: district, Province: province, SurveyDate: surveyDate, Status: "active", CreatedAt: createdAt, TenantID: tenantID}
	data, err := json.Marshal(deed)
	if err != nil {
		return fmt.Errorf("marshal deed: %w", err)
	}
	if err := ctx.GetStub().PutState("DEED_"+deedNumber, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("DeedRegistered", data)
}

func (c *LandRegistryChaincode) TransferProperty(ctx contractapi.TransactionContextInterface, deedNumber, fromOwnerID, toOwnerID, toOwnerName, approvedBy string) error {
	if deedNumber == "" {
		return fmt.Errorf("deedNumber is required")
	}
	if fromOwnerID == "" {
		return fmt.Errorf("fromOwnerID is required")
	}
	if toOwnerID == "" {
		return fmt.Errorf("toOwnerID is required")
	}
	if err := assertRole(ctx, RoleRegistrar, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("DEED_" + deedNumber)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("deed not found")
	}
	var deed TitleDeed
	if err := json.Unmarshal(data, &deed); err != nil {
		return err
	}
	if deed.OwnerID != fromOwnerID {
		return fmt.Errorf("owner mismatch")
	}

	ts, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	deed.OwnerID = toOwnerID
	deed.OwnerName = toOwnerName
	deed.Status = "transferred"
	data, err = json.Marshal(deed)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("DEED_"+deedNumber, data); err != nil {
		return err
	}

	tr := TransferRecord{DeedNumber: deedNumber, FromOwnerID: fromOwnerID, ToOwnerID: toOwnerID, ToOwnerName: toOwnerName, TransferDate: ts, ApprovedBy: approvedBy}
	trData, err := json.Marshal(tr)
	if err != nil {
		return err
	}

	key, err := ctx.GetStub().CreateCompositeKey("TRANSFER", []string{deedNumber, tr.TransferDate})
	if err != nil {
		return fmt.Errorf("create composite key: %w", err)
	}
	if err := ctx.GetStub().PutState(key, trData); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("PropertyTransferred", trData)
}

func (c *LandRegistryChaincode) QueryDeed(ctx contractapi.TransactionContextInterface, deedNumber string) (*TitleDeed, error) {
	if deedNumber == "" {
		return nil, fmt.Errorf("deedNumber is required")
	}

	data, err := ctx.GetStub().GetState("DEED_" + deedNumber)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("deed not found")
	}
	var deed TitleDeed
	if err := json.Unmarshal(data, &deed); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, deed.TenantID); err != nil {
		return nil, err
	}
	return &deed, nil
}

func (c *LandRegistryChaincode) deedExists(ctx contractapi.TransactionContextInterface, deedNumber string) (bool, error) {
	data, err := ctx.GetStub().GetState("DEED_" + deedNumber)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func main() {
	cc, err := contractapi.NewChaincode(&LandRegistryChaincode{})
	if err != nil {
		panic(err)
	}
	if err := cc.Start(); err != nil {
		panic(err)
	}
}
