package postgresql

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// AuditRecordRepository implements domain.AuditRecordRepository using PostgreSQL.
type AuditRecordRepository struct {
	db *sql.DB
}

// NewAuditRecordRepository creates a new PostgreSQL-backed audit record repository.
func NewAuditRecordRepository(db *sql.DB) *AuditRecordRepository {
	return &AuditRecordRepository{db: db}
}

// GetIdentityLoginHistory retrieves login history for an identity.
func (r *AuditRecordRepository) GetIdentityLoginHistory(ctx context.Context, identityID string, startTime, endTime *time.Time, limit, offset int) ([]*domain.IdentityLoginHistory, error) {
	var entries []*domain.IdentityLoginHistory
	err := withRetry(ctx, func() error {
		var err error
		entries, err = r.getIdentityLoginHistory(ctx, identityID, startTime, endTime, limit, offset)
		return err
	})
	return entries, err
}

func (r *AuditRecordRepository) getIdentityLoginHistory(ctx context.Context, identityID string, startTime, endTime *time.Time, limit, offset int) ([]*domain.IdentityLoginHistory, error) {
	query := `
		SELECT id, identity_id, tenant_id, login_at, ip_address, user_agent, success, failure_reason, mfa_type_used, mfa_success, session_id, geographic_region
		FROM tis.identity_login_history
		WHERE identity_id = $1
	`
	args := []any{identityID}
	if startTime != nil {
		args = append(args, *startTime)
		query += fmt.Sprintf(" AND login_at >= $%d", len(args))
	}
	if endTime != nil {
		args = append(args, *endTime)
		query += fmt.Sprintf(" AND login_at <= $%d", len(args))
	}
	query += " ORDER BY login_at DESC"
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
		return nil, fmt.Errorf("list login_history failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.IdentityLoginHistory
	for rows.Next() {
		var id, identityID, tenantID, ipAddress, userAgent, failureReason, mfaTypeUsed, sessionID, geographicRegion string
		var loginAt time.Time
		var success, mfaSuccess bool
		err := rows.Scan(&id, &identityID, &tenantID, &loginAt, &ipAddress, &userAgent, &success, &failureReason, &mfaTypeUsed, &mfaSuccess, &sessionID, &geographicRegion)
		if err != nil {
			return nil, fmt.Errorf("scan login_history failed: %w", err)
		}
		result = append(result, &domain.IdentityLoginHistory{
			ID:               id,
			IdentityID:       identityID,
			TenantID:         tenantID,
			LoginAt:          loginAt,
			IPAddress:        ipAddress,
			UserAgent:        userAgent,
			Success:          success,
			FailureReason:    failureReason,
			MfaTypeUsed:      mfaTypeUsed,
			MfaSuccess:       mfaSuccess,
			SessionID:        sessionID,
			GeographicRegion: geographicRegion,
		})
	}
	return result, rows.Err()
}

// GetTenantHistory retrieves versioned tenant history records.
func (r *AuditRecordRepository) GetTenantHistory(ctx context.Context, tenantID string, startVersion, endVersion int32, limit, offset int) ([]*domain.TenantHistoryRecord, error) {
	var records []*domain.TenantHistoryRecord
	err := withRetry(ctx, func() error {
		var err error
		records, err = r.getTenantHistory(ctx, tenantID, startVersion, endVersion, limit, offset)
		return err
	})
	return records, err
}

func (r *AuditRecordRepository) getTenantHistory(ctx context.Context, tenantID string, startVersion, endVersion int32, limit, offset int) ([]*domain.TenantHistoryRecord, error) {
	query := `
		SELECT id, msp_id, legal_name, status, root_cert, intermediate_cert, tier, admin_email, version, created_at, updated_at, created_by, previous_hash, row_hash
		FROM tis.tenants
		WHERE id = $1
	`
	args := []any{tenantID}
	if startVersion > 0 {
		args = append(args, startVersion)
		query += fmt.Sprintf(" AND version >= $%d", len(args))
	}
	if endVersion > 0 {
		args = append(args, endVersion)
		query += fmt.Sprintf(" AND version <= $%d", len(args))
	}
	query += " ORDER BY version ASC"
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
		return nil, fmt.Errorf("list tenant_history failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.TenantHistoryRecord
	for rows.Next() {
		var id, mspID, legalName, status, rootCert, intermediateCert, tier, adminEmail string
		var version int32
		var createdAt, updatedAt time.Time
		var createdBy string
		var prevHash, rowHash []byte
		err := rows.Scan(&id, &mspID, &legalName, &status, &rootCert, &intermediateCert, &tier, &adminEmail, &version, &createdAt, &updatedAt, &createdBy, &prevHash, &rowHash)
		if err != nil {
			return nil, fmt.Errorf("scan tenant_history failed: %w", err)
		}
		result = append(result, &domain.TenantHistoryRecord{
			ID:               id,
			MspID:            mspID,
			LegalName:        legalName,
			Status:           domain.TenantStatus(status),
			RootCert:         rootCert,
			IntermediateCert: intermediateCert,
			Tier:             tier,
			AdminEmail:       adminEmail,
			Version:          version,
			CreatedAt:        createdAt,
			UpdatedAt:        updatedAt,
			CreatedBy:        createdBy,
			PrevHash:         string(prevHash),
			RowHash:          string(rowHash),
		})
	}
	return result, rows.Err()
}

// GetTenantHashChain retrieves the hash chain for a tenant to verify integrity.
func (r *AuditRecordRepository) GetTenantHashChain(ctx context.Context, tenantID string) ([]*domain.HashChainLink, error) {
	var links []*domain.HashChainLink
	err := withRetry(ctx, func() error {
		var err error
		links, err = r.getTenantHashChain(ctx, tenantID)
		return err
	})
	return links, err
}

func (r *AuditRecordRepository) getTenantHashChain(ctx context.Context, tenantID string) ([]*domain.HashChainLink, error) {
	query := `
		SELECT version, row_hash, previous_hash
		FROM tis.tenants
		WHERE id = $1
		ORDER BY version ASC
	`
	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list hash_chain failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.HashChainLink
	for rows.Next() {
		var version int32
		var rowHash, prevHash []byte
		err := rows.Scan(&version, &rowHash, &prevHash)
		if err != nil {
			return nil, fmt.Errorf("scan hash_chain failed: %w", err)
		}
		result = append(result, &domain.HashChainLink{
			Version:  version,
			RowHash:  string(rowHash),
			PrevHash: string(prevHash),
		})
	}
	return result, rows.Err()
}

// ComputeRowHash recomputes the expected row hash for a tenant history record.
func ComputeRowHash(id, mspID, legalName, status, tier, adminEmail, rootCert, prevHash string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%s|%s|%s|%s|%s",
		mspID, legalName, status, tier, adminEmail, rootCert, prevHash, id,
	)
	return hex.EncodeToString(h.Sum(nil))
}
