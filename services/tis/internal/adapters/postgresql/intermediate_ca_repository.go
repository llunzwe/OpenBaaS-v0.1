package postgresql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// IntermediateCARepository implements domain.IntermediateCARepository using PostgreSQL.
type IntermediateCARepository struct {
	db *sql.DB
}

// NewIntermediateCARepository creates a new PostgreSQL-backed intermediate CA repository.
func NewIntermediateCARepository(db *sql.DB) *IntermediateCARepository {
	return &IntermediateCARepository{db: db}
}

// Save persists an intermediate CA.
func (r *IntermediateCARepository) Save(ctx context.Context, ca *domain.IntermediateCA) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, ca)
	})
}

func (r *IntermediateCARepository) save(ctx context.Context, ca *domain.IntermediateCA) error {
	config, _ := json.Marshal(ca.CaConfig())
	query := `
		INSERT INTO tis.intermediate_cas (tenant_id, parent_ca_id, name, certificate_serial, certificate_pem, crl_distribution_point, crl_distribution_url, next_crl_at, issued_certificate_count, revoked_certificate_count, key_algorithm, max_validity_days, auto_renewal, ca_config, status, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_at
	`
	var id string
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx, query,
		ca.TenantID(), nullableUUID(ca.ParentCaID()), ca.Name(), ca.CertificateSerial(), ca.CertificatePEM(),
		ca.CrlDistributionPoint(), ca.CrlDistributionURL(), timePtrToNullTime(ca.NextCrlAt()),
		ca.IssuedCertificateCount(), ca.RevokedCertificateCount(), ca.KeyAlgorithm(), ca.MaxValidityDays(),
		ca.AutoRenewal(), config, string(ca.Status()), ca.CreatedBy(),
	).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("insert intermediate_ca failed: %w", err)
	}
	ca.SetID(id)
	return nil
}

// FindByID retrieves an intermediate CA by ID.
func (r *IntermediateCARepository) FindByID(ctx context.Context, id string) (*domain.IntermediateCA, error) {
	var ca *domain.IntermediateCA
	err := withRetry(ctx, func() error {
		var err error
		ca, err = r.findByID(ctx, id)
		return err
	})
	return ca, err
}

func (r *IntermediateCARepository) findByID(ctx context.Context, id string) (*domain.IntermediateCA, error) {
	query := `
		SELECT id, tenant_id, parent_ca_id, name, certificate_serial, certificate_pem, crl_distribution_point, crl_distribution_url, next_crl_at, issued_certificate_count, revoked_certificate_count, key_algorithm, max_validity_days, auto_renewal, ca_config, status, created_at, updated_at, created_by
		FROM tis.intermediate_cas
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanIntermediateCA(row)
}

// ListByTenant retrieves intermediate CAs for a tenant.
func (r *IntermediateCARepository) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*domain.IntermediateCA, error) {
	var cas []*domain.IntermediateCA
	err := withRetry(ctx, func() error {
		var err error
		cas, err = r.listByTenant(ctx, tenantID, limit, offset)
		return err
	})
	return cas, err
}

func (r *IntermediateCARepository) listByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*domain.IntermediateCA, error) {
	query := `
		SELECT id, tenant_id, parent_ca_id, name, certificate_serial, certificate_pem, crl_distribution_point, crl_distribution_url, next_crl_at, issued_certificate_count, revoked_certificate_count, key_algorithm, max_validity_days, auto_renewal, ca_config, status, created_at, updated_at, created_by
		FROM tis.intermediate_cas
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	args := []any{tenantID}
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
		return nil, fmt.Errorf("list intermediate_cas failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.IntermediateCA
	for rows.Next() {
		ca, err := r.scanIntermediateCA(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, ca)
	}
	return result, rows.Err()
}

// UpdateCRL updates the CRL distribution point for an intermediate CA.
func (r *IntermediateCARepository) UpdateCRL(ctx context.Context, id string, crlDER []byte) error {
	return withRetry(ctx, func() error {
		return r.updateCRL(ctx, id, crlDER)
	})
}

func (r *IntermediateCARepository) updateCRL(ctx context.Context, id string, crlDER []byte) error {
	query := `
		UPDATE tis.intermediate_cas
		SET next_crl_at = $2, updated_at = $3
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id, time.Now().UTC().Add(24*time.Hour), time.Now().UTC())
	if err != nil {
		return fmt.Errorf("update intermediate_ca crl failed: %w", err)
	}
	return nil
}

func (r *IntermediateCARepository) scanIntermediateCA(row interface {
	Scan(dest ...any) error
}) (*domain.IntermediateCA, error) {
	var id, tenantID, name string
	var parentCaID sql.NullString
	var certificateSerial, certificatePEM, crlDistributionPoint, crlDistributionURL string
	var nextCrlAt sql.NullTime
	var issuedCertificateCount, revokedCertificateCount int64
	var keyAlgorithm string
	var maxValidityDays int32
	var autoRenewal bool
	var configRaw []byte
	var status string
	var createdAt, updatedAt time.Time
	var createdBy string

	err := row.Scan(&id, &tenantID, &parentCaID, &name, &certificateSerial, &certificatePEM, &crlDistributionPoint, &crlDistributionURL, &nextCrlAt, &issuedCertificateCount, &revokedCertificateCount, &keyAlgorithm, &maxValidityDays, &autoRenewal, &configRaw, &status, &createdAt, &updatedAt, &createdBy)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("intermediate_ca not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan intermediate_ca failed: %w", err)
	}

	var config map[string]string
	if len(configRaw) > 0 {
		_ = json.Unmarshal(configRaw, &config)
	}

	var pcid string
	if parentCaID.Valid {
		pcid = parentCaID.String
	}

	return domain.ReconstructIntermediateCA(
		id, tenantID, pcid, name, certificateSerial, certificatePEM, crlDistributionPoint, crlDistributionURL,
		sqlNullTimeToPtr(nextCrlAt), issuedCertificateCount, revokedCertificateCount, keyAlgorithm,
		maxValidityDays, autoRenewal, config, domain.IntermediateCAStatus(status), createdAt, updatedAt, createdBy,
	), nil
}
