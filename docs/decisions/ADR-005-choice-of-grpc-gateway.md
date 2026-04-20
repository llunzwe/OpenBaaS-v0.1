# ADR-005: Choice of gRPC Gateway over REST Direct Exposure

> **Status:** Accepted  
> **Date:** 2024-05-01  
> **Deciders:** Platform Architecture Team, API Design Lead  
> **Affected:** Control Plane — API Gateway, all services

---

## Context

The platform must expose APIs to external consumers (tenant developers, mobile apps, regulator portals) while internal services communicate efficiently. We needed to decide the primary protocol for external and internal APIs.

## Decision

- **Internal services** (Control Plane ↔ Control Plane, Control Plane → Bridge) communicate via **gRPC with protobuf contracts**
- **External consumers** communicate via **REST/JSON through the API Gateway**, which translates to gRPC internally
- **Streaming use cases** (block events, Oracle bidirectional) use **gRPC streaming** end-to-end

## Consequences

### Positive
- **Contract-first development** — Protobuf definitions in `api/` are the single source of truth
- **Type safety** — Generated code prevents serialization mismatches across Go, Rust, and Python
- **Performance** — gRPC over HTTP/2 provides multiplexing, header compression, and binary serialization
- **Streaming support** — Native server-side, client-side, and bidirectional streaming
- **Ecosystem maturity** — Excellent tooling (buf, protoc, Tonic, grpcio)
- **Backward compatibility** — Protobuf field numbering enables schema evolution

### Negative
- **Human readability** — Protobuf is not human-readable like JSON (mitigated by REST gateway for debugging)
- **Browser support** — gRPC requires gRPC-Web proxy for browser clients (mitigated by API Gateway)
- **Load balancer complexity** — HTTP/2 requires L4 or HTTP/2-aware L7 load balancing

## Why Not REST Everywhere?

| Concern | REST | gRPC |
|---------|------|------|
| Latency (hot path) | Higher (text serialization) | Lower (binary + HTTP/2) |
| Streaming | SSE/WebSockets (complex) | Native |
| Code generation | OpenAPI (optional) | Mandatory (type-safe) |
| Schema evolution | Breaking changes common | Backward compatible by design |
| Cross-language | JSON parsing | Generated types |

## REST Gateway Pattern

```
[External Consumer] → REST/JSON
       |
       v
[API Gateway] → gRPC/Protobuf translation
       |
       v
[Internal Services] → gRPC
```

## Alternatives Considered

| Alternative | Pros | Cons | Verdict |
|-------------|------|------|---------|
| **REST everywhere** | Universal compatibility; simple debugging | Slow hot path; no native streaming; schema drift | Rejected — performance and type safety critical |
| **GraphQL everywhere** | Flexible queries; reduced over-fetching | Complexity; N+1 query risk; immature for financial systems | Rejected — too complex for current needs; federation planned for future |
| **Apache Thrift** | Similar to gRPC; multi-language | Smaller ecosystem; less tooling | Rejected — gRPC ecosystem superior |

## Notes

- Protobuf versioning strategy: `v1` until breaking change requires `v2`
- `buf` used for linting and breaking change detection in CI
- API Gateway provides REST OpenAPI spec auto-generated from protobuf
