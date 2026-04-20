package events

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/sovereign-baas-kernel/shared/go/pkg/observability"
)

var (
	publishLatency  = observability.NewHistogram("", "", "publish_latency_seconds", "Latency of publish operations in seconds.")
	publishFailures = observability.NewCounter("", "", "publish_failures_total", "Total number of publish failures.")
)

// Publisher is the port interface for publishing domain events.
type Publisher interface {
	Publish(ctx context.Context, subject string, payload []byte) error
	PublishCloudEvent(ctx context.Context, ce CloudEvent) error
}

// CloudEvent follows the CloudEvents 1.0 specification.
type CloudEvent struct {
	SpecVersion     string            `json:"specversion"`
	Type            string            `json:"type"`
	Source          string            `json:"source"`
	ID              string            `json:"id"`
	Time            time.Time         `json:"time"`
	DataContentType string            `json:"datacontenttype"`
	Data            []byte            `json:"data"`
	CorrelationID   string            `json:"baascorrelationid"`
	TenantID        string            `json:"baastenantid"`
}

// NATSPublisher implements Publisher using NATS JetStream.
type NATSPublisher struct {
	js     nats.JetStreamContext
	source string // SPIFFE ID of the publishing service
}

// NewNATSPublisher creates a new NATS event publisher.
func NewNATSPublisher(js nats.JetStreamContext, source string) *NATSPublisher {
	if js == nil {
		panic("events: jetstream context is nil")
	}
	return &NATSPublisher{js: js, source: source}
}

// Publish sends a raw message to a NATS subject.
func (p *NATSPublisher) Publish(ctx context.Context, subject string, payload []byte) error {
	ctx, span := observability.Tracer("events").Start(ctx, "NATSPublisher.Publish")
	defer span.End()

	start := time.Now()
	_, err := p.js.Publish(subject, payload)
	publishLatency.Observe(time.Since(start).Seconds())

	if err != nil {
		publishFailures.Inc()
		span.RecordError(err)
		return fmt.Errorf("nats publish failed: %w", err)
	}
	return nil
}

// PublishCloudEvent sends a CloudEvents-formatted message.
// The caller's CloudEvent struct is not mutated; a copy is made internally.
func (p *NATSPublisher) PublishCloudEvent(ctx context.Context, ce CloudEvent) error {
	ctx, span := observability.Tracer("events").Start(ctx, "NATSPublisher.PublishCloudEvent")
	defer span.End()

	// Make a copy to avoid mutating caller's data
	ceCopy := ce
	if ceCopy.ID == "" {
		ceCopy.ID = uuid.Must(uuid.NewV7()).String()
	}
	if ceCopy.Time.IsZero() {
		ceCopy.Time = time.Now().UTC()
	}
	if ceCopy.SpecVersion == "" {
		ceCopy.SpecVersion = "1.0"
	}
	if ceCopy.Source == "" {
		ceCopy.Source = p.source
	}
	if ceCopy.DataContentType == "" {
		ceCopy.DataContentType = "application/protobuf"
	}

	data, err := json.Marshal(ceCopy)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("cloud event marshal failed: %w", err)
	}

	start := time.Now()
	_, err = p.js.Publish(ceCopy.Type, data)
	publishLatency.Observe(time.Since(start).Seconds())

	if err != nil {
		publishFailures.Inc()
		span.RecordError(err)
		return fmt.Errorf("nats publish cloud event failed: %w", err)
	}
	return nil
}

// InMemoryPublisher is a test fake that records published events.
type InMemoryPublisher struct {
	mu       sync.Mutex
	Messages []PublishedMessage
}

// PublishedMessage records a single publish call.
type PublishedMessage struct {
	Subject string
	Payload []byte
}

// NewInMemoryPublisher creates a fake publisher for testing.
func NewInMemoryPublisher() *InMemoryPublisher {
	return &InMemoryPublisher{Messages: make([]PublishedMessage, 0)}
}

// Publish records the message in memory.
func (p *InMemoryPublisher) Publish(_ context.Context, subject string, payload []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Messages = append(p.Messages, PublishedMessage{Subject: subject, Payload: payload})
	return nil
}

// PublishCloudEvent records the cloud event in memory.
func (p *InMemoryPublisher) PublishCloudEvent(_ context.Context, ce CloudEvent) error {
	data, err := json.Marshal(ce)
	if err != nil {
		return fmt.Errorf("cloud event marshal failed: %w", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Messages = append(p.Messages, PublishedMessage{Subject: ce.Type, Payload: data})
	return nil
}
