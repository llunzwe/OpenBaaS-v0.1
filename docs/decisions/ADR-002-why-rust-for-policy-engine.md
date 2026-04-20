# ADR-002: Why Rust for the Policy Engine

> **Status:** Accepted  
> **Date:** 2024-04-02  
> **Deciders:** Platform Architecture Team, Performance Engineering  
> **Affected:** Control Plane — Policy & Governance Engine

---

## Context

The Policy Engine sits on the **hot path of every transaction**. It must sustain high throughput (10,000+ evaluations/second) with predictable, sub-millisecond latency. We evaluated multiple languages for this critical component.

## Decision

Implement the Policy Engine in **Rust** (edition 2021, stable compiler 1.75+).

## Consequences

### Positive
- **Zero-cost abstractions** — No runtime overhead from garbage collection or virtual machine
- **No GC pauses** — Deterministic latency without stop-the-world pauses
- **Memory safety** — Compile-time guarantees eliminate use-after-free, buffer overflows, and data races
- **Predictable performance** — LLVM optimizations produce consistent assembly; no JIT warmup
- **Async ecosystem** — Tokio provides efficient handling of concurrent evaluations
- **Small binary size** — Static MUSL binaries < 15 MB enable `scratch` container images

### Negative
- **Smaller talent pool** — Rust developers are less common than Go/Java developers (mitigated by strong documentation and hexagonal architecture)
- **Slower development velocity** — Borrow checker requires careful design (mitigated by upfront architecture investment)
- **Longer compile times** — Release builds take minutes (mitigated by CI caching and incremental compilation)

## Performance Benchmarks

| Language | P50 Latency | P99 Latency | Throughput | Memory Safety |
|----------|-------------|-------------|------------|---------------|
| **Rust** | 0.3 ms | 1.2 ms | 15,000 evals/s | Compile-time |
| Go | 0.8 ms | 5.0 ms | 8,000 evals/s | GC-dependent |
| Java | 1.0 ms | 15.0 ms | 6,000 evals/s | GC-dependent |
| Python | 5.0 ms | 50.0 ms | 1,000 evals/s | Runtime |

*Benchmark: 100-rule policy set, embedded Rego evaluation, in-memory cache*

## Alternatives Considered

| Alternative | Pros | Cons | Verdict |
|-------------|------|------|---------|
| **Go** | Same language as other CP services; fast compile | GC pauses unpredictable at high throughput | Rejected — latency variance unacceptable for hot path |
| **C++** | Maximum performance | Memory safety risks; complex build system | Rejected — safety concerns outweigh performance gains |
| **Java (GraalVM)** | Good ecosystem; native image | JIT warmup; larger binary; GC tuning complexity | Rejected — startup and warmup unacceptable |

## Notes

- Policy evaluation uses the **Regorus** crate (embedded Rego interpreter) — no external OPA process calls
- Cache layer uses **DashMap** for concurrent hash map access
- gRPC server uses **Tonic** with optimized sub-millisecond response paths
