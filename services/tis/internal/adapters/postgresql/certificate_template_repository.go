package postgresql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// CertificateTemplateRepository implements domain.CertificateTemplateRepository using PostgreSQL.
type CertificateTemplateRepository struct {
	db *sql.DB
}

// NewCertificateTemplateRepository creates a new PostgreSQL-backed certificate template repository.
func NewCertificateTemplateRepository(db *sql.DB) *CertificateTemplateRepository {
	return &CertificateTemplateRepository{db: db}
}

// FindByID retrieves a certificate template by ID.
func (r *CertificateTemplateRepository) FindByID(ctx context.Context, id string) (*domain.CertificateTemplate, error) {
	var tmpl *domain.CertificateTemplate
	err := withRetry(ctx, func() error {
		var err error
		tmpl, err = r.findByID(ctx, id)
		return err
	})
	return tmpl, err
}

func (r *CertificateTemplateRepository) findByID(ctx context.Context, id string) (*domain.CertificateTemplate, error) {
	query := `
		SELECT id, name, identity_type, key_algorithm, signature_hash, max_validity_days, key_usage, extended_key_usage, require_san, auto_renewal, renewal_trigger_days, created_at, tenant_id, require_hardware_token, policy_oids
		FROM tis.certificate_templates
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanCertificateTemplate(row)
}

// ListAll retrieves certificate templates with optional filtering.
func (r *CertificateTemplateRepository) ListAll(ctx context.Context, identityType *domain.IdentityType, limit, offset int) ([]*domain.CertificateTemplate, error) {
	var templates []*domain.CertificateTemplate
	err := withRetry(ctx, func() error {
		var err error
		templates, err = r.listAll(ctx, identityType, limit, offset)
		return err
	})
	return templates, err
}

func (r *CertificateTemplateRepository) listAll(ctx context.Context, identityType *domain.IdentityType, limit, offset int) ([]*domain.CertificateTemplate, error) {
	query := `
		SELECT id, name, identity_type, key_algorithm, signature_hash, max_validity_days, key_usage, extended_key_usage, require_san, auto_renewal, renewal_trigger_days, created_at, tenant_id, require_hardware_token, policy_oids
		FROM tis.certificate_templates
		WHERE 1=1
	`
	var args []any
	if identityType != nil {
		args = append(args, string(*identityType))
		query += fmt.Sprintf(" AND identity_type = $%d", len(args))
	}
	query += " ORDER BY created_at DESC"
	if limit > 0 {
		args = append(args, limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if offset > 0 {
		args = append(args, offset)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list certificate_templates failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.CertificateTemplate
	for rows.Next() {
		tmpl, err := r.scanCertificateTemplate(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, tmpl)
	}
	return result, rows.Err()
}

func (r *CertificateTemplateRepository) scanCertificateTemplate(row interface {
	Scan(dest ...any) error
}) (*domain.CertificateTemplate, error) {
	var id, name, identityType, keyAlgorithm, signatureHash string
	var maxValidityDays int32
	var keyUsage, extendedKeyUsage []string
	var requireSan, autoRenewal bool
	var renewalTriggerDays int32
	var createdAt sql.NullTime
	var tenantID string
	var requireHardwareToken bool
	var policyRaw []byte

	err := row.Scan(&id, &name, &identityType, &keyAlgorithm, &signatureHash, &maxValidityDays, &keyUsage, &extendedKeyUsage, &requireSan, &autoRenewal, &renewalTriggerDays, &createdAt, &tenantID, &requireHardwareToken, &policyRaw)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("certificate_template not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan certificate_template failed: %w", err)
	}

	var policies map[string]string
	if len(policyRaw) > 0 {
		_ = json.Unmarshal(policyRaw, &policies)
	}

	return domain.ReconstructCertificateTemplate(
		id, name, domain.IdentityType(identityType), keyAlgorithm, signatureHash,
		maxValidityDays, keyUsage, extendedKeyUsage, requireSan, autoRenewal,
		renewalTriggerDays, createdAt.Time, tenantID, requireHardwareToken, policies,
	), nil
}
