// Package main implements an educational credentials chaincode.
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

type CredentialsChaincode struct{ contractapi.Contract }

type Certificate struct {
	CertificateID string `json:"certificate_id"`
	StudentID     string `json:"student_id"`
	StudentName   string `json:"student_name"`
	InstitutionID string `json:"institution_id"`
	Programme     string `json:"programme"`
	Award         string `json:"award"` // certificate, diploma, degree, masters, doctorate
	YearAwarded   int    `json:"year_awarded"`
	Grade         string `json:"grade"`
	Status        string `json:"status"` // valid, revoked, superseded
	CreatedAt     string `json:"created_at"`
	TenantID      string `json:"tenant_id"`
}

func (c *CredentialsChaincode) IssueCertificate(ctx contractapi.TransactionContextInterface, certID, studentID, studentName, institutionID, programme, award, grade string, yearAwarded int, tenantID string) error {
	if certID == "" {
		return fmt.Errorf("certID is required")
	}
	if studentID == "" {
		return fmt.Errorf("studentID is required")
	}
	if institutionID == "" {
		return fmt.Errorf("institutionID is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if yearAwarded < 0 {
		return fmt.Errorf("yearAwarded must be non-negative")
	}
	if err := assertRole(ctx, RoleInstitution, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.certExists(ctx, certID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("certificate %s already exists", certID)
	}

	createdAt, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	cert := Certificate{CertificateID: certID, StudentID: studentID, StudentName: studentName, InstitutionID: institutionID, Programme: programme, Award: award, YearAwarded: yearAwarded, Grade: grade, Status: "valid", CreatedAt: createdAt, TenantID: tenantID}
	data, err := json.Marshal(cert)
	if err != nil {
		return fmt.Errorf("marshal certificate: %w", err)
	}
	if err := ctx.GetStub().PutState("CERT_"+certID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("CertificateIssued", data)
}

func (c *CredentialsChaincode) RevokeCertificate(ctx contractapi.TransactionContextInterface, certID, reason string) error {
	if certID == "" {
		return fmt.Errorf("certID is required")
	}
	if err := assertRole(ctx, RoleInstitution, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("CERT_" + certID)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("certificate not found")
	}
	var cert Certificate
	if err := json.Unmarshal(data, &cert); err != nil {
		return err
	}
	cert.Status = "revoked"
	data, err = json.Marshal(cert)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("CERT_"+certID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("CertificateRevoked", data)
}

func (c *CredentialsChaincode) VerifyCertificate(ctx contractapi.TransactionContextInterface, certID string) (*Certificate, error) {
	if certID == "" {
		return nil, fmt.Errorf("certID is required")
	}

	data, err := ctx.GetStub().GetState("CERT_" + certID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("certificate not found")
	}
	var cert Certificate
	if err := json.Unmarshal(data, &cert); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, cert.TenantID); err != nil {
		return nil, err
	}
	return &cert, nil
}

func (c *CredentialsChaincode) certExists(ctx contractapi.TransactionContextInterface, certID string) (bool, error) {
	data, err := ctx.GetStub().GetState("CERT_" + certID)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func main() {
	cc, err := contractapi.NewChaincode(&CredentialsChaincode{})
	if err != nil {
		panic(err)
	}
	if err := cc.Start(); err != nil {
		panic(err)
	}
}
