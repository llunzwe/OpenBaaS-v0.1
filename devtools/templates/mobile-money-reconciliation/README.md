# Mobile Money Reconciliation Chaincode

Hyperledger Fabric chaincode for reconciling mobile money transactions across providers.

## Roles

- `merchant` — matches and disputes transactions
- `provider` — records mobile transactions (legacy alias)
- `auditor` — read access for compliance
- `regulator` — regulatory oversight
- `mobile_money_provider` — records mobile money transactions

## Functions

| Function | Roles | Description |
|----------|-------|-------------|
| `RecordTransaction` | mobile_money_provider, regulator | Store a mobile money transaction |
| `MatchTransaction` | merchant, regulator | Mark a transaction as matched |
| `DisputeTransaction` | merchant, regulator | Flag a transaction for regulatory review |
| `QueryTransaction` | merchant, regulator, auditor | Retrieve a single transaction |

## Parameters

- `RecordTransaction(txID, provider, sender, receiver string, amountZwl uint64, reference, tenantID string) error`
- `MatchTransaction(txID, counterpartyTxID string) error`
- `DisputeTransaction(txID, reason string) error`
- `QueryTransaction(txID string) (*MobileMoneyTransaction, error)`

## Events

- `TransactionRecorded`
- `TransactionMatched`
- `TransactionDisputed`

## Testing

```bash
go test ./...
```
