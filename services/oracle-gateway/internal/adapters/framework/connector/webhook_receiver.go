package connector

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// WebhookReceiver accepts inbound webhooks with HMAC validation and replay protection.
type WebhookReceiver struct {
	addr       string
	secret     string
	allowedIPs []string
	nonceCache map[string]time.Time
	mu         sync.Mutex
	server     *http.Server
	handler    func(ctx context.Context, payload []byte) error
}

// NewWebhookReceiver creates a receiver.
func NewWebhookReceiver(addr, secret string, allowedIPs []string) *WebhookReceiver {
	return &WebhookReceiver{
		addr:       addr,
		secret:     secret,
		allowedIPs: allowedIPs,
		nonceCache: make(map[string]time.Time),
	}
}

// Start launches the HTTP server.
func (w *WebhookReceiver) Start(ctx context.Context, handler func(ctx context.Context, payload []byte) error) error {
	w.handler = handler
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook", w.handleWebhook)
	w.server = &http.Server{
		Addr:    w.addr,
		Handler: mux,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = w.server.Shutdown(shutdownCtx)
	}()
	// Start background eviction goroutine
	go w.evictOldNonces(ctx)
	return w.server.ListenAndServe()
}

// Stop shuts down the server.
func (w *WebhookReceiver) Stop(ctx context.Context) error {
	if w.server == nil {
		return nil
	}
	return w.server.Shutdown(ctx)
}

func (w *WebhookReceiver) handleWebhook(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method != http.MethodPost {
		http.Error(rw, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(w.allowedIPs) > 0 {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if !w.isIPAllowed(host) {
			http.Error(rw, "forbidden", http.StatusForbidden)
			return
		}
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(rw, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	sig := r.Header.Get("X-Signature")
	if w.secret != "" && !w.validateSignature(body, sig) {
		http.Error(rw, "unauthorized", http.StatusUnauthorized)
		return
	}

	nonce := r.Header.Get("X-Nonce")
	tsStr := r.Header.Get("X-Timestamp")
	ts, _ := strconv.ParseInt(tsStr, 10, 64)
	if nonce != "" && w.isReplay(nonce, time.Unix(ts, 0)) {
		http.Error(rw, "replay detected", http.StatusForbidden)
		return
	}

	if err := w.handler(ctx, body); err != nil {
		http.Error(rw, "internal error", http.StatusInternalServerError)
		return
	}
	rw.WriteHeader(http.StatusAccepted)
}

func (w *WebhookReceiver) validateSignature(payload []byte, signature string) bool {
	mac := hmac.New(sha256.New, []byte(w.secret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (w *WebhookReceiver) isIPAllowed(ip string) bool {
	for _, allowed := range w.allowedIPs {
		if allowed == ip {
			return true
		}
	}
	return false
}

func (w *WebhookReceiver) isReplay(nonce string, timestamp time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, exists := w.nonceCache[nonce]; exists {
		return true
	}
	// reject nonces older than 5 minutes
	if time.Since(timestamp) > 5*time.Minute {
		return true
	}
	w.nonceCache[nonce] = timestamp
	return false
}

// evictOldNonces periodically removes expired nonces to prevent unbounded growth.
func (w *WebhookReceiver) evictOldNonces(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.mu.Lock()
			cutoff := time.Now().Add(-10 * time.Minute)
			for nonce, ts := range w.nonceCache {
				if ts.Before(cutoff) {
					delete(w.nonceCache, nonce)
				}
			}
			w.mu.Unlock()
		}
	}
}
