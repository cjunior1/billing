---
title: "ADR-0003: NATS JetStream as the Message Broker"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["messaging", "nats", "jetstream", "event-driven", "infrastructure"]
supersedes: ""
superseded_by: ""
---

# ADR-0003: NATS JetStream as the Message Broker

## Status

Accepted

## Context

The platform is event-driven: usage events flow from the Ingress Service to the Pricing Engine asynchronously. The messaging layer must satisfy:

- **At-least-once delivery**: events must not be lost if the Pricing Engine crashes mid-processing
- **High throughput**: the broker must sustain tens of thousands of messages/second without becoming a bottleneck
- **Durable consumers**: the Pricing Engine must resume from its last acknowledged position after a restart
- **Multiple topics**: `events.raw`, `events.billed`, `events.dlq` with independent consumer groups
- **Operational simplicity**: the broker should be deployable as a single binary with minimal configuration for the MVP
- **Explicit acknowledgment**: messages must only be removed from the queue after the consumer explicitly acknowledges them

## Decision

**NATS JetStream** is the message broker for all inter-service communication. The stream is named `EVENTS` and covers subjects `events.raw`, `events.billed`, and `events.dlq`. All consumers use `AckExplicit` policy. The Pricing Engine uses a durable consumer named `pricing-engine`.

NATS is deployed as a single node for MVP (with JetStream enabled via `-js` flag). The client library is `nats-io/nats.go v1.36.0`.

## Consequences

### Positive

- **POS-001**: NATS JetStream provides persistent message storage with at-least-once delivery guarantees, preventing event loss on consumer crashes.
- **POS-002**: NATS is a single Go binary with no external dependencies (no ZooKeeper, no JVM), making local development and deployment significantly simpler than Kafka.
- **POS-003**: `AckExplicit` policy ensures messages are only removed from the stream after the Pricing Engine explicitly acknowledges them, enabling safe retry on failure.
- **POS-004**: NATS supports millions of messages/second on commodity hardware, well above the platform's target throughput.
- **POS-005**: The Go client library (`nats.go`) is maintained by the NATS team and has first-class JetStream support.

### Negative

- **NEG-001**: NATS JetStream is less battle-tested in large-scale financial systems than Kafka. Operational expertise is less widely available.
- **NEG-002**: Single-node NATS has no replication for MVP — a NATS crash causes message unavailability until restart. Clustering must be added before production.
- **NEG-003**: NATS does not provide a built-in schema registry or message schema enforcement (unlike Kafka with Confluent Schema Registry). Schema validation is the responsibility of the Ingress Service.

## Alternatives Considered

### Apache Kafka

- **ALT-001**: **Description**: Industry-standard distributed log with strong durability guarantees, consumer groups, and a rich ecosystem (Kafka Streams, ksqlDB, Schema Registry).
- **ALT-002**: **Rejection Reason**: Kafka requires ZooKeeper (or KRaft in newer versions), making local development significantly heavier. Operational complexity is disproportionate for MVP scope. Kafka's Go client (`confluent-kafka-go`) has CGo dependencies that complicate cross-compilation.

### RabbitMQ

- **ALT-003**: **Description**: Mature AMQP broker with flexible routing, dead-letter queues, and broad language support.
- **ALT-004**: **Rejection Reason**: RabbitMQ's message model (push-based, broker-managed queues) is less suited for high-throughput event streaming than a log-based system. JetStream's consumer offset model is a better fit for the replay and DLQ requirements.

### Redis Streams

- **ALT-005**: **Description**: Redis 5+ includes a persistent log data structure (XADD/XREAD) that could serve as a lightweight message broker.
- **ALT-006**: **Rejection Reason**: Redis is already used as the caching layer. Mixing caching and messaging in the same Redis instance creates operational coupling. Redis Streams lack the consumer group durability and monitoring capabilities of a dedicated broker.

## Implementation Notes

- **IMP-001**: The NATS stream `EVENTS` must be created with `RetentionPolicy: WorkQueuePolicy` for `events.raw` (each message consumed once) and `LimitsPolicy` for `events.billed` (multiple consumers may read).
- **IMP-002**: The Pricing Engine durable consumer `pricing-engine` must be created with `DeliverAll` start policy on first run and `DeliverLastPerSubject` on restart.
- **IMP-003**: Before production, NATS must be deployed as a 3-node cluster with JetStream replication factor ≥ 2.
- **IMP-004**: Success criterion: zero message loss under Pricing Engine restart scenarios, verified by integration tests that kill the engine mid-batch and confirm all events are eventually processed.

## References

- **REF-001**: [spec: 02-ingress-service/requirements.md — REQ-06: NATS Event Envelope](./../.kiro/specs/02-ingress-service/requirements.md)
- **REF-002**: [spec: 03-pricing-engine/requirements.md — REQ-01: NATS Subscription & Worker Pool](./../.kiro/specs/03-pricing-engine/requirements.md)
- **REF-003**: [NATS JetStream Documentation](https://docs.nats.io/nats-concepts/jetstream)
- **REF-004**: PRD RNF-01 — Arquitetura Orientada a Eventos
