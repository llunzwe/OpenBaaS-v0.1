package postgresql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// ServicePrincipalRepository implements domain.ServicePrincipalRepository using PostgreSQL.
type ServicePrincipalRepository struct {
	db *sql.DB
}

// NewServicePrincipalRepository creates a new PostgreSQL-backed service principal repository.
func NewServicePrincipalRepository(db *sql.DB) *ServicePrincipalRepository {
	return &ServicePrincipalRepository{db: db}
}

// Save persists a service principal.
func (r *ServicePrincipalRepository) Save(ctx context.Context, sp *domain.ServicePrincipal) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, sp)
	})
}

func (r *ServicePrincipalRepository) save(ctx context.Context, sp *domain.ServicePrincipal) error {
	attrs, _ := json.Marshal(sp.Attributes())
	query := `
		INSERT INTO tis.service_principals (tenant_id, name, description, client_id, client_secret_hash, roles, scopes, active, expires_at, created_by, attributes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at
	`
	var id string
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx, query,
		sp.TenantID(), sp.Name(), sp.Description(), sp.ClientID(), sp.ClientSecretHash(),
		sp.Roles(), sp.Scopes(), sp.Active(), timePtrToNullTime(sp.ExpiresAt()), sp.CreatedBy(), attrs,
	).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("insert service_principal failed: %w", err)
	}
	sp.SetID(id)
	return nil
}

// FindByID retrieves a service principal by ID.
func (r *ServicePrincipalRepository) FindByID(ctx context.Context, id string) (*domain.ServicePrincipal, error) {
	var sp *domain.ServicePrincipal
	err := withRetry(ctx, func() error {
		var err error
		sp, err = r.findByID(ctx, id)
		return err
	})
	return sp, err
}

func (r *ServicePrincipalRepository) findByID(ctx context.Context, id string) (*domain.ServicePrincipal, error) {
	query := `
		SELECT id, tenant_id, name, description, client_id, client_secret_hash, roles, scopes, active, created_at, expires_at, created_by, attributes, revoked_at, revoked_by, revoke_reason
		FROM tis.service_principals
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanServicePrincipal(row)
}

// FindByClientID retrieves a service principal by client ID.
func (r *ServicePrincipalRepository) FindByClientID(ctx context.Context, clientID string) (*domain.ServicePrincipal, error) {
	var sp *domain.ServicePrincipal
	err := withRetry(ctx, func() error {
		var err error
		sp, err = r.findByClientID(ctx, clientID)
		return err
	})
	return sp, err
}

func (r *ServicePrincipalRepository) findByClientID(ctx context.Context, clientID string) (*domain.ServicePrincipal, error) {
	query := `
		SELECT id, tenant_id, name, description, client_id, client_secret_hash, roles, scopes, active, created_at, expires_at, created_by, attributes, revoked_at, revoked_by, revoke_reason
		FROM tis.service_principals
		WHERE client_id = $1
	`
	row := r.db.QueryRowContext(ctx, query, clientID)
	return r.scanServicePrincipal(row)
}

// ListByTenant retrieves service principals for a tenant.
func (r *ServicePrincipalRepository) ListByTenant(ctx context.Context, tenantID string, activeOnly bool, limit, offset int) ([]*domain.ServicePrincipal, error) {
	var sps []*domain.ServicePrincipal
	err := withRetry(ctx, func() error {
		var err error
		sps, err = r.listByTenant(ctx, tenantID, activeOnly, limit, offset)
		return err
	})
	return sps, err
}

func (r *ServicePrincipalRepository) listByTenant(ctx context.Context, tenantID string, activeOnly bool, limit, offset int) ([]*domain.ServicePrincipal, error) {
	query := `
		SELECT id, tenant_id, name, description, client_id, client_secret_hash, roles, scopes, active, created_at, expires_at, created_by, attributes, revoked_at, revoked_by, revoke_reason
		FROM tis.service_principals
		WHERE tenant_id = $1
	`
	args := []any{tenantID}
	if activeOnly {
		query += " AND active = true"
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
		return nil, fmt.Errorf("list service_principals failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.ServicePrincipal
	for rows.Next() {
		sp, err := r.scanServicePrincipal(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, sp)
	}
	return result, rows.Err()
}

// Revoke marks a service principal as revoked.
func (r *ServicePrincipalRepository) Revoke(ctx context.Context, id string, reason, revokedBy string) error {
	return withRetry(ctx, func() error {
		return r.revoke(ctx, id, reason, revokedBy)
	})
}

func (r *ServicePrincipalRepository) revoke(ctx context.Context, id string, reason, revokedBy string) error {
	query := `
		UPDATE tis.service_principals
		SET active = false, revoked_at = $2, revoked_by = $3, revoke_reason = $4
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id, time.Now().UTC(), revokedBy, reason)
	if err != nil {
		return fmt.Errorf("revoke service_principal failed: %w", err)
	}
	return nil
}

func (r *ServicePrincipalRepository) scanServicePrincipal(row interface {
	Scan(dest ...any) error
}) (*domain.ServicePrincipal, error) {
	var id, tenantID, name, description, clientID string
	var clientSecretHash []byte
	var roles, scopes []string
	var active bool
	var createdAt time.Time
	var expiresAt, revokedAt sql.NullTime
	var createdBy, revokedBy, revokeReason string
	var attrsRaw []byte

	err := row.Scan(&id, &tenantID, &name, &description, &clientID, &clientSecretHash, &roles, &scopes, &active, &createdAt, &expiresAt, &createdBy, &attrsRaw, &revokedAt, &revokedBy, &revokeReason)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("service_principal not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan service_principal failed: %w", err)
	}

	var attrs map[string]string
	if len(attrsRaw) > 0 {
		_ = json.Unmarshal(attrsRaw, &attrs)
	}

	sp := domain.ReconstructServicePrincipal(
		id, tenantID, name, description, clientID, clientSecretHash, roles, scopes,
		active, createdAt, sqlNullTimeToPtr(expiresAt), createdBy, attrs,
		sqlNullTimeToPtr(revokedAt), revokedBy, revokeReason,
	)
	return sp, nil
}
