# Agricultural Provenance Chaincode

Hyperledger Fabric chaincode for tracking coffee, tea, and tobacco batches from farm to export.

## Roles

- `farmer` — creates batches and manages harvesting
- `processor` — handles washing, drying, and processing
- `exporter` — manages export logistics
- `regulator` — issues certifications and audits
- `certifier` — attaches quality/regulatory certifications

## Functions

| Function | Roles | Description |
|----------|-------|-------------|
| `InitLedger` | any | Initialize the ledger with demo data |
| `CreateBatch` | farmer, regulator | Register a new agricultural batch |
| `TransitionStage` | farmer, processor, exporter, regulator | Move batch to next lifecycle stage |
| `AddCertification` | regulator, certifier | Attach quality/regulatory certifications |
| `QueryBatch` | any (same tenant) | Retrieve a single batch by ID |
| `QueryBatchHistory` | any (same tenant) | Retrieve all stage transitions for a batch |

## Parameters

- `CreateBatch(id, productType, farmID, farmerID string, quantityKg float64, grade, geoLocation, tenantID string) error`
- `TransitionStage(batchID, toStage, actorID, actorRole, location, notes string) error`
- `AddCertification(batchID, certification string) error`
- `QueryBatch(batchID string) (*Batch, error)`
- `QueryBatchHistory(batchID string) ([]StageTransition, error)`

## Events

- `BatchCreated`
- `StageTransitioned`
- `Certified`

## Testing

```bash
go test ./...
```
