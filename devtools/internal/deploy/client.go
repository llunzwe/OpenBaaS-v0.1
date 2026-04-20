// Package deployclient submits chaincode packages to the BaaS platform.
package deployclient

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Config holds deployment parameters.
type Config struct {
	Channel string
	Package string
	Gateway string // REST Gateway endpoint, e.g. https://api.baas.zw
}

// Run deploys a chaincode package to the specified channel.
func Run(cfg Config) error {
	if cfg.Channel == "" {
		return fmt.Errorf("channel is required")
	}
	if cfg.Package == "" {
		return fmt.Errorf("package is required")
	}
	if cfg.Gateway == "" {
		cfg.Gateway = "https://api.baas.zw"
	}

	fmt.Printf("→ Deploying %s to channel %s via %s\n", cfg.Package, cfg.Channel, cfg.Gateway)

	// Read package file
	pkgData, err := os.ReadFile(cfg.Package)
	if err != nil {
		return fmt.Errorf("read package: %w", err)
	}

	// Upload to REST Gateway
	url := fmt.Sprintf("%s/v1/admin/channels/%s/chaincodes", cfg.Gateway, cfg.Channel)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(pkgData))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", os.Getenv("BAAS_API_TOKEN")))

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("deploy request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("deploy failed (%d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("✓ Deployment successful: %s\n", string(body))
	return nil
}
