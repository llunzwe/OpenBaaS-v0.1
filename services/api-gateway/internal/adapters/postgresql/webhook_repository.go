package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
)

// WebhookRepository implements domain webhook persistence using PostgreSQL.
type WebhookRepository struct {
	db *sql.DB
}

// NewWebhookRepository creates a new PostgreSQL-backed webhook repository.
func NewWebhookRepository(db *sql.DB) (*WebhookRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("db is required")
	}
	return &WebhookRepository{db: db}, nil
}

// Save persists a webhook subscription. If the ID is empty, a new row is inserted;
// otherwise the existing row is updated.
func (r *WebhookRepository) Save(ctx context.Context, sub *domain.WebhookSubscription) error {
	if sub.ID == "" {
		query := `
			INSERT INTO shared.webhook_subscriptions (tenant_id, channel_id, chaincode_id, url, secret_hash, event_types, active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id
		`
		err := r.db.QueryRowContext(ctx, query,
			sub.TenantID, sub.ChannelID, sub.ChaincodeID, sub.URL,
			sub.SecretHash, pq.Array(sub.EventTypes), sub.Active,
			sub.CreatedAt, sub.UpdatedAt,
		).Scan(&sub.ID)
		if err != nil {
			return fmt.Errorf("insert webhook subscription failed: %w", err)
		}
		return nil
	}

	query := `
		UPDATE shared.webhook_subscriptions
		SET url = $1,
		    secret_hash = $2,
		    event_types = $3,
		    active = $4,
		    updated_at = $5
		WHERE id = $6 AND tenant_id = $7
	`
	_, err := r.db.ExecContext(ctx, query,
		sub.URL, sub.SecretHash, pq.Array(sub.EventTypes), sub.Active,
		sub.UpdatedAt, sub.ID, sub.TenantID,
	)
	if err != nil {
		return fmt.Errorf("update webhook subscription failed: %w", err)
	}
	return nil
}

// GetByTenant returns all webhook subscriptions for the given tenant.
func (r *WebhookRepository) GetByTenant(ctx context.Context, tenantID string) ([]domain.WebhookSubscription, error) {
	query := `
		SELECT id, tenant_id, channel_id, chaincode_id, url, secret_hash, event_types, active, created_at, updated_at
		FROM shared.webhook_subscriptions
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("query webhooks by tenant failed: %w", err)
	}
	defer rows.Close()

	var subs []domain.WebhookSubscription
	for rows.Next() {
		var sub domain.WebhookSubscription
		var eventTypes []string
		err := rows.Scan(
			&sub.ID, &sub.TenantID, &sub.ChannelID, &sub.ChaincodeID, &sub.URL,
			&sub.SecretHash, pq.Array(&eventTypes), &sub.Active, &sub.CreatedAt, &sub.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan webhook subscription failed: %w", err)
		}
		sub.EventTypes = eventTypes
		subs = append(subs, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate webhook subscriptions failed: %w", err)
	}
	return subs, nil
}

// GetActiveByTenant returns only active webhook subscriptions for the given tenant.
func (r *WebhookRepository) GetActiveByTenant(ctx context.Context, tenantID string) ([]domain.WebhookSubscription, error) {
	query := `
		SELECT id, tenant_id, channel_id, chaincode_id, url, secret_hash, event_types, active, created_at, updated_at
		FROM shared.webhook_subscriptions
		WHERE tenant_id = $1 AND active = true
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("query active webhooks by tenant failed: %w", err)
	}
	defer rows.Close()

	var subs []domain.WebhookSubscription
	for rows.Next() {
		var sub domain.WebhookSubscription
		var eventTypes []string
		err := rows.Scan(
			&sub.ID, &sub.TenantID, &sub.ChannelID, &sub.ChaincodeID, &sub.URL,
			&sub.SecretHash, pq.Array(&eventTypes), &sub.Active, &sub.CreatedAt, &sub.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan webhook subscription failed: %w", err)
		}
		sub.EventTypes = eventTypes
		subs = append(subs, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate webhook subscriptions failed: %w", err)
	}
	return subs, nil
}

// Delete removes a webhook subscription by id and tenant_id.
func (r *WebhookRepository) Delete(ctx context.Context, id, tenantID string) error {
	query := `DELETE FROM shared.webhook_subscriptions WHERE id = $1 AND tenant_id = $2`
	res, err := r.db.ExecContext(ctx, query, id, tenantID)
	if err != nil {
		return fmt.Errorf("delete webhook subscription failed: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected failed: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("webhook subscription not found")
	}
	return nil
}
