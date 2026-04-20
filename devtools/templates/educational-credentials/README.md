# Educational Credentials Chaincode

Hyperledger Fabric chaincode for issuing and verifying academic certificates.

## Roles

- `institution` — issues and revokes certificates
- `regulator` — regulatory oversight

## Functions

| Function | Roles | Description |
|----------|-------|-------------|
| `IssueCertificate` | institution, regulator | Issue a new academic certificate |
| `RevokeCertificate` | institution, regulator | Revoke an existing certificate |
| `VerifyCertificate` | any (same tenant) | Retrieve and verify a certificate by ID |

## Parameters

- `IssueCertificate(certID, studentID, studentName, institutionID, programme, award, grade string, yearAwarded int, tenantID string) error`
- `RevokeCertificate(certID, reason string) error`
- `VerifyCertificate(certID string) (*Certificate, error)`

## Events

- `CertificateIssued`
- `CertificateRevoked`

## Testing

```bash
go test ./...
```
