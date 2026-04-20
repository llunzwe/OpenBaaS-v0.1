# Zimbabwe Developer Guide — Sovereign BaaS

## Quick Start

```bash
# Install the developer toolkit
go install github.com/sovereign-baas-kernel/devtools/cmd/baas-devtool@latest

# Scaffold a new project
baas-devtool init --template agricultural-provenance --name coffee-tracker
cd coffee-tracker

# Run tests
baas-devtool test

# Package for deployment
baas-devtool package --label coffee-tracker-v1.0

# Deploy to the platform
baas-devtool deploy --channel ecocash-channel --package coffee-tracker-v1.0.tar.gz
```

## Templates

| Template | Use Case | Category |
|----------|----------|----------|
| agricultural-provenance | Coffee, tea, tobacco tracking | Agriculture |
| supply-chain-invoice | PO, delivery notes, invoices | Logistics |
| mobile-money-reconciliation | EcoCash/OneMoney/Telecash matching | Fintech |
| property-land-registry | Title deeds and transfers | Government |
| educational-credentials | Academic certificate verification | Education |
| healthcare-patient-record | Medical records with consent | Healthcare |

## ZWL Currency Handling

All monetary amounts must be stored as **ZWL cents** (unsigned 64-bit integer) to avoid floating-point errors. Display formatting should convert to ZWL dollars at the presentation layer.

```go
// Good
amountZwlCents uint64 = 150000  // ZWL 1,500.00

// Bad
amountZwl float64 = 1500.00  // Risk of precision loss
```

## Regulatory Reporting Hooks

Chaincode events named `AUDIT_*` are automatically captured by the Compliance Engine:

```go
ctx.GetStub().SetEvent("AUDIT_LargeTransaction", payload)
```

Thresholds:
- Large transaction: > ZWL 1,000,000
- Sanctions match: immediate
- Daily aggregate: automatic

## Common Pitfalls

1. **Never store secrets in chaincode state** — use transient data
2. **Always validate MSP ID** — ensure caller belongs to expected organization
3. **Use idempotency keys** — prevent duplicate transaction submission
4. **Index composite keys** — enable efficient range queries
5. **Test with mock stub** — verify logic before deployment

## Troubleshooting

| Problem | Solution |
|---------|----------|
| `chaincode registration failed` | Check Docker daemon is running |
| `endorsement policy failure` | Ensure sufficient peers are online |
| `transaction timeout` | Increase timeout or check orderer connectivity |
| `MVCC_READ_CONFLICT` | Retry with updated read set |
