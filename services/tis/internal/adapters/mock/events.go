package mock

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// EventPublisher is a mock implementation that logs events to stdout.
type EventPublisher struct{}

// NewEventPublisher creates a mock event publisher.
func NewEventPublisher() *EventPublisher {
	return &EventPublisher{}
}

// PublishTenantCreated logs the event.
func (m *EventPublisher) PublishTenantCreated(_ context.Context, event domain.TenantCreatedEvent) error {
	fmt.Printf("[MOCK EVENT] TenantCreated: %s / %s\n", event.TenantID, event.MSPID)
	return nil
}

// PublishIdentityEnrolled logs the event.
func (m *EventPublisher) PublishIdentityEnrolled(_ context.Context, event domain.IdentityEnrolledEvent) error {
	fmt.Printf("[MOCK EVENT] IdentityEnrolled: %s / %s\n", event.IdentityID, event.EnrollmentID)
	return nil
}

// PublishIdentityRevoked logs the event.
func (m *EventPublisher) PublishIdentityRevoked(_ context.Context, event domain.IdentityRevokedEvent) error {
	fmt.Printf("[MOCK EVENT] IdentityRevoked: %s / %s\n", event.IdentityID, event.Reason)
	return nil
}

// PublishCertificateRenewed logs the event.
func (m *EventPublisher) PublishCertificateRenewed(_ context.Context, event domain.CertificateRenewedEvent) error {
	fmt.Printf("[MOCK EVENT] CertificateRenewed: %s / %s\n", event.IdentityID, event.NewSerialNumber)
	return nil
}

// Ensure interface compliance.
var _ domain.EventPublisher = (*EventPublisher)(nil)
