package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// CRLRepository implements persistence for CRL cache entries.
type CRLRepository struct {
	db *sql.DB
}

// NewCRLRepository creates a new PostgreSQL-backed CRL repository.
func NewCRLRepository(db *sql.DB) *CRLRepository {
	return &CRLRepository{db: db}
}

// GetCachedCRL retrieves the cached CRL for the given MSP ID.
func (r *CRLRepository) GetCachedCRL(ctx context.Context, mspID string) (*domain.CRLCacheEntry, error) {
	query := `
		SELECT msp_id, crl_der, generated_at, expires_at, cached_at
		FROM tis.crl_cache
		WHERE msp_id = $1
	`
	row := r.db.QueryRowContext(ctx, query, mspID)

	var entry domain.CRLCacheEntry
	var cachedAt sql.NullTime
	err := row.Scan(&entry.MSPID, &entry.CRLDER, &entry.GeneratedAt, &entry.ExpiresAt, &cachedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("crl cache entry not found for msp %s", mspID)
	}
	if err != nil {
		return nil, fmt.Errorf("scan crl cache failed: %w", err)
	}
	if cachedAt.Valid {
		entry.CachedAt = cachedAt.Time
	}
	return &entry, nil
}

// StoreCRL persists a CRL cache entry. Upserts on conflict.
func (r *CRLRepository) StoreCRL(ctx context.Context, entry *domain.CRLCacheEntry) error {
	query := `
		INSERT INTO tis.crl_cache (msp_id, crl_der, generated_at, expires_at, cached_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (msp_id) DO UPDATE SET
			crl_der = EXCLUDED.crl_der,
			generated_at = EXCLUDED.generated_at,
			expires_at = EXCLUDED.expires_at,
			cached_at = EXCLUDED.cached_at
	`
	_, err := r.db.ExecContext(ctx, query,
		entry.MSPID, entry.CRLDER, entry.GeneratedAt, entry.ExpiresAt, entry.CachedAt,
	)
	if err != nil {
		return fmt.Errorf("store crl failed: %w", err)
	}
	return nil
}

// IsCacheValid returns true if a valid cached CRL exists for the MSP ID.
func (r *CRLRepository) IsCacheValid(ctx context.Context, mspID string) (bool, error) {
	query := `
		SELECT 1 FROM tis.crl_cache
		WHERE msp_id = $1
		  AND expires_at > $2
		  AND cached_at > $3
		LIMIT 1
	`
	now := time.Now().UTC()
	minCachedAt := now.Add(-domain.CRLMaxStaleness)
	var exists int
	err := r.db.QueryRowContext(ctx, query, mspID, now, minCachedAt).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("cache validity check failed: %w", err)
	}
	return true, nil
}
