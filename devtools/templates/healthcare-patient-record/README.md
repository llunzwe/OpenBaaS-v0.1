# Healthcare Patient Record Chaincode

Hyperledger Fabric chaincode for managing patient medical records with consent controls.

## Roles

- `healthcare_provider` — creates and manages records
- `patient` — can revoke consent
- `regulator` — regulatory oversight

## Functions

| Function | Roles | Description |
|----------|-------|-------------|
| `CreateRecord` | healthcare_provider, regulator | Create a new patient medical record |
| `RevokeConsent` | healthcare_provider, patient, regulator | Revoke consent for a record |
| `QueryRecord` | any (same tenant, consent granted) | Retrieve a patient record by ID |

## Parameters

- `CreateRecord(recordID, patientID, patientName, providerID, diagnosis, treatment, visitDate string, medications []string, tenantID string) error`
- `RevokeConsent(recordID string) error`
- `QueryRecord(recordID string) (*PatientRecord, error)`

## Events

- `RecordCreated`
- `ConsentRevoked`

## Testing

```bash
go test ./...
```
