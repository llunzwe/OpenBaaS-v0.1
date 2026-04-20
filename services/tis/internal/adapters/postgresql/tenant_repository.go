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

// TenantRepository implements domain.TenantRepository using PostgreSQL.
type TenantRepository struct {
	db *sql.DB
}

// NewTenantRepository creates a new PostgreSQL-backed tenant repository.
func NewTenantRepository(db *sql.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

// Save persists a tenant. For hash-chained tables, this is always an INSERT.
func (r *TenantRepository) Save(ctx context.Context, tenant *domain.Tenant) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, tenant)
	})
}

func (r *TenantRepository) save(ctx context.Context, tenant *domain.Tenant) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Compute hash-chain fields for tamper-evident audit trail
	previousHash, err := r.getLatestRowHash(ctx, tx, tenant.ID())
	if err != nil {
		return fmt.Errorf("fetch previous hash: %w", err)
	}

	rowHash := computeTenantRowHash(tenant, previousHash)

	query := `
		INSERT INTO tis.tenants (msp_id, legal_name, status, root_cert, intermediate_cert, tier, admin_email, version, created_by, previous_hash, row_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8, $9, $10)
		RETURNING id, created_at
	`
	var id string
	var createdAt time.Time
	err = tx.QueryRowContext(ctx, query,
		tenant.MSPID(), tenant.LegalName(), string(tenant.Status()),
		tenant.RootCert(), tenant.IntermediateCert(), tenant.Tier(), tenant.AdminEmail(),
		"system", // TODO: pass actual SPIFFE ID from request context
		previousHash, rowHash,
	).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("insert tenant failed: %w", err)
	}
	tenant.SetID(id)
	return tx.Commit()
}

// FindByID retrieves the latest version of a tenant by ID.
func (r *TenantRepository) FindByID(ctx context.Context, id string) (*domain.Tenant, error) {
	var tenant *domain.Tenant
	err := withRetry(ctx, func() error {
		var err error
		tenant, err = r.findByID(ctx, id)
		return err
	})
	return tenant, err
}

func (r *TenantRepository) findByID(ctx context.Context, id string) (*domain.Tenant, error) {
	query := `
		SELECT id, msp_id, legal_name, status, root_cert, intermediate_cert, tier, admin_email, created_at, updated_at
		FROM tis.tenants
		WHERE id = $1
		ORDER BY version DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanTenant(row)
}

// FindByMSPID retrieves the latest version of a tenant by MSP ID.
func (r *TenantRepository) FindByMSPID(ctx context.Context, mspID domain.MSPIdentifier) (*domain.Tenant, error) {
	var tenant *domain.Tenant
	err := withRetry(ctx, func() error {
		var err error
		tenant, err = r.findByMSPID(ctx, mspID)
		return err
	})
	return tenant, err
}

func (r *TenantRepository) findByMSPID(ctx context.Context, mspID domain.MSPIdentifier) (*domain.Tenant, error) {
	query := `
		SELECT id, msp_id, legal_name, status, root_cert, intermediate_cert, tier, admin_email, created_at, updated_at
		FROM tis.tenants
		WHERE msp_id = $1
		ORDER BY version DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, string(mspID))
	return r.scanTenant(row)
}

// ExistsByMSPID checks if any tenant has the given MSP ID.
func (r *TenantRepository) ExistsByMSPID(ctx context.Context, mspID domain.MSPIdentifier) (bool, error) {
	var exists bool
	err := withRetry(ctx, func() error {
		var err error
		exists, err = r.existsByMSPID(ctx, mspID)
		return err
	})
	return exists, err
}

func (r *TenantRepository) existsByMSPID(ctx context.Context, mspID domain.MSPIdentifier) (bool, error) {
	query := `SELECT 1 FROM tis.tenants WHERE msp_id = $1 LIMIT 1`
	var one int
	err := r.db.QueryRowContext(ctx, query, string(mspID)).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("exists check failed: %w", err)
	}
	return true, nil
}

// UpdateStatus appends a new row with the updated status (append-only pattern).
func (r *TenantRepository) UpdateStatus(ctx context.Context, id string, status domain.TenantStatus, actor string) error {
	return withRetry(ctx, func() error {
		return r.updateStatus(ctx, id, status, actor)
	})
}

func (r *TenantRepository) updateStatus(ctx context.Context, id string, status domain.TenantStatus, actor string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	previousHash, err := r.getLatestRowHash(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("fetch previous hash: %w", err)
	}

	query := `
		INSERT INTO tis.tenants (id, msp_id, legal_name, status, root_cert, intermediate_cert, tier, admin_email, version, created_by, previous_hash, row_hash)
		SELECT id, msp_id, legal_name, $2, root_cert, intermediate_cert, tier, admin_email,
		       (SELECT COALESCE(MAX(version), 0) + 1 FROM tis.tenants WHERE id = $1),
		       $3,
		       $4,
		       $5
		FROM tis.tenants
		WHERE id = $1
		ORDER BY version DESC
		LIMIT 1
	`
	// Row hash for status update: hash(id + status + actor + previous_hash)
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%s", id, string(status), actor, previousHash)
	rowHash := hex.EncodeToString(h.Sum(nil))

	_, err = tx.ExecContext(ctx, query, id, string(status), actor, previousHash, rowHash)
	if err != nil {
		return fmt.Errorf("update tenant status failed: %w", err)
	}
	return tx.Commit()
}

// ListAll retrieves tenants with optional status filter and pagination.
func (r *TenantRepository) ListAll(ctx context.Context, status *domain.TenantStatus, limit, offset int) ([]*domain.Tenant, error) {
	var tenants []*domain.Tenant
	err := withRetry(ctx, func() error {
		var err error
		tenants, err = r.listAll(ctx, status, limit, offset)
		return err
	})
	return tenants, err
}

func (r *TenantRepository) listAll(ctx context.Context, status *domain.TenantStatus, limit, offset int) ([]*domain.Tenant, error) {
	query := `
		SELECT DISTINCT ON (id) id, msp_id, legal_name, status, root_cert, intermediate_cert, tier, admin_email, created_at, updated_at
		FROM tis.tenants
	`
	var args []any
	var where string
	if status != nil {
		where = " WHERE status = $1"
		args = append(args, string(*status))
	}
	query += where + ` ORDER BY id, version DESC`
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
		return nil, fmt.Errorf("list tenants failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.Tenant
	for rows.Next() {
		tenant, err := r.scanTenant(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, tenant)
	}
	return result, rows.Err()
}

func (r *TenantRepository) getLatestRowHash(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	query := `SELECT row_hash FROM tis.tenants WHERE id = $1 ORDER BY version DESC LIMIT 1 FOR UPDATE`
	var hash string
	err := tx.QueryRowContext(ctx, query, id).Scan(&hash)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return hash, nil
}

func computeTenantRowHash(tenant *domain.Tenant, previousHash string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%s|%s|%s|%s",
		string(tenant.MSPID()), tenant.LegalName(), string(tenant.Status()),
		tenant.Tier(), tenant.AdminEmail(), tenant.RootCert(), previousHash,
	)
	return hex.EncodeToString(h.Sum(nil))
}

func (r *TenantRepository) scanTenant(row interface {
	Scan(dest ...any) error
}) (*domain.Tenant, error) {
	var id, mspID, legalName, status, tier, adminEmail string
	var rootCert, intermediateCert sql.NullString
	var createdAt, updatedAt time.Time

	err := row.Scan(&id, &mspID, &legalName, &status, &rootCert, &intermediateCert, &tier, &adminEmail, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tenant not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan tenant failed: %w", err)
	}

	msp, err := domain.NewMSPIdentifier(mspID)
	if err != nil {
		return nil, err
	}

	var rc, ic string
	if rootCert.Valid {
		rc = rootCert.String
	}
	if intermediateCert.Valid {
		ic = intermediateCert.String
	}

	tenant := domain.ReconstructTenant(id, msp, legalName, tier, adminEmail, domain.TenantStatus(status), rc, ic, createdAt, updatedAt)
	return tenant, nil
}
