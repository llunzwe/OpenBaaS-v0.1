package postgresql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// MfaEnrollmentRepository implements domain.MfaEnrollmentRepository using PostgreSQL.
type MfaEnrollmentRepository struct {
	db *sql.DB
}

// NewMfaEnrollmentRepository creates a new PostgreSQL-backed MFA enrollment repository.
func NewMfaEnrollmentRepository(db *sql.DB) *MfaEnrollmentRepository {
	return &MfaEnrollmentRepository{db: db}
}

// Save persists an MFA enrollment.
func (r *MfaEnrollmentRepository) Save(ctx context.Context, enrollment *domain.MfaEnrollment) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, enrollment)
	})
}

func (r *MfaEnrollmentRepository) save(ctx context.Context, enrollment *domain.MfaEnrollment) error {
	meta, _ := json.Marshal(enrollment.Metadata())
	query := `
		INSERT INTO tis.mfa_enrollments (identity_id, type, credential_id, name, active, verified, enrolled_at, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`
	var id string
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx, query,
		enrollment.IdentityID(), enrollment.Type(), enrollment.CredentialID(), enrollment.Name(),
		enrollment.Active(), enrollment.Verified(), enrollment.EnrolledAt(), meta,
	).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("insert mfa_enrollment failed: %w", err)
	}
	enrollment.SetID(id)
	return nil
}

// FindByID retrieves an MFA enrollment by ID.
func (r *MfaEnrollmentRepository) FindByID(ctx context.Context, id string) (*domain.MfaEnrollment, error) {
	var enrollment *domain.MfaEnrollment
	err := withRetry(ctx, func() error {
		var err error
		enrollment, err = r.findByID(ctx, id)
		return err
	})
	return enrollment, err
}

func (r *MfaEnrollmentRepository) findByID(ctx context.Context, id string) (*domain.MfaEnrollment, error) {
	query := `
		SELECT id, identity_id, type, credential_id, name, active, verified, enrolled_at, last_used_at, metadata, created_at
		FROM tis.mfa_enrollments
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanMfaEnrollment(row)
}

// ListByIdentity retrieves MFA enrollments for an identity.
func (r *MfaEnrollmentRepository) ListByIdentity(ctx context.Context, identityID string, activeOnly bool, limit, offset int) ([]*domain.MfaEnrollment, error) {
	var enrollments []*domain.MfaEnrollment
	err := withRetry(ctx, func() error {
		var err error
		enrollments, err = r.listByIdentity(ctx, identityID, activeOnly, limit, offset)
		return err
	})
	return enrollments, err
}

func (r *MfaEnrollmentRepository) listByIdentity(ctx context.Context, identityID string, activeOnly bool, limit, offset int) ([]*domain.MfaEnrollment, error) {
	query := `
		SELECT id, identity_id, type, credential_id, name, active, verified, enrolled_at, last_used_at, metadata, created_at
		FROM tis.mfa_enrollments
		WHERE identity_id = $1
	`
	args := []any{identityID}
	if activeOnly {
		query += " AND active = true"
	}
	query += " ORDER BY enrolled_at DESC"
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
		return nil, fmt.Errorf("list mfa_enrollments failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.MfaEnrollment
	for rows.Next() {
		e, err := r.scanMfaEnrollment(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// Revoke marks an MFA enrollment as inactive.
func (r *MfaEnrollmentRepository) Revoke(ctx context.Context, id string) error {
	return withRetry(ctx, func() error {
		return r.revoke(ctx, id)
	})
}

func (r *MfaEnrollmentRepository) revoke(ctx context.Context, id string) error {
	query := `UPDATE tis.mfa_enrollments SET active = false WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("revoke mfa_enrollment failed: %w", err)
	}
	return nil
}

// UpdateVerified updates the verified status of an MFA enrollment.
func (r *MfaEnrollmentRepository) UpdateVerified(ctx context.Context, id string, verified bool) error {
	return withRetry(ctx, func() error {
		return r.updateVerified(ctx, id, verified)
	})
}

func (r *MfaEnrollmentRepository) updateVerified(ctx context.Context, id string, verified bool) error {
	query := `UPDATE tis.mfa_enrollments SET verified = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, verified)
	if err != nil {
		return fmt.Errorf("update mfa verified failed: %w", err)
	}
	return nil
}

func (r *MfaEnrollmentRepository) scanMfaEnrollment(row interface {
	Scan(dest ...any) error
}) (*domain.MfaEnrollment, error) {
	var id, identityID, enrollType, name string
	var credentialID []byte
	var active, verified bool
	var enrolledAt, createdAt time.Time
	var lastUsedAt sql.NullTime
	var metaRaw []byte

	err := row.Scan(&id, &identityID, &enrollType, &credentialID, &name, &active, &verified, &enrolledAt, &lastUsedAt, &metaRaw, &createdAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("mfa_enrollment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan mfa_enrollment failed: %w", err)
	}

	var meta map[string]string
	if len(metaRaw) > 0 {
		_ = json.Unmarshal(metaRaw, &meta)
	}

	return domain.ReconstructMfaEnrollment(
		id, identityID, enrollType, credentialID, name, active, verified,
		enrolledAt, sqlNullTimeToPtr(lastUsedAt), meta, createdAt,
	), nil
}
