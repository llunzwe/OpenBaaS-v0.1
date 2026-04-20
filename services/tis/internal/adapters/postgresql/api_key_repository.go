package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// ApiKeyRepository implements domain.ApiKeyRepository using PostgreSQL.
type ApiKeyRepository struct {
	db *sql.DB
}

// NewApiKeyRepository creates a new PostgreSQL-backed API key repository.
func NewApiKeyRepository(db *sql.DB) *ApiKeyRepository {
	return &ApiKeyRepository{db: db}
}

// Save persists an API key.
func (r *ApiKeyRepository) Save(ctx context.Context, key *domain.ApiKey) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, key)
	})
}

func (r *ApiKeyRepository) save(ctx context.Context, key *domain.ApiKey) error {
	query := `
		INSERT INTO tis.api_keys (tenant_id, identity_id, name, description, key_prefix, key_hash, scopes, expires_at, active, ip_allowlist, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at
	`
	var id string
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx, query,
		key.TenantID(), nullableUUID(key.IdentityID()), key.Name(), key.Description(),
		key.KeyPrefix(), key.KeyHash(), key.Scopes(), timePtrToNullTime(key.ExpiresAt()),
		key.Active(), key.IpAllowlist(), key.CreatedBy(),
	).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("insert api_key failed: %w", err)
	}
	key.SetID(id)
	return nil
}

// FindByID retrieves an API key by ID.
func (r *ApiKeyRepository) FindByID(ctx context.Context, id string) (*domain.ApiKey, error) {
	var key *domain.ApiKey
	err := withRetry(ctx, func() error {
		var err error
		key, err = r.findByID(ctx, id)
		return err
	})
	return key, err
}

func (r *ApiKeyRepository) findByID(ctx context.Context, id string) (*domain.ApiKey, error) {
	query := `
		SELECT id, tenant_id, identity_id, name, description, key_prefix, key_hash, scopes, expires_at, last_used_at, active, usage_count, ip_allowlist, created_at, created_by, revoked_at, revoked_by, revoke_reason
		FROM tis.api_keys
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanApiKey(row)
}

// ListByTenant retrieves API keys for a tenant.
func (r *ApiKeyRepository) ListByTenant(ctx context.Context, tenantID string, identityID string, activeOnly bool, limit, offset int) ([]*domain.ApiKey, error) {
	var keys []*domain.ApiKey
	err := withRetry(ctx, func() error {
		var err error
		keys, err = r.listByTenant(ctx, tenantID, identityID, activeOnly, limit, offset)
		return err
	})
	return keys, err
}

func (r *ApiKeyRepository) listByTenant(ctx context.Context, tenantID string, identityID string, activeOnly bool, limit, offset int) ([]*domain.ApiKey, error) {
	query := `
		SELECT id, tenant_id, identity_id, name, description, key_prefix, key_hash, scopes, expires_at, last_used_at, active, usage_count, ip_allowlist, created_at, created_by, revoked_at, revoked_by, revoke_reason
		FROM tis.api_keys
		WHERE tenant_id = $1
	`
	args := []any{tenantID}
	if identityID != "" {
		args = append(args, identityID)
		query += fmt.Sprintf(" AND identity_id = $%d", len(args))
	}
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
		return nil, fmt.Errorf("list api_keys failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.ApiKey
	for rows.Next() {
		key, err := r.scanApiKey(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, key)
	}
	return result, rows.Err()
}

// Revoke marks an API key as revoked.
func (r *ApiKeyRepository) Revoke(ctx context.Context, id string, reason, revokedBy string) error {
	return withRetry(ctx, func() error {
		return r.revoke(ctx, id, reason, revokedBy)
	})
}

func (r *ApiKeyRepository) revoke(ctx context.Context, id string, reason, revokedBy string) error {
	query := `
		UPDATE tis.api_keys
		SET active = false, revoked_at = $2, revoked_by = $3, revoke_reason = $4
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id, time.Now().UTC(), revokedBy, reason)
	if err != nil {
		return fmt.Errorf("revoke api_key failed: %w", err)
	}
	return nil
}

func (r *ApiKeyRepository) scanApiKey(row interface {
	Scan(dest ...any) error
}) (*domain.ApiKey, error) {
	var id, tenantID, name, description, keyPrefix string
	var identityID sql.NullString
	var keyHash []byte
	var scopes []string
	var expiresAt, lastUsedAt, revokedAt sql.NullTime
	var active bool
	var usageCount int64
	var ipAllowlist, createdBy, revokedBy, revokeReason string
	var createdAt time.Time

	err := row.Scan(&id, &tenantID, &identityID, &name, &description, &keyPrefix, &keyHash, &scopes, &expiresAt, &lastUsedAt, &active, &usageCount, &ipAllowlist, &createdAt, &createdBy, &revokedAt, &revokedBy, &revokeReason)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("api_key not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan api_key failed: %w", err)
	}

	var iid string
	if identityID.Valid {
		iid = identityID.String
	}

	key := domain.ReconstructApiKey(
		id, tenantID, iid, name, description, keyPrefix, keyHash, scopes,
		sqlNullTimeToPtr(expiresAt), sqlNullTimeToPtr(lastUsedAt), sqlNullTimeToPtr(revokedAt),
		active, usageCount, ipAllowlist, createdAt, createdBy, revokedBy, revokeReason,
	)
	return key, nil
}
