# Supply Chain Invoice Chaincode

Hyperledger Fabric chaincode for managing purchase orders, deliveries, and invoices.

## Roles

- `buyer` — places orders and processes payments
- `supplier` — fulfills orders and issues invoices
- `logistics` — handles shipment and delivery confirmation
- `auditor` — read access for compliance
- `regulator` — regulatory oversight

## Functions

| Function | Roles | Description |
|----------|-------|-------------|
| `CreatePurchaseOrder` | buyer, supplier, regulator | Create a new purchase order |
| `ConfirmDelivery` | buyer, supplier, regulator | Record delivery confirmation |
| `CreateInvoice` | supplier, regulator | Create an invoice for an order |
| `PayInvoice` | buyer, regulator | Record payment against an invoice |
| `QueryOrder` | any (same tenant) | Retrieve an order by ID |
| `QueryInvoice` | any (same tenant) | Retrieve an invoice by ID |

## Parameters

- `CreatePurchaseOrder(id, buyerID, supplierID string, totalZwl uint64, tenantID string) error`
- `ConfirmDelivery(orderID string) error`
- `CreateInvoice(id, orderID, supplierID string, amountZwl, taxZwl uint64, tenantID string) error`
- `PayInvoice(invoiceID, paymentRef string) error`
- `QueryOrder(orderID string) (*PurchaseOrder, error)`
- `QueryInvoice(invoiceID string) (*Invoice, error)`

## Events

- `OrderPlaced`
- `DeliveryConfirmed`
- `InvoiceIssued`
- `InvoicePaid`

## Testing

```bash
go test ./...
```
