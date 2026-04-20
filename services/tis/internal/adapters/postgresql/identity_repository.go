package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// IdentityRepository implements domain.IdentityRepository using PostgreSQL.
type IdentityRepository struct {
	db *sql.DB
}

// NewIdentityRepository creates a new PostgreSQL-backed identity repository.
func NewIdentityRepository(db *sql.DB) *IdentityRepository {
	return &IdentityRepository{db: db}
}

// Save persists an identity. For hash-chained tables, this is always an INSERT.
func (r *IdentityRepository) Save(ctx context.Context, identity *domain.Identity) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, identity)
	})
}

func (r *IdentityRepository) save(ctx context.Context, identity *domain.Identity) error {
	query := `
		INSERT INTO tis.identities (tenant_id, enrollment_id, type, status, role, certificate_serial, certificate_pem, version, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8)
		RETURNING id, created_at
	`
	var id string
	var createdAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query,
		identity.TenantID(), identity.EnrollmentID(), string(identity.Type()),
		string(identity.Status()), identity.Role(), identity.CertificateSerial(), identity.CertificatePEM(),
		"system", // TODO: pass actual SPIFFE ID from request context
	).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("insert identity failed: %w", err)
	}
	identity.SetID(id)
	return nil
}

// Update appends a new row with updated certificate (append-only pattern).
func (r *IdentityRepository) Update(ctx context.Context, identity *domain.Identity) error {
	return withRetry(ctx, func() error {
		return r.update(ctx, identity)
	})
}

func (r *IdentityRepository) update(ctx context.Context, identity *domain.Identity) error {
	query := `
		INSERT INTO tis.identities (id, tenant_id, enrollment_id, type, status, role, certificate_serial, certificate_pem, version, created_by)
		SELECT id, tenant_id, enrollment_id, type, $2, role, $3, $4,
		       (SELECT COALESCE(MAX(version), 0) + 1 FROM tis.identities WHERE id = $1),
		       $5
		FROM tis.identities
		WHERE id = $1
		ORDER BY version DESC
		LIMIT 1
	`
	_, err := r.db.ExecContext(ctx, query,
		identity.ID(), string(identity.Status()), identity.CertificateSerial(), identity.CertificatePEM(),
		"system",
	)
	if err != nil {
		return fmt.Errorf("update identity failed: %w", err)
	}
	return nil
}

// FindByID retrieves the latest version of an identity by ID.
func (r *IdentityRepository) FindByID(ctx context.Context, id string) (*domain.Identity, error) {
	var identity *domain.Identity
	err := withRetry(ctx, func() error {
		var err error
		identity, err = r.findByID(ctx, id)
		return err
	})
	return identity, err
}

func (r *IdentityRepository) findByID(ctx context.Context, id string) (*domain.Identity, error) {
	query := `
		SELECT id, tenant_id, enrollment_id, type, status, role, certificate_serial, certificate_pem, created_at, updated_at
		FROM tis.identities
		WHERE id = $1
		ORDER BY version DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanIdentity(row)
}

// FindBySerialNumber retrieves an identity by certificate serial number.
func (r *IdentityRepository) FindBySerialNumber(ctx context.Context, serial string) (*domain.Identity, error) {
	var identity *domain.Identity
	err := withRetry(ctx, func() error {
		var err error
		identity, err = r.findBySerialNumber(ctx, serial)
		return err
	})
	return identity, err
}

func (r *IdentityRepository) findBySerialNumber(ctx context.Context, serial string) (*domain.Identity, error) {
	query := `
		SELECT id, tenant_id, enrollment_id, type, status, role, certificate_serial, certificate_pem, created_at, updated_at
		FROM tis.identities
		WHERE certificate_serial = $1
		ORDER BY version DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, serial)
	return r.scanIdentity(row)
}

// FindByEnrollmentID retrieves an identity by tenant and enrollment ID.
func (r *IdentityRepository) FindByEnrollmentID(ctx context.Context, tenantID string, enrollmentID string) (*domain.Identity, error) {
	var identity *domain.Identity
	err := withRetry(ctx, func() error {
		var err error
		identity, err = r.findByEnrollmentID(ctx, tenantID, enrollmentID)
		return err
	})
	return identity, err
}

func (r *IdentityRepository) findByEnrollmentID(ctx context.Context, tenantID string, enrollmentID string) (*domain.Identity, error) {
	query := `
		SELECT id, tenant_id, enrollment_id, type, status, role, certificate_serial, certificate_pem, created_at, updated_at
		FROM tis.identities
		WHERE tenant_id = $1 AND enrollment_id = $2
		ORDER BY version DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, tenantID, enrollmentID)
	return r.scanIdentity(row)
}

// ListByTenant retrieves all identities for a tenant, optionally filtered by status.
func (r *IdentityRepository) ListByTenant(ctx context.Context, tenantID string, status *domain.IdentityStatus) ([]*domain.Identity, error) {
	var identities []*domain.Identity
	err := withRetry(ctx, func() error {
		var err error
		identities, err = r.listByTenant(ctx, tenantID, status)
		return err
	})
	return identities, err
}

func (r *IdentityRepository) listByTenant(ctx context.Context, tenantID string, status *domain.IdentityStatus) ([]*domain.Identity, error) {
	query := `
		SELECT DISTINCT ON (id) id, tenant_id, enrollment_id, type, status, role, certificate_serial, certificate_pem, created_at, updated_at
		FROM tis.identities
		WHERE tenant_id = $1
	`
	args := []any{tenantID}
	if status != nil {
		query += ` AND status = $2`
		args = append(args, string(*status))
	}
	query += ` ORDER BY id, version DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list identities failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.Identity
	for rows.Next() {
		identity, err := r.scanIdentity(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, identity)
	}
	return result, rows.Err()
}

func (r *IdentityRepository) scanIdentity(row interface {
	Scan(dest ...any) error
}) (*domain.Identity, error) {
	var id, tenantID, enrollmentID, identityType, status, role string
	var certSerial, certPEM sql.NullString
	var createdAt, updatedAt time.Time

	err := row.Scan(&id, &tenantID, &enrollmentID, &identityType, &status, &role, &certSerial, &certPEM, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("identity not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan identity failed: %w", err)
	}

	var cs, cp string
	if certSerial.Valid {
		cs = certSerial.String
	}
	if certPEM.Valid {
		cp = certPEM.String
	}

	identity := domain.ReconstructIdentity(id, tenantID, enrollmentID, domain.IdentityType(identityType), domain.IdentityStatus(status), role, cs, cp, createdAt, updatedAt)
	return identity, nil
}
