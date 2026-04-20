// Package webhook provides regulatory webhook dispatch for audit notifications.
//
// Events are pushed to auditor-registered HTTPS endpoints with HMAC-SHA256
// signature verification and exponential backoff retry.
//
// ISO/IEC 27001: Cryptographic controls — message integrity
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DeadLetterRepository persists dead-letter notifications and supports retry polling.
type DeadLetterRepository interface {
	Write(ctx context.Context, dl *DeadLetter) error
	ListReadyForRetry(ctx context.Context, limit int) ([]DeadLetter, error)
	Delete(ctx context.Context, entryID string) error
}

// noopDeadLetterRepo discards dead letters (default if no repository configured).
type noopDeadLetterRepo struct{}

func (noopDeadLetterRepo) Write(context.Context, *DeadLetter) error { return nil }
func (noopDeadLetterRepo) ListReadyForRetry(context.Context, int) ([]DeadLetter, error) {
	return nil, nil
}
func (noopDeadLetterRepo) Delete(context.Context, string) error { return nil }

// Dispatcher sends webhook notifications to regulatory audit endpoints.
type Dispatcher struct {
	client  *http.Client
	logger  *slog.Logger
	queue   chan Notification
	workers int
	dlqRepo DeadLetterRepository
}

// Notification represents an audit webhook payload.
type Notification struct {
	ID        string
	URL       string
	EventType string
	Payload   []byte
	Secret    string
	Retries   int
}

// DeadLetter represents a notification that exhausted all retries.
type DeadLetter struct {
	Notification
	EntryID    string
	FailedAt   time.Time
	Reason     string
	StatusCode int
}

// NewDispatcher creates a new webhook dispatcher.
func NewDispatcher(queueSize, workers int, logger *slog.Logger) *Dispatcher {
	return &Dispatcher{
		client:  &http.Client{Timeout: 30 * time.Second},
		logger:  logger,
		queue:   make(chan Notification, queueSize),
		workers: workers,
		dlqRepo: noopDeadLetterRepo{},
	}
}

// SetDeadLetterRepository configures the dead-letter repository.
func (d *Dispatcher) SetDeadLetterRepository(r DeadLetterRepository) {
	d.dlqRepo = r
}

// Start begins processing the webhook queue.
func (d *Dispatcher) Start(ctx context.Context) {
	for i := 0; i < d.workers; i++ {
		go d.worker(ctx, i)
	}
	go d.retryWorker(ctx)
}

// Enqueue adds a notification to the dispatch queue.
func (d *Dispatcher) Enqueue(n Notification) error {
	select {
	case d.queue <- n:
		return nil
	default:
		return fmt.Errorf("webhook queue full")
	}
}

func (d *Dispatcher) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			d.logger.Info("webhook worker shutting down", "worker_id", id)
			return
		case n := <-d.queue:
			d.dispatch(ctx, n)
		}
	}
}

func (d *Dispatcher) retryWorker(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.retryDeadLetters(ctx)
		}
	}
}

func (d *Dispatcher) retryDeadLetters(ctx context.Context) {
	defer func() {
		if rec := recover(); rec != nil {
			d.logger.Error("panic in retry worker", "error", rec)
		}
	}()

	dls, err := d.dlqRepo.ListReadyForRetry(ctx, 10)
	if err != nil {
		d.logger.Error("failed to list dead letters for retry", "error", err)
		return
	}
	for _, dl := range dls {
		d.dispatch(ctx, dl.Notification)
		if err := d.dlqRepo.Delete(ctx, dl.EntryID); err != nil {
			d.logger.Error("failed to delete dead letter after retry", "entry_id", dl.EntryID, "error", err)
		}
	}
}

func isValidWebhookURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "https" {
		return false
	}
	host := u.Hostname()
	if host == "localhost" || host == "169.254.169.254" {
		return false
	}
	ip := net.ParseIP(host)
	if ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
			return false
		}
	}
	return true
}

func (d *Dispatcher) dispatch(ctx context.Context, n Notification) {
	if !isValidWebhookURL(n.URL) {
		d.logger.Error("invalid webhook URL", "url", sanitizeLogValue(n.URL))
		d.sendToDLQ(ctx, n, "invalid URL", 0)
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, n.URL, bytes.NewReader(n.Payload))
	if err != nil {
		d.logger.Error("failed to create webhook request", "error", err, "url", sanitizeLogValue(n.URL))
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Audit-Event", sanitizeLogValue(n.EventType))
	req.Header.Set("X-Audit-Delivery", n.ID)
	req.Header.Set("X-Audit-Timestamp", time.Now().UTC().Format(time.RFC3339))

	if n.Secret != "" {
		sig := computeHMAC(n.Payload, n.Secret)
		req.Header.Set("X-Audit-Signature", fmt.Sprintf("sha256=%s", sig))
	}

	resp, err := d.client.Do(req)
	if err != nil {
		d.logger.Error("webhook delivery failed", "url", sanitizeLogValue(n.URL), "error", err, "retries", n.Retries)
		if n.Retries < 5 {
			n.Retries++
			backoff := time.Duration(math.Pow(2, float64(n.Retries))) * time.Second
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				d.logger.Info("webhook retry aborted due to shutdown", "url", sanitizeLogValue(n.URL))
				return
			case <-timer.C:
				d.dispatch(ctx, n)
			}
		} else {
			d.sendToDLQ(ctx, n, "network error", 0)
		}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		d.logger.Info("webhook delivered", "url", sanitizeLogValue(n.URL), "status", resp.StatusCode, "event", sanitizeLogValue(n.EventType))
	} else {
		d.logger.Warn("webhook non-2xx", "url", sanitizeLogValue(n.URL), "status", resp.StatusCode, "event", sanitizeLogValue(n.EventType))
		if n.Retries < 5 {
			n.Retries++
			backoff := time.Duration(math.Min(float64(n.Retries*n.Retries), 300)) * time.Second
			// Respect Retry-After header if present
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				if secs, err := strconv.Atoi(retryAfter); err == nil {
					backoff = time.Duration(secs) * time.Second
				}
			}
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				d.logger.Info("webhook retry aborted due to shutdown", "url", sanitizeLogValue(n.URL))
				return
			case <-timer.C:
				d.dispatch(ctx, n)
			}
		} else {
			d.sendToDLQ(ctx, n, "non-2xx response", resp.StatusCode)
		}
	}
}

func (d *Dispatcher) sendToDLQ(ctx context.Context, n Notification, reason string, statusCode int) {
	d.logger.Error("webhook delivery exhausted all retries", "url", sanitizeLogValue(n.URL), "event", sanitizeLogValue(n.EventType), "notification_id", n.ID, "reason", reason)
	dl := DeadLetter{
		Notification: n,
		FailedAt:     time.Now().UTC(),
		Reason:       reason,
		StatusCode:   statusCode,
	}
	if err := d.dlqRepo.Write(ctx, &dl); err != nil {
		d.logger.Error("dlq write failed", "notification_id", n.ID, "error", err)
	}
}

func computeHMAC(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

// BuildPayload serializes an audit event into JSON.
// sanitizeLogValue removes control characters and limits length to prevent log injection.
func sanitizeLogValue(v string) string {
	if len(v) > 256 {
		v = v[:256] + "..."
	}
	var b strings.Builder
	for _, r := range v {
		if r >= 32 && r < 127 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func BuildPayload(eventType string, data interface{}) ([]byte, error) {
	wrapper := map[string]interface{}{
		"event_type": eventType,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"data":       data,
	}
	return json.Marshal(wrapper)
}
