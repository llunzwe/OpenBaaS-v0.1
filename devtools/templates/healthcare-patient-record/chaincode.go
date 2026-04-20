// Package main implements a healthcare patient record chaincode.
//
// Manages medical records with patient consent, supporting
// MoHCC interoperability and HIPAA-style access controls.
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

type HealthcareChaincode struct{ contractapi.Contract }

type PatientRecord struct {
	RecordID      string   `json:"record_id"`
	PatientID     string   `json:"patient_id"`
	PatientName   string   `json:"patient_name"`
	ProviderID    string   `json:"provider_id"`
	Diagnosis     string   `json:"diagnosis"`
	Treatment     string   `json:"treatment"`
	Medications   []string `json:"medications"`
	VisitDate     string   `json:"visit_date"`
	ConsentStatus string   `json:"consent_status"` // granted, revoked, expired
	CreatedAt     string   `json:"created_at"`
	TenantID      string   `json:"tenant_id"`
}

func (c *HealthcareChaincode) CreateRecord(ctx contractapi.TransactionContextInterface, recordID, patientID, patientName, providerID, diagnosis, treatment, visitDate string, medications []string, tenantID string) error {
	if recordID == "" {
		return fmt.Errorf("recordID is required")
	}
	if patientID == "" {
		return fmt.Errorf("patientID is required")
	}
	if providerID == "" {
		return fmt.Errorf("providerID is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if err := assertRole(ctx, RoleHealthcareProvider, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.recordExists(ctx, recordID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("record %s already exists", recordID)
	}

	createdAt, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	rec := PatientRecord{RecordID: recordID, PatientID: patientID, PatientName: patientName, ProviderID: providerID, Diagnosis: diagnosis, Treatment: treatment, Medications: medications, VisitDate: visitDate, ConsentStatus: "granted", CreatedAt: createdAt, TenantID: tenantID}
	data, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("marshal record: %w", err)
	}
	if err := ctx.GetStub().PutState("RECORD_"+recordID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("RecordCreated", data)
}

func (c *HealthcareChaincode) RevokeConsent(ctx contractapi.TransactionContextInterface, recordID string) error {
	if recordID == "" {
		return fmt.Errorf("recordID is required")
	}
	if err := assertRole(ctx, RoleHealthcareProvider, RolePatient, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("RECORD_" + recordID)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("record not found")
	}
	var rec PatientRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return err
	}
	rec.ConsentStatus = "revoked"
	data, err = json.Marshal(rec)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("RECORD_"+recordID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("ConsentRevoked", data)
}

func (c *HealthcareChaincode) QueryRecord(ctx contractapi.TransactionContextInterface, recordID string) (*PatientRecord, error) {
	if recordID == "" {
		return nil, fmt.Errorf("recordID is required")
	}

	data, err := ctx.GetStub().GetState("RECORD_" + recordID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("record not found")
	}
	var rec PatientRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, err
	}
	if rec.ConsentStatus != "granted" {
		return nil, fmt.Errorf("patient consent revoked or expired")
	}
	if err := assertTenantScope(ctx, rec.TenantID); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (c *HealthcareChaincode) recordExists(ctx contractapi.TransactionContextInterface, recordID string) (bool, error) {
	data, err := ctx.GetStub().GetState("RECORD_" + recordID)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func main() {
	cc, err := contractapi.NewChaincode(&HealthcareChaincode{})
	if err != nil {
		panic(err)
	}
	if err := cc.Start(); err != nil {
		panic(err)
	}
}
