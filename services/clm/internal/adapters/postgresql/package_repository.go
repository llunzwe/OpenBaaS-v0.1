package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// PackageRepository implements domain.PackageRepository using PostgreSQL.
type PackageRepository struct {
	db *sql.DB
}

// NewPackageRepository creates a new PostgreSQL-backed package repository.
func NewPackageRepository(db *sql.DB) *PackageRepository {
	return &PackageRepository{db: db}
}

// Save persists a package.
func (r *PackageRepository) Save(ctx context.Context, pkg *domain.ChaincodePackage) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, pkg)
	})
}

func (r *PackageRepository) save(ctx context.Context, pkg *domain.ChaincodePackage) error {
	query := `
		INSERT INTO clm.packages (chaincode_id, version, package_type, checksum, package_size, language, channel_id, tenant_id, submitted_at, submitted_by, package_bytes_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, submitted_at
	`
	var id string
	var submittedAt time.Time
	err := r.db.QueryRowContext(ctx, query,
		pkg.ChaincodeID(), pkg.Version(), string(pkg.Type()), pkg.Checksum(), pkg.PackageSize(),
		pkg.Language(), pkg.ChannelID(), pkg.TenantID(), pkg.SubmittedAt(), pkg.SubmittedBy(), pkg.PackageBytesHash(),
	).Scan(&id, &submittedAt)
	if err != nil {
		return fmt.Errorf("insert package failed: %w", err)
	}
	pkg.SetID(id)
	return nil
}

// FindByID retrieves a package by ID.
func (r *PackageRepository) FindByID(ctx context.Context, id string) (*domain.ChaincodePackage, error) {
	var pkg *domain.ChaincodePackage
	err := withRetry(ctx, func() error {
		var err error
		pkg, err = r.findByID(ctx, id)
		return err
	})
	return pkg, err
}

func (r *PackageRepository) findByID(ctx context.Context, id string) (*domain.ChaincodePackage, error) {
	query := `
		SELECT id, chaincode_id, version, package_type, checksum, package_size, language, channel_id, tenant_id, submitted_at, submitted_by, package_bytes_hash
		FROM clm.packages
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanPackage(row)
}

// FindByChaincodeID retrieves packages by chaincode ID.
func (r *PackageRepository) FindByChaincodeID(ctx context.Context, chaincodeID string) ([]*domain.ChaincodePackage, error) {
	var packages []*domain.ChaincodePackage
	err := withRetry(ctx, func() error {
		var err error
		packages, err = r.findByChaincodeID(ctx, chaincodeID)
		return err
	})
	return packages, err
}

func (r *PackageRepository) findByChaincodeID(ctx context.Context, chaincodeID string) ([]*domain.ChaincodePackage, error) {
	query := `
		SELECT id, chaincode_id, version, package_type, checksum, package_size, language, channel_id, tenant_id, submitted_at, submitted_by, package_bytes_hash
		FROM clm.packages
		WHERE chaincode_id = $1
		ORDER BY submitted_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, chaincodeID)
	if err != nil {
		return nil, fmt.Errorf("list packages failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.ChaincodePackage
	for rows.Next() {
		pkg, err := r.scanPackage(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, pkg)
	}
	return result, rows.Err()
}

func (r *PackageRepository) scanPackage(row interface {
	Scan(dest ...any) error
}) (*domain.ChaincodePackage, error) {
	var id, chaincodeID, version, packageType, language, channelID, tenantID, submittedBy string
	var checksum, packageBytesHash []byte
	var packageSize int64
	var submittedAt time.Time

	err := row.Scan(&id, &chaincodeID, &version, &packageType, &checksum, &packageSize, &language, &channelID, &tenantID, &submittedAt, &submittedBy, &packageBytesHash)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("package not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan package failed: %w", err)
	}

	pkg := domain.ReconstructChaincodePackage(
		id, chaincodeID, version, domain.PackageType(packageType), checksum, packageSize,
		language, channelID, tenantID, submittedBy, packageBytesHash, submittedAt,
	)
	return pkg, nil
}
