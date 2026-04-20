// Package main implements a supply chain invoice chaincode.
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

type SupplyChainChaincode struct{ contractapi.Contract }

type PurchaseOrder struct {
	ID         string `json:"id"`
	BuyerID    string `json:"buyer_id"`
	SupplierID string `json:"supplier_id"`
	Items      []Item `json:"items"`
	TotalZwl   uint64 `json:"total_zwl_cents"`
	Status     string `json:"status"` // placed, confirmed, delivered, invoiced, paid
	CreatedAt  string `json:"created_at"`
	TenantID   string `json:"tenant_id"`
}

type Item struct {
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Quantity     int    `json:"quantity"`
	UnitPriceZwl uint64 `json:"unit_price_zwl_cents"`
}

type Invoice struct {
	ID         string `json:"id"`
	OrderID    string `json:"order_id"`
	SupplierID string `json:"supplier_id"`
	AmountZwl  uint64 `json:"amount_zwl_cents"`
	TaxZwl     uint64 `json:"tax_zwl_cents"`
	Status     string `json:"status"` // issued, paid, disputed
	PaymentRef string `json:"payment_ref"`
	CreatedAt  string `json:"created_at"`
	TenantID   string `json:"tenant_id"`
}

func (c *SupplyChainChaincode) CreatePurchaseOrder(ctx contractapi.TransactionContextInterface, id, buyerID, supplierID string, totalZwl uint64, tenantID string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if buyerID == "" {
		return fmt.Errorf("buyerID is required")
	}
	if supplierID == "" {
		return fmt.Errorf("supplierID is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if err := assertRole(ctx, RoleBuyer, RoleSupplier, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.orderExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("order %s already exists", id)
	}

	createdAt, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	po := PurchaseOrder{ID: id, BuyerID: buyerID, SupplierID: supplierID, TotalZwl: totalZwl, Status: "placed", CreatedAt: createdAt, TenantID: tenantID}
	data, err := json.Marshal(po)
	if err != nil {
		return fmt.Errorf("marshal order: %w", err)
	}
	if err := ctx.GetStub().PutState("PO_"+id, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("OrderPlaced", data)
}

func (c *SupplyChainChaincode) ConfirmDelivery(ctx contractapi.TransactionContextInterface, orderID string) error {
	if orderID == "" {
		return fmt.Errorf("orderID is required")
	}
	if err := assertRole(ctx, RoleBuyer, RoleSupplier, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("PO_" + orderID)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("order not found")
	}
	var po PurchaseOrder
	if err := json.Unmarshal(data, &po); err != nil {
		return err
	}
	po.Status = "delivered"
	data, err = json.Marshal(po)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("PO_"+orderID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("DeliveryConfirmed", data)
}

func (c *SupplyChainChaincode) CreateInvoice(ctx contractapi.TransactionContextInterface, id, orderID, supplierID string, amountZwl, taxZwl uint64, tenantID string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if orderID == "" {
		return fmt.Errorf("orderID is required")
	}
	if supplierID == "" {
		return fmt.Errorf("supplierID is required")
	}
	if tenantID == "" {
		return fmt.Errorf("tenantID is required")
	}
	if err := assertRole(ctx, RoleSupplier, RoleRegulator); err != nil {
		return err
	}

	exists, err := c.invoiceExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("invoice %s already exists", id)
	}

	createdAt, err := txTimestamp(ctx)
	if err != nil {
		return err
	}

	inv := Invoice{ID: id, OrderID: orderID, SupplierID: supplierID, AmountZwl: amountZwl, TaxZwl: taxZwl, Status: "issued", CreatedAt: createdAt, TenantID: tenantID}
	data, err := json.Marshal(inv)
	if err != nil {
		return fmt.Errorf("marshal invoice: %w", err)
	}
	if err := ctx.GetStub().PutState("INV_"+id, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("InvoiceIssued", data)
}

func (c *SupplyChainChaincode) PayInvoice(ctx contractapi.TransactionContextInterface, invoiceID, paymentRef string) error {
	if invoiceID == "" {
		return fmt.Errorf("invoiceID is required")
	}
	if paymentRef == "" {
		return fmt.Errorf("paymentRef is required")
	}
	if err := assertRole(ctx, RoleBuyer, RoleRegulator); err != nil {
		return err
	}

	data, err := ctx.GetStub().GetState("INV_" + invoiceID)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("invoice not found")
	}
	var inv Invoice
	if err := json.Unmarshal(data, &inv); err != nil {
		return err
	}
	inv.Status = "paid"
	inv.PaymentRef = paymentRef
	data, err = json.Marshal(inv)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState("INV_"+invoiceID, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("InvoicePaid", data)
}

func (c *SupplyChainChaincode) QueryOrder(ctx contractapi.TransactionContextInterface, orderID string) (*PurchaseOrder, error) {
	if orderID == "" {
		return nil, fmt.Errorf("orderID is required")
	}

	data, err := ctx.GetStub().GetState("PO_" + orderID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("order not found")
	}
	var po PurchaseOrder
	if err := json.Unmarshal(data, &po); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, po.TenantID); err != nil {
		return nil, err
	}
	return &po, nil
}

func (c *SupplyChainChaincode) QueryInvoice(ctx contractapi.TransactionContextInterface, invoiceID string) (*Invoice, error) {
	if invoiceID == "" {
		return nil, fmt.Errorf("invoiceID is required")
	}

	data, err := ctx.GetStub().GetState("INV_" + invoiceID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("invoice not found")
	}
	var inv Invoice
	if err := json.Unmarshal(data, &inv); err != nil {
		return nil, err
	}
	if err := assertTenantScope(ctx, inv.TenantID); err != nil {
		return nil, err
	}
	return &inv, nil
}

func (c *SupplyChainChaincode) orderExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	data, err := ctx.GetStub().GetState("PO_" + id)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func (c *SupplyChainChaincode) invoiceExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	data, err := ctx.GetStub().GetState("INV_" + id)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func main() {
	cc, err := contractapi.NewChaincode(&SupplyChainChaincode{})
	if err != nil {
		panic(err)
	}
	if err := cc.Start(); err != nil {
		panic(err)
	}
}
