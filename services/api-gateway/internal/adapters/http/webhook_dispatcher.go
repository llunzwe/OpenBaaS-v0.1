package http

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// WebhookDispatcher handles asynchronous webhook delivery with HMAC-SHA256 signing.
type WebhookDispatcher struct {
	queue   chan domain.WebhookEvent
	client  *http.Client
	logger  *slog.Logger
	workers int
}

// NewWebhookDispatcher creates a new dispatcher with the specified queue size and worker count.
func NewWebhookDispatcher(queueSize, workers int, logger *slog.Logger) (*WebhookDispatcher, error) {
	if logger == nil {
		return nil, fmt.Errorf("logger is required")
	}
	return &WebhookDispatcher{
		queue: make(chan domain.WebhookEvent, queueSize),
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					MinVersion: tls.VersionTLS12,
					// In production, configure custom CA pool or certificate pinning
					// via WEBHOOK_CA_CERT or WEBHOOK_PINNED_CERT env vars.
				},
			},
		},
		logger:  logger,
		workers: workers,
	}, nil
}

// Start begins processing the webhook queue.
func (d *WebhookDispatcher) Start(ctx context.Context) {
	for i := 0; i < d.workers; i++ {
		go d.worker(ctx, i)
	}
}

// Enqueue adds a webhook event to the dispatch queue.
func (d *WebhookDispatcher) Enqueue(event domain.WebhookEvent) {
	select {
	case d.queue <- event:
	default:
		d.logger.Warn("webhook queue full, dropping event", "event_type", event.EventType)
	}
}

func (d *WebhookDispatcher) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			d.logger.Info("webhook worker shutting down", "worker_id", id)
			return
		case event := <-d.queue:
			d.dispatch(ctx, event)
		}
	}
}

func (d *WebhookDispatcher) dispatch(ctx context.Context, event domain.WebhookEvent) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, event.URL, bytes.NewReader(event.Payload))
	if err != nil {
		d.logger.Error("failed to create webhook request", "error", err, "url", event.URL)
		return
	}

	deliveryID := generateDeliveryID()
	if deliveryID == "" {
		d.logger.Error("failed to generate delivery ID, aborting webhook delivery")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", event.EventType)
	req.Header.Set("X-Webhook-Delivery", deliveryID)

	for k, v := range event.Headers {
		req.Header.Set(k, v)
	}

	if event.Secret != "" {
		sig := computeHMACSHA256(event.Payload, event.Secret)
		req.Header.Set("X-Webhook-Signature", fmt.Sprintf("sha256=%s", sig))
	}

	resp, err := d.client.Do(req)
	if err != nil {
		d.logger.Error("webhook delivery failed", "url", event.URL, "error", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		d.logger.Info("webhook delivered", "url", event.URL, "status", resp.StatusCode)
	} else {
		d.logger.Warn("webhook delivery returned non-2xx", "url", event.URL, "status", resp.StatusCode)
	}
}

func computeHMACSHA256(payload []byte, secret string) string {
	h := hmac.New(sha256.New, crypto.DeriveWebhookKey(secret))
	_, _ = h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

func generateDeliveryID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand failure is catastrophic — log and return empty
		// The caller should check for empty and abort delivery
		return ""
	}
	return fmt.Sprintf("dlv-%s", hex.EncodeToString(b))
}
