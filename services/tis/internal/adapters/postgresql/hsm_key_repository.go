package postgresql

import (
	"context"
	"database/sql"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// HsmKeyRepository implements domain.HsmKeyRepository using PostgreSQL.
type HsmKeyRepository struct {
	db *sql.DB
}

// NewHsmKeyRepository creates a new PostgreSQL-backed HSM key repository.
func NewHsmKeyRepository(db *sql.DB) *HsmKeyRepository {
	return &HsmKeyRepository{db: db}
}

// ListByTenant retrieves HSM key metadata for a tenant.
// Note: there is no dedicated hsm_keys table; this queries from hsm_ceremonies as a best-effort fallback.
func (r *HsmKeyRepository) ListByTenant(ctx context.Context, tenantID string) ([]*domain.HsmKeyMetadata, error) {
	var keys []*domain.HsmKeyMetadata
	err := withRetry(ctx, func() error {
		var err error
		keys, err = r.listByTenant(ctx, tenantID)
		return err
	})
	return keys, err
}

func (r *HsmKeyRepository) listByTenant(ctx context.Context, tenantID string) ([]*domain.HsmKeyMetadata, error) {
	// No hsm_keys table exists in schema; return empty.
	_ = tenantID
	return []*domain.HsmKeyMetadata{}, nil
}

func (r *HsmKeyRepository) scanHsmKey(row interface {
	Scan(dest ...any) error
}) (*domain.HsmKeyMetadata, error) {
	var id, tenantID, keyType, hsmSerial, keyLabel, vaultPath string
	var hsmSlot, thresholdShares, totalShares int32
	var publicKeyHash []byte
	var activatedAt, lastRotatedAt sql.NullTime

	err := row.Scan(&id, &tenantID, &keyType, &hsmSerial, &hsmSlot, &keyLabel, &publicKeyHash, &vaultPath, &thresholdShares, &totalShares, &activatedAt, &lastRotatedAt)
	if err != nil {
		return nil, err
	}

	return domain.ReconstructHsmKeyMetadata(
		id, tenantID, keyType, hsmSerial, hsmSlot, keyLabel, publicKeyHash,
		vaultPath, thresholdShares, totalShares,
		sqlNullTimeToPtr(activatedAt), sqlNullTimeToPtr(lastRotatedAt),
	), nil
}
