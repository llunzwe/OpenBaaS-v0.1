# Property Land Registry Chaincode

Hyperledger Fabric chaincode for managing land title deeds and property transfers.

## Roles

- `registrar` — registers deeds and processes transfers
- `regulator` — regulatory oversight

## Functions

| Function | Roles | Description |
|----------|-------|-------------|
| `RegisterDeed` | registrar, regulator | Register a new title deed |
| `TransferProperty` | registrar, regulator | Transfer property ownership |
| `QueryDeed` | any (same tenant) | Retrieve a deed by number |

## Parameters

- `RegisterDeed(deedNumber, propertyID, ownerID, ownerName string, areaSqM uint64, district, province, surveyDate, tenantID string) error`
- `TransferProperty(deedNumber, fromOwnerID, toOwnerID, toOwnerName, approvedBy string) error`
- `QueryDeed(deedNumber string) (*TitleDeed, error)`

## Events

- `DeedRegistered`
- `PropertyTransferred`

## Testing

```bash
go test ./...
```
