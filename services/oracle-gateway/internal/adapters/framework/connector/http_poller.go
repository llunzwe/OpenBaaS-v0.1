// Package connector provides generic protocol connectors for the adapter framework.
package connector

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// AuthType enumerates supported authentication mechanisms.
type AuthType string

const (
	AuthBasic  AuthType = "BASIC"
	AuthBearer AuthType = "BEARER"
	AuthOAuth2 AuthType = "OAUTH2"
	AuthMTLS   AuthType = "MTLS"
)

const maxBodySize = 10 * 1024 * 1024

// RetryPolicy defines exponential-backoff parameters.
type RetryPolicy struct {
	MaxRetries int
	Backoff    time.Duration
}

// HTTPPoller performs generic HTTP polling with configurable auth and retry.
type HTTPPoller struct {
	endpoint    string
	interval    time.Duration
	authType    AuthType
	authConfig  map[string]string
	tlsConfig   *tls.Config
	client      *http.Client
	retryPolicy RetryPolicy
	stopCh      chan struct{}
	stopOnce    sync.Once
}

// NewHTTPPoller creates an HTTPPoller.
func NewHTTPPoller(endpoint string, interval time.Duration, authType AuthType, authConfig map[string]string, tlsConfig *tls.Config, retryPolicy RetryPolicy) *HTTPPoller {
	return &HTTPPoller{
		endpoint:   endpoint,
		interval:   interval,
		authType:   authType,
		authConfig: authConfig,
		tlsConfig:  tlsConfig,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
		},
		retryPolicy: retryPolicy,
		stopCh:      make(chan struct{}),
		stopOnce:    sync.Once{},
	}
}

// Start begins polling. The handler is invoked for every successful response body.
func (p *HTTPPoller) Start(ctx context.Context, handler func(ctx context.Context, payload []byte) error) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.stopCh:
			return nil
		case <-ticker.C:
			data, err := p.doRequest(ctx)
			if err != nil {
				// retry with simple backoff
				for i := 0; i < p.retryPolicy.MaxRetries && err != nil; i++ {
					timer := time.NewTimer(p.retryPolicy.Backoff * time.Duration(i+1))
					select {
					case <-ctx.Done():
						timer.Stop()
						return ctx.Err()
					case <-p.stopCh:
						timer.Stop()
						return nil
					case <-timer.C:
						data, err = p.doRequest(ctx)
					}
				}
				if err != nil {
					continue // drop cycle after retries exhausted
				}
			}
			if hErr := handler(ctx, data); hErr != nil {
				// handler errors are not retried at poller level
				continue
			}
		}
	}
}

// Stop signals the poller to cease.
func (p *HTTPPoller) Stop(ctx context.Context) error {
	p.stopOnce.Do(func() {
		close(p.stopCh)
	})
	return nil
}

func (p *HTTPPoller) doRequest(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.endpoint, nil)
	if err != nil {
		return nil, err
	}
	switch p.authType {
	case AuthBasic:
		req.SetBasicAuth(p.authConfig["username"], p.authConfig["password"])
	case AuthBearer:
		req.Header.Set("Authorization", "Bearer "+p.authConfig["token"])
	case AuthOAuth2:
		// OAuth2 token would be fetched dynamically in a production implementation.
		req.Header.Set("Authorization", "Bearer "+p.authConfig["token"])
	case AuthMTLS:
		// TLS handled by transport.
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) >= maxBodySize {
		return nil, fmt.Errorf("response body exceeds max size of %d bytes", maxBodySize)
	}
	return body, nil
}
