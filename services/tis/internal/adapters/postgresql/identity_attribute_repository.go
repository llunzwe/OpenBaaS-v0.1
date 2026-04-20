package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// IdentityAttributeRepository implements domain.IdentityAttributeRepository using PostgreSQL.
type IdentityAttributeRepository struct {
	db *sql.DB
}

// NewIdentityAttributeRepository creates a new PostgreSQL-backed identity attribute repository.
func NewIdentityAttributeRepository(db *sql.DB) *IdentityAttributeRepository {
	return &IdentityAttributeRepository{db: db}
}

// Save persists an identity attribute.
func (r *IdentityAttributeRepository) Save(ctx context.Context, attr *domain.IdentityAttribute) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, attr)
	})
}

func (r *IdentityAttributeRepository) save(ctx context.Context, attr *domain.IdentityAttribute) error {
	query := `
		INSERT INTO tis.identity_attributes (identity_id, attribute_key, attribute_value, issued_by, issued_at, expires_at, active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	var id string
	err := r.db.QueryRowContext(ctx, query,
		attr.IdentityID(), attr.AttributeKey(), attr.AttributeValue(), attr.IssuedBy(),
		attr.IssuedAt(), timePtrToNullTime(attr.ExpiresAt()), attr.Active(),
	).Scan(&id)
	if err != nil {
		return fmt.Errorf("insert identity_attribute failed: %w", err)
	}
	attr.SetID(id)
	return nil
}

// FindByID retrieves an identity attribute by ID.
func (r *IdentityAttributeRepository) FindByID(ctx context.Context, id string) (*domain.IdentityAttribute, error) {
	var attr *domain.IdentityAttribute
	err := withRetry(ctx, func() error {
		var err error
		attr, err = r.findByID(ctx, id)
		return err
	})
	return attr, err
}

func (r *IdentityAttributeRepository) findByID(ctx context.Context, id string) (*domain.IdentityAttribute, error) {
	query := `
		SELECT id, identity_id, attribute_key, attribute_value, issued_by, issued_at, expires_at, active
		FROM tis.identity_attributes
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanIdentityAttribute(row)
}

// ListByIdentity retrieves attributes for an identity.
func (r *IdentityAttributeRepository) ListByIdentity(ctx context.Context, identityID string, activeOnly bool, limit, offset int) ([]*domain.IdentityAttribute, error) {
	var attrs []*domain.IdentityAttribute
	err := withRetry(ctx, func() error {
		var err error
		attrs, err = r.listByIdentity(ctx, identityID, activeOnly, limit, offset)
		return err
	})
	return attrs, err
}

func (r *IdentityAttributeRepository) listByIdentity(ctx context.Context, identityID string, activeOnly bool, limit, offset int) ([]*domain.IdentityAttribute, error) {
	query := `
		SELECT id, identity_id, attribute_key, attribute_value, issued_by, issued_at, expires_at, active
		FROM tis.identity_attributes
		WHERE identity_id = $1
	`
	args := []any{identityID}
	if activeOnly {
		query += " AND active = true"
	}
	query += " ORDER BY issued_at DESC"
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
		return nil, fmt.Errorf("list identity_attributes failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.IdentityAttribute
	for rows.Next() {
		attr, err := r.scanIdentityAttribute(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, attr)
	}
	return result, rows.Err()
}

// Deactivate marks an identity attribute as inactive.
func (r *IdentityAttributeRepository) Deactivate(ctx context.Context, id string) error {
	return withRetry(ctx, func() error {
		return r.deactivate(ctx, id)
	})
}

func (r *IdentityAttributeRepository) deactivate(ctx context.Context, id string) error {
	query := `UPDATE tis.identity_attributes SET active = false WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deactivate identity_attribute failed: %w", err)
	}
	return nil
}

func (r *IdentityAttributeRepository) scanIdentityAttribute(row interface {
	Scan(dest ...any) error
}) (*domain.IdentityAttribute, error) {
	var id, identityID, attributeKey, attributeValue, issuedBy string
	var issuedAt time.Time
	var expiresAt sql.NullTime
	var active bool

	err := row.Scan(&id, &identityID, &attributeKey, &attributeValue, &issuedBy, &issuedAt, &expiresAt, &active)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("identity_attribute not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan identity_attribute failed: %w", err)
	}

	return domain.ReconstructIdentityAttribute(
		id, identityID, attributeKey, attributeValue, issuedBy, issuedAt,
		sqlNullTimeToPtr(expiresAt), active,
	), nil
}
