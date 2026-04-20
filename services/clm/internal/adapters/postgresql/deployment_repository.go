package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// DeploymentRepository implements domain.DeploymentRepository using PostgreSQL.
type DeploymentRepository struct {
	db *sql.DB
}

// NewDeploymentRepository creates a new PostgreSQL-backed deployment repository.
func NewDeploymentRepository(db *sql.DB) *DeploymentRepository {
	return &DeploymentRepository{db: db}
}

// Save persists a deployment.
func (r *DeploymentRepository) Save(ctx context.Context, deployment *domain.DeploymentRecord) error {
	return withRetry(ctx, func() error {
		return r.save(ctx, deployment)
	})
}

func (r *DeploymentRepository) save(ctx context.Context, deployment *domain.DeploymentRecord) error {
	query := `
		INSERT INTO clm.deployments (chaincode_id, version, sequence, status, package_checksum, committed_block, tenant_id, channel_id, submitted_at, committed_at, committed_by, package_id, definition_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, submitted_at
	`
	var id string
	var submittedAt time.Time
	err := r.db.QueryRowContext(ctx, query,
		deployment.ChaincodeID(), deployment.Version(), deployment.Sequence(), string(deployment.Status()),
		deployment.PackageChecksum(), deployment.CommittedBlock(), deployment.TenantID(), deployment.ChannelID(),
		deployment.SubmittedAt(), deployment.CommittedAt(), deployment.CommittedBy(), deployment.PackageID(), deployment.DefinitionHash(),
	).Scan(&id, &submittedAt)
	if err != nil {
		return fmt.Errorf("insert deployment failed: %w", err)
	}
	deployment.SetID(id)
	return nil
}

// FindByID retrieves a deployment by ID.
func (r *DeploymentRepository) FindByID(ctx context.Context, id string) (*domain.DeploymentRecord, error) {
	var deployment *domain.DeploymentRecord
	err := withRetry(ctx, func() error {
		var err error
		deployment, err = r.findByID(ctx, id)
		return err
	})
	return deployment, err
}

func (r *DeploymentRepository) findByID(ctx context.Context, id string) (*domain.DeploymentRecord, error) {
	query := `
		SELECT id, chaincode_id, version, sequence, status, package_checksum, committed_block, tenant_id, channel_id, submitted_at, committed_at, committed_by, package_id, definition_hash
		FROM clm.deployments
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanDeployment(row)
}

// ListByChannel retrieves deployments by channel with optional filtering.
func (r *DeploymentRepository) ListByChannel(ctx context.Context, channelID string, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	var deployments []*domain.DeploymentRecord
	err := withRetry(ctx, func() error {
		var err error
		deployments, err = r.listByChannel(ctx, channelID, status, limit, offset)
		return err
	})
	return deployments, err
}

func (r *DeploymentRepository) listByChannel(ctx context.Context, channelID string, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	query := `
		SELECT id, chaincode_id, version, sequence, status, package_checksum, committed_block, tenant_id, channel_id, submitted_at, committed_at, committed_by, package_id, definition_hash
		FROM clm.deployments
		WHERE channel_id = $1
	`
	args := []any{channelID}
	if status != nil {
		query += fmt.Sprintf(" AND status = $%d", len(args)+1)
		args = append(args, string(*status))
	}
	query += ` ORDER BY submitted_at DESC`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, limit)
	}
	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", len(args)+1)
		args = append(args, offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list deployments failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.DeploymentRecord
	for rows.Next() {
		deployment, err := r.scanDeployment(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, deployment)
	}
	return result, rows.Err()
}

// ListByChaincode retrieves deployments by chaincode with optional filtering.
func (r *DeploymentRepository) ListByChaincode(ctx context.Context, chaincodeID string, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	var deployments []*domain.DeploymentRecord
	err := withRetry(ctx, func() error {
		var err error
		deployments, err = r.listByChaincode(ctx, chaincodeID, status, limit, offset)
		return err
	})
	return deployments, err
}

func (r *DeploymentRepository) listByChaincode(ctx context.Context, chaincodeID string, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	query := `
		SELECT id, chaincode_id, version, sequence, status, package_checksum, committed_block, tenant_id, channel_id, submitted_at, committed_at, committed_by, package_id, definition_hash
		FROM clm.deployments
		WHERE chaincode_id = $1
	`
	args := []any{chaincodeID}
	if status != nil {
		query += fmt.Sprintf(" AND status = $%d", len(args)+1)
		args = append(args, string(*status))
	}
	query += ` ORDER BY submitted_at DESC`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, limit)
	}
	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", len(args)+1)
		args = append(args, offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list deployments failed: %w", err)
	}
	defer rows.Close()

	var result []*domain.DeploymentRecord
	for rows.Next() {
		deployment, err := r.scanDeployment(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, deployment)
	}
	return result, rows.Err()
}

// UpdateStatus updates the status of a deployment.
func (r *DeploymentRepository) UpdateStatus(ctx context.Context, id string, status domain.DeploymentStatus, actor string) error {
	return withRetry(ctx, func() error {
		return r.updateStatus(ctx, id, status, actor)
	})
}

func (r *DeploymentRepository) updateStatus(ctx context.Context, id string, status domain.DeploymentStatus, actor string) error {
	query := `
		UPDATE clm.deployments
		SET status = $2, committed_by = $3
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id, string(status), actor)
	if err != nil {
		return fmt.Errorf("update deployment status failed: %w", err)
	}
	return nil
}

func (r *DeploymentRepository) scanDeployment(row interface {
	Scan(dest ...any) error
}) (*domain.DeploymentRecord, error) {
	var id, chaincodeID, version, sequence, status, committedBlock, tenantID, channelID, committedBy, packageID string
	var packageChecksum, definitionHash []byte
	var submittedAt time.Time
	var committedAt sql.NullTime

	err := row.Scan(&id, &chaincodeID, &version, &sequence, &status, &packageChecksum, &committedBlock, &tenantID, &channelID, &submittedAt, &committedAt, &committedBy, &packageID, &definitionHash)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("deployment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan deployment failed: %w", err)
	}

	var ca *time.Time
	if committedAt.Valid {
		ca = &committedAt.Time
	}

	deployment := domain.ReconstructDeploymentRecord(
		id, chaincodeID, version, sequence, domain.DeploymentStatus(status), packageChecksum,
		committedBlock, tenantID, channelID, submittedAt, ca, committedBy, packageID, definitionHash, nil,
	)
	return deployment, nil
}
