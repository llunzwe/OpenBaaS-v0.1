// Package main implements a mobile money reconciliation chaincode.
//
// Matches transactions across EcoCash, OneMoney, and Telecash
// for regulatory reconciliation by the Reserve Bank of Zimbabwe.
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

// ReconciliationChaincode implements transaction matching.
type ReconciliationChaincode struct {
	contractapi.Contract
}

// MobileMoneyTransaction represents a single mobile money transfer.
type MobileMoneyTransaction struct {
	TransactionID    string `json:"transaction_id"`
	Provider         string `json:"provider"`         // ecocash, onemoney, telecash
	SenderMSISDN     string `json:"sender_msisdn"`
	ReceiverMSISDN   string `json:"receiver_msisdn"`
	AmountZwlCents   uint64 `json:"amount_zwl_cents"`
	Timestamp        string `json:"timestamp"`
	Reference        string `json:"reference"`
	Status           string `json:"status"`           // pending, matched, disputed, settled
	ReconciliationID string `json:"reconciliation_id,omitempty"`
	TenantID         string `json:"tenant_id"`
}

// ReconciliationBatch groups matched transactions for settlement.
type ReconciliationBatch struct {
	BatchID        string           `json:"batch_id"`
	ProviderPairs  []string         `json:"provider_pairs"`
	TransactionIDs []string         `json:"transaction_ids"`
	TotalAmountZwl uint64           `json:"total_amount_zwl_cents"`
	NetPositions   map[string]int64 `json:"net_positions"` // provider -> net amount
	Status         string           `json:"status"`        // open, approved, settled
	CreatedAt      string           `json:"created_at"`
	TenantID       string           `json:"tenant_id"`
}

// RecordTransaction stores a mobile money transaction.
func (c *ReconciliationChaincode) RecordTransaction(ctx contractapi.TransactionContextInterface, txID, provider, sender, receiver string, amountZwl uint64, reference, tenantID string) error {
	if txID == "" {
		return fmt.Errorf("txID is required")
	}
	if provider == "" {
		return fmt.Errorf("provider is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if err := assertRole(ctx, RoleMobileMoneyProvider, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.txExists(ctx, txID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("transaction %s already exists", txID)
	}

	ts, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	tx := MobileMoneyTransaction{
		TransactionID:  txID,
		Provider:       provider,
		SenderMSISDN:   sender,
		ReceiverMSISDN: receiver,
		AmountZwlCents: amountZwl,
		Timestamp:      ts,
		Reference:      reference,
		Status:         "pending",
		TenantID:       tenantID,
	}

	txJSON, err := json.Marshal(tx)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("TX_"+txID, txJSON); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("TransactionRecorded", txJSON)
}

// MatchTransaction marks a transaction as matched with a counterparty.
func (c *ReconciliationChaincode) MatchTransaction(ctx contractapi.TransactionContextInterface, txID, counterpartyTxID string) error {
	if txID == "" {
		return fmt.Errorf("txID is required")
	}
	if counterpartyTxID == "" {
		return fmt.Errorf("counterpartyTxID is required")
	}
	if err := assertRole(ctx, RoleMerchant, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("TX_" + txID)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("transaction %s not found", txID)
	}
	var tx MobileMoneyTransaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return err
	}
	tx.Status = "matched"
	tx.ReconciliationID = counterpartyTxID

	data, err = json.Marshal(tx)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("TX_"+txID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("TransactionMatched", data)
}

// DisputeTransaction flags a transaction for regulatory review.
func (c *ReconciliationChaincode) DisputeTransaction(ctx contractapi.TransactionContextInterface, txID, reason string) error {
	if txID == "" {
		return fmt.Errorf("txID is required")
	}
	if err := assertRole(ctx, RoleMerchant, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("TX_" + txID)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("transaction %s not found", txID)
	}
	var tx MobileMoneyTransaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return err
	}
	tx.Status = "disputed"

	data, err = json.Marshal(tx)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("TX_"+txID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("TransactionDisputed", data)
}

// QueryTransaction returns a single transaction.
func (c *ReconciliationChaincode) QueryTransaction(ctx contractapi.TransactionContextInterface, txID string) (*MobileMoneyTransaction, error) {
	if txID == "" {
		return nil, fmt.Errorf("txID is required")
	}
	if err := assertRole(ctx, RoleMerchant, RoleRegulator, RoleAuditor); err != nil {
		return nil, err
	}

	data, err := ctx.GetStub().GetState("TX_" + txID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("transaction %s not found", txID)
	}
	var tx MobileMoneyTransaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, tx.TenantID); err != nil {
		return nil, err
	}
	return &tx, nil
}

func (c *ReconciliationChaincode) txExists(ctx contractapi.TransactionContextInterface, txID string) (bool, error) {
	data, err := ctx.GetStub().GetState("TX_" + txID)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&ReconciliationChaincode{})
	if err != nil {
		panic(err)
	}
	if err := chaincode.Start(); err != nil {
		panic(err)
	}
}
