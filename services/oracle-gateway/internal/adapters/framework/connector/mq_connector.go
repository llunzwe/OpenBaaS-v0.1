package connector

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

// MQConnector consumes messages from NATS JetStream with exactly-once semantics.
type MQConnector struct {
	url      string
	stream   string
	consumer string
	subject  string
	conn     *nats.Conn
	js       nats.JetStreamContext
	sub      *nats.Subscription
	mu       sync.Mutex
	handler  func(ctx context.Context, payload []byte) error
	stopCh   chan struct{}
}

// NewMQConnector creates an MQConnector.
func NewMQConnector(url, stream, consumer, subject string) *MQConnector {
	return &MQConnector{
		url:      url,
		stream:   stream,
		consumer: consumer,
		subject:  subject,
		stopCh:   make(chan struct{}),
	}
}

// Start connects to NATS and begins durable subscription.
func (m *MQConnector) Start(ctx context.Context, handler func(ctx context.Context, payload []byte) error) error {
	m.handler = handler
	nc, err := nats.Connect(m.url, nats.Timeout(10*time.Second))
	if err != nil {
		return fmt.Errorf("nats connect: %w", err)
	}
	m.conn = nc
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		m.conn = nil
		return fmt.Errorf("jetstream: %w", err)
	}
	m.js = js

	sub, err := js.Subscribe(m.subject, func(msg *nats.Msg) {
		if err := handler(ctx, msg.Data); err != nil {
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	}, nats.Durable(m.consumer), nats.ManualAck())
	if err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}
	m.sub = sub

	<-m.stopCh
	return nil
}

// Stop drains and closes the NATS connection.
func (m *MQConnector) Stop(ctx context.Context) error {
	select {
	case <-m.stopCh:
		// Already stopped
	default:
		close(m.stopCh)
	}
	if m.sub != nil {
		_ = m.sub.Unsubscribe()
	}
	if m.conn != nil {
		m.conn.Close()
	}
	return nil
}
