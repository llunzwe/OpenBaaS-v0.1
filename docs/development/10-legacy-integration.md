# Legacy Integration & External System Adapters

> **Document Type:** Integration Specification  
> **Audience:** Integration Engineers, Solution Architects, Tenant Developers  
> **Document Version:** 1.0  
> **Last Updated:** 2026-04-18

---

## Table of Contents

1. [Overview](#1-overview)
2. [Integration Patterns](#2-integration-patterns)
3. [Banking System Integration](#3-banking-system-integration)
4. [Mobile Money Integration](#4-mobile-money-integration)
5. [USSD Fallback](#5-ussd-fallback)
6. [Protocol Translation](#6-protocol-translation)
7. [Message Formats](#7-message-formats)
8. [Security Considerations](#8-security-considerations)
9. [Cross-References](#9-cross-references)

---

## 1. Overview

Businesses across all industries in Zimbabwe — from agriculture and logistics to healthcare and retail — operate a mix of modern and legacy systems. The Sovereign BaaS Kernel provides **optional, standardized adapters** for integration with existing ERP systems, supply chain platforms, payment processors, mobile money services, and USSD gateways. This document specifies the protocols, message formats, and security requirements for these integrations.

> **Note:** Banking and mobile money adapters are provided as **reference implementations** for organizations that require them. The platform itself is industry-agnostic and does not require financial integrations to operate.

**Key Principle:** Legacy systems should not require modification to integrate with the BaaS platform. The platform provides protocol translation and secure bridging.

---

## 2. Integration Patterns

### 2.1 Adapter Pattern

```
[Legacy System] → [Protocol Adapter] → [API Gateway] → [BaaS Platform]
                     (SOAP/ISO20022      (gRPC/REST
                      → REST/gRPC)        → Bridge)
```

### 2.2 Event-Driven Integration

```
[BaaS Platform] → [Event Adapter] → [Legacy System]
                     (NATS →          (Webhook/
                      Kafka bridge)     message queue)
```

### 2.3 File-Based Integration

```
[Legacy System] → [SFTP/MinIO] → [BaaS Ingestion] → [Blockchain]
                     (batch files)    (CSV/JSON
                                      parsing)
```

---

## 3. Banking & Payment System Integration (Optional)

### 3.1 ISO 20022 Support

For financial institutions and payment processors, the platform supports ISO 20022 message formats for inter-bank communication:

| Message Type | ISO 20022 Message | BaaS Mapping |
|-------------|-------------------|--------------|
| Credit Transfer | `pacs.008` | Chaincode `transfer` function |
| Direct Debit | `pacs.003` | Chaincode `debit` function |
| Statement | `camt.053` | Off-Chain Mirror query |
| Payment Status | `pacs.002` | Transaction status API |

### 3.2 SOAP Adapter

For legacy systems exposing SOAP endpoints:

```go
// SOAP → gRPC translation adapter
type SOAPAdapter struct {
    soapClient *soap.Client
    bridge     bridge.BridgeClient
}

func (a *SOAPAdapter) HandleCreditTransfer(ctx context.Context, soapReq *soap.CreditTransferRequest) error {
    // 1. Validate SOAP message signature
    // 2. Transform to BaaS protobuf
    grpcReq := translateSOAPToGRPC(soapReq)
    // 3. Submit via API Gateway
    return a.bridge.SubmitTransaction(ctx, grpcReq)
}
```

### 3.3 File-Based Batch Ingestion

For end-of-day batch files:

| File Format | Ingestion Method | Validation |
|-------------|-----------------|------------|
| CSV | MinIO drop + scheduled job | Schema validation; checksum verification |
| XML (ISO 20022) | SFTP + event-driven | XSD validation; digital signature check |
| Fixed-width | Custom parser | Field-level validation |

---

## 4. Mobile Money Integration

### 4.1 Mobile Money Adapters (Optional)

For businesses requiring mobile money integration, the Oracle Gateway provides dedicated adapters for Zimbabwe's mobile money platforms:

| Platform | Protocol | Authentication | Latency SLA |
|----------|----------|----------------|-------------|
| **EcoCash** | HTTPS REST + webhook | HMAC-SHA256 | < 2 seconds |
| **OneMoney** | HTTPS REST + webhook | HMAC-SHA256 | < 2 seconds |
| **Telecash** | HTTPS REST + webhook | ECDSA signature | < 2 seconds |

### 4.2 EcoCash Integration Protocol

```
[EcoCash Platform]
       |
       | HTTPS POST /v1/ingest/ecocash
       | X-Oracle-Signature: HMAC-SHA256(key, payload)
       | X-Oracle-Sequence: <monotonic>
       v
[Oracle Gateway] → Verify signature → Validate sequence
       |
       v
[Bridge] → Submit ORACLE_IN transaction
       |
       v
[Data Plane] → Order → Validate → Commit
       |
       v
[Off-Chain Mirror] → Available for queries
```

### 4.3 Mobile Money Message Format

```json
{
    "transaction_id": "ECO-20260418-001234",
    "sender_msisdn": "263712345678",
    "recipient_msisdn": "263778901234",
    "amount": 500.00,
    "currency": "ZWL",
    "timestamp": "2026-04-18T12:00:00Z",
    "reference": "Payment for invoice #1234",
    "wallet_type": "customer",
    "agent_code": "AGENT001"
}
```

### 4.4 Callback Confirmation

After blockchain commitment, the Oracle Gateway dispatches a callback:

```
POST https://ecocash.callback.url/confirm
Content-Type: application/json
X-BaaS-Signature: <ECDSA signature>

{
    "original_transaction_id": "ECO-20260418-001234",
    "blockchain_tx_id": "abc123...",
    "block_number": 45678,
    "status": "COMMITTED",
    "commitment_timestamp": "2026-04-18T12:00:02Z"
}
```

---

## 5. USSD Fallback

### 5.1 Offline Capability

For low-connectivity scenarios (critical for Zimbabwe's infrastructure), the platform supports USSD fallback:

```
[User] → Dials *123# on mobile
    |
    v
[USSD Gateway] → Collects menu input
    |
    v
[USSD Adapter] → Translates to blockchain transaction
    |
    v
[API Gateway] → Policy evaluation → Data Plane submission
    |
    v
[USSD Gateway] → Returns confirmation to user
```

### 5.2 USSD Transaction Flow

1. User dials USSD short code
2. USSD Gateway presents menu:
   ```
   1. Check Balance
   2. Send Money
   3. Pay Merchant
   ```
3. User selects option; inputs destination and amount
4. USSD Adapter constructs minimal transaction envelope
5. API Gateway evaluates policy (rate limits, value thresholds)
6. If allowed, transaction submitted to Data Plane
7. USSD session returns blockchain transaction reference

### 5.3 USSD Security

- USSD sessions are **session-bound** (no persistent tokens)
- PIN verification required for transactions > threshold
- Transaction amount limits strictly enforced (< 1,000 ZWL per USSD transaction)
- All USSD transactions logged with MSISDN and session ID

---

## 6. Protocol Translation

### 6.1 REST-to-gRPC

External consumers use REST; internal services use gRPC:

```
[External Consumer] → REST /v1/ecocash/transactions
       |
       v
[API Gateway REST Adapter]
       |
       v
[gRPC → Policy Engine]
       |
       v
[gRPC → Bridge → Data Plane]
```

### 6.2 GraphQL Federation (Future)

Planned capability for unified query across tenant channels:

```graphql
query {
    tenant(id: "ecocash") {
        transactions(last: 10) {
            tx_id
            amount
            status
            block {
                number
                timestamp
            }
        }
    }
}
```

---

## 7. Message Formats

### 7.1 Canonical Transaction Envelope

All external messages normalize to the internal envelope:

```protobuf
message CanonicalTransaction {
    string correlation_id = 1;
    string tenant_id = 2;
    string channel_id = 3;
    string chaincode_id = 4;
    string function = 5;
    repeated bytes args = 6;
    bytes transient_data = 7;  // Private data
    google.protobuf.Timestamp submitted_at = 8;
}
```

### 7.2 Error Translation

| Legacy Error | BaaS Error | HTTP Status |
|-------------|-----------|-------------|
| `InsufficientFunds` | `ENDORSEMENT_POLICY_FAILURE` | 400 |
| `InvalidAccount` | `INVALID_ARGUMENT` | 400 |
| `Timeout` | `DEADLINE_EXCEEDED` | 504 |
| `SystemUnavailable` | `UNAVAILABLE` | 503 |
| `Unauthorized` | `PERMISSION_DENIED` | 403 |

---

## 8. Security Considerations

### 8.1 Adapter Security

- All adapters run in isolated Kubernetes namespaces
- Adapter-to-legacy communication uses mTLS where supported
- Fallback to VPN tunnel for legacy systems without TLS
- API keys rotated every 90 days

### 8.2 Data Validation

- All incoming legacy messages validated against JSON Schema
- XML messages validated against XSD
- Strict input sanitization to prevent injection attacks
- Maximum payload size: 1 MB per message

### 8.3 Audit Requirements

- Every legacy integration request logged with:
  - Source system identifier
  - Original message hash
  - Translated transaction reference
  - Success/failure status
- Retention: 7 years
- Attested on BaaS System Channel

---

## 9. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Oracle Gateway | [../control-plane/05-oracle-gateway.md](../control-plane/05-oracle-gateway.md) | External data injection and adapters |
| API Gateway | [../control-plane/07-api-gateway.md](../control-plane/07-api-gateway.md) | External consumer entry point |
| Inter-Plane Communication | [03-inter-plane-communication.md](03-inter-plane-communication.md) | Protocol translation and contracts |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | Adapter deployment topology |
