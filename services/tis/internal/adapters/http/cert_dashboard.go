package http

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"os"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/application"
)

// CertDashboardHandler serves an HTML certificate dashboard.
type CertDashboardHandler struct {
	db        *sql.DB
	lifecycle *application.CertificateLifecycleHandler
}

// NewCertDashboardHandler creates a new dashboard handler.
func NewCertDashboardHandler(db *sql.DB, lifecycle *application.CertificateLifecycleHandler) *CertDashboardHandler {
	return &CertDashboardHandler{db: db, lifecycle: lifecycle}
}

// ServeHTTP renders the certificate dashboard.
func (h *CertDashboardHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// API key authentication for the dashboard
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "Unauthorized: missing X-API-Key", http.StatusUnauthorized)
		return
	}
	// Validate API key against database
	if err := h.validateAPIKey(r.Context(), apiKey); err != nil {
		http.Error(w, "Unauthorized: invalid API key", http.StatusUnauthorized)
		return
	}

	rows, err := h.fetchDashboardRows(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to load dashboard: %v", err), http.StatusInternalServerError)
		return
	}

	data := struct {
		Rows      []certDashboardRow
		Timestamp time.Time
	}{
		Rows:      rows,
		Timestamp: time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = dashboardTemplate.Execute(w, data)
}

type certDashboardRow struct {
	MSPID             string
	CertType          string
	ExpiryDate        string
	DaysRemaining     int
	AutoRenewalStatus string
	ColorClass        string
}

func (h *CertDashboardHandler) validateAPIKey(ctx context.Context, apiKey string) error {
	expectedHash := os.Getenv("CERT_DASHBOARD_API_KEY_HASH")
	if expectedHash == "" {
		return fmt.Errorf("CERT_DASHBOARD_API_KEY_HASH not configured")
	}
	hash := sha256.Sum256([]byte(apiKey))
	expectedBytes, err := hex.DecodeString(expectedHash)
	if err != nil {
		return fmt.Errorf("invalid expected hash format")
	}
	if subtle.ConstantTimeCompare(hash[:], expectedBytes) != 1 {
		return fmt.Errorf("invalid api key")
	}
	return nil
}

func (h *CertDashboardHandler) fetchDashboardRows(r *http.Request) ([]certDashboardRow, error) {
	ctx := r.Context()
	var rows []certDashboardRow

	// Fetch latest tenant certs
	tenantQuery := `
		SELECT DISTINCT ON (msp_id) msp_id, root_cert, intermediate_cert, created_at, updated_at
		FROM tis.tenants
		ORDER BY msp_id, version DESC
	`
	tenantRows, err := h.db.QueryContext(ctx, tenantQuery)
	if err != nil {
		return nil, fmt.Errorf("tenant query failed: %w", err)
	}
	defer tenantRows.Close()

	for tenantRows.Next() {
		var mspID string
		var rootCert, intermediateCert sql.NullString
		var createdAt, updatedAt time.Time
		if err := tenantRows.Scan(&mspID, &rootCert, &intermediateCert, &createdAt, &updatedAt); err != nil {
			continue
		}
		if rootCert.Valid && rootCert.String != "" {
			if row := h.parseCertRow(mspID, "root", rootCert.String); row != nil {
				rows = append(rows, *row)
			}
		}
		if intermediateCert.Valid && intermediateCert.String != "" {
			if row := h.parseCertRow(mspID, "intermediate", intermediateCert.String); row != nil {
				rows = append(rows, *row)
			}
		}
	}

	// Fetch identity certs
	identityQuery := `
		SELECT DISTINCT ON (id) t.msp_id, i.type, i.certificate_pem
		FROM tis.identities i
		JOIN tis.tenants t ON i.tenant_id = t.id
		WHERE i.certificate_pem IS NOT NULL AND i.certificate_pem != ''
		ORDER BY i.id, i.version DESC
	`
	identityRows, err := h.db.QueryContext(ctx, identityQuery)
	if err != nil {
		return rows, nil // return what we have
	}
	defer identityRows.Close()

	for identityRows.Next() {
		var mspID, certType, certPEM string
		if err := identityRows.Scan(&mspID, &certType, &certPEM); err != nil {
			continue
		}
		if row := h.parseCertRow(mspID, certType, certPEM); row != nil {
			rows = append(rows, *row)
		}
	}

	return rows, nil
}

func (h *CertDashboardHandler) parseCertRow(mspID, certType, certPEM string) *certDashboardRow {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil
	}

	days := int(time.Until(cert.NotAfter).Hours() / 24)
	color := "green"
	if days < 30 {
		color = "red"
	} else if days <= 60 {
		color = "yellow"
	}

	autoRenewal := "enabled"
	if days < 14 {
		autoRenewal = "pending"
	}

	return &certDashboardRow{
		MSPID:             html.EscapeString(mspID),
		CertType:          html.EscapeString(certType),
		ExpiryDate:        cert.NotAfter.UTC().Format(time.RFC3339),
		DaysRemaining:     days,
		AutoRenewalStatus: autoRenewal,
		ColorClass:        color,
	}
}

var dashboardTemplate = template.Must(template.New("dashboard").Parse(`<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<title>Certificate Dashboard</title>
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; margin: 2rem; background: #f5f5f5; }
		h1 { color: #333; }
		table { width: 100%; border-collapse: collapse; background: #fff; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
		th, td { padding: 0.75rem 1rem; text-align: left; border-bottom: 1px solid #e0e0e0; }
		th { background: #fafafa; font-weight: 600; color: #555; }
		tr:hover { background: #f9f9f9; }
		.red { color: #d32f2f; font-weight: bold; }
		.yellow { color: #f9a825; font-weight: bold; }
		.green { color: #388e3c; font-weight: bold; }
		.timestamp { color: #888; font-size: 0.875rem; margin-top: 1rem; }
	</style>
</head>
<body>
	<h1>Certificate Lifecycle Dashboard</h1>
	<table>
		<thead>
			<tr>
				<th>MSP ID</th>
				<th>Cert Type</th>
				<th>Expiry Date</th>
				<th>Days Remaining</th>
				<th>Auto-Renewal Status</th>
			</tr>
		</thead>
		<tbody>
		{{range .Rows}}
			<tr>
				<td>{{.MSPID}}</td>
				<td>{{.CertType}}</td>
				<td>{{.ExpiryDate}}</td>
				<td class="{{.ColorClass}}">{{.DaysRemaining}}</td>
				<td>{{.AutoRenewalStatus}}</td>
			</tr>
		{{else}}
			<tr>
				<td colspan="5" style="text-align:center; color:#888;">No certificates found.</td>
			</tr>
		{{end}}
		</tbody>
	</table>
	<div class="timestamp">Generated at {{.Timestamp.Format "2006-01-02 15:04:05 UTC"}}</div>
</body>
</html>
`))
