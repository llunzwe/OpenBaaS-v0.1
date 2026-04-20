package main

import "time"

// Role definitions for mobile money reconciliation
type Role string

const (
	RoleMerchant            Role = "merchant"
	RoleProvider            Role = "provider"
	RoleAuditor             Role = "auditor"
	RoleRegulator           Role = "regulator"
	RoleMobileMoneyProvider Role = "mobile_money_provider"
)

// ReconciliationStatus represents the state of a transaction pair
type ReconciliationStatus string

const (
	StatusPending     ReconciliationStatus = "pending"
	StatusMatched     ReconciliationStatus = "matched"
	StatusDiscrepancy ReconciliationStatus = "discrepancy"
	StatusSettled     ReconciliationStatus = "settled"
)

// MobileTransaction represents a mobile money transaction
type MobileTransaction struct {
	TxID        string    `json:"txId"`
	PhoneNumber string    `json:"phoneNumber"`
	Amount      float64   `json:"amount"`
	Currency    string    `json:"currency"`
	ProviderRef string    `json:"providerRef"`
	Timestamp   time.Time `json:"timestamp"`
	MerchantID  string    `json:"merchantId"`
}

// LedgerEntry represents a merchant ledger entry
type LedgerEntry struct {
	EntryID     string    `json:"entryId"`
	MerchantID  string    `json:"merchantId"`
	Amount      float64   `json:"amount"`
	Currency    string    `json:"currency"`
	Reference   string    `json:"reference"`
	Timestamp   time.Time `json:"timestamp"`
	Description string    `json:"description"`
}

// ReconciliationRecord tracks the matching between mobile and ledger entries
type ReconciliationRecord struct {
	RecordID          string               `json:"recordId"`
	MobileTxID        string               `json:"mobileTxId"`
	LedgerEntryID     string               `json:"ledgerEntryId"`
	MobileAmount      float64              `json:"mobileAmount"`
	LedgerAmount      float64              `json:"ledgerAmount"`
	Difference        float64              `json:"difference"`
	Currency          string               `json:"currency"`
	Status            ReconciliationStatus `json:"status"`
	DiscrepancyReason string               `json:"discrepancyReason,omitempty"`
	TenantID          string               `json:"tenantId"`
	CreatedAt         time.Time            `json:"createdAt"`
	UpdatedAt         time.Time            `json:"updatedAt"`
}
