package main

import "time"

// Role definitions for supply chain invoice
type Role string

const (
	RoleBuyer     Role = "buyer"
	RoleSupplier  Role = "supplier"
	RoleLogistics Role = "logistics"
	RoleAuditor   Role = "auditor"
	RoleRegulator Role = "regulator"
)

// OrderStatus represents the lifecycle of a purchase order
type OrderStatus string

const (
	StatusPlaced     OrderStatus = "placed"
	StatusShipped    OrderStatus = "shipped"
	StatusDelivered  OrderStatus = "delivered"
	StatusInvoiced   OrderStatus = "invoiced"
	StatusPaid       OrderStatus = "paid"
)

// OrderModel represents a buyer-supplier order
type OrderModel struct {
	OrderID       string        `json:"orderId"`
	BuyerID       string        `json:"buyerId"`
	SupplierID    string        `json:"supplierId"`
	Items         []OrderItemModel   `json:"items"`
	TotalAmount   float64       `json:"totalAmount"`
	Currency      string        `json:"currency"`
	Status        OrderStatus   `json:"status"`
	DeliveryNote  *DeliveryNote `json:"deliveryNote,omitempty"`
	Invoice       *InvoiceModel      `json:"invoice,omitempty"`
	TenantID      string        `json:"tenantId"`
	CreatedAt     time.Time     `json:"createdAt"`
	UpdatedAt     time.Time     `json:"updatedAt"`
}

// OrderItemModel represents a line item
type OrderItemModel struct {
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
}

// DeliveryNote captures shipment confirmation
type DeliveryNote struct {
	LogisticsProvider string    `json:"logisticsProvider"`
	TrackingNumber    string    `json:"trackingNumber"`
	DeliveredAt       time.Time `json:"deliveredAt"`
	ReceivedBy        string    `json:"receivedBy"`
}

// InvoiceModel captures billing details
type InvoiceModel struct {
	InvoiceNumber string    `json:"invoiceNumber"`
	IssuedAt      time.Time `json:"issuedAt"`
	DueDate       time.Time `json:"dueDate"`
	PaidAt        *time.Time `json:"paidAt,omitempty"`
	PaidAmount    float64   `json:"paidAmount"`
}
