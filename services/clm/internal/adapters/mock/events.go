package mock

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// EventPublisher is a mock implementation that logs events to stdout.
type EventPublisher struct{}

// NewEventPublisher creates a mock event publisher.
func NewEventPublisher() *EventPublisher {
	return &EventPublisher{}
}

// PublishPackageSubmitted logs the event.
func (m *EventPublisher) PublishPackageSubmitted(_ context.Context, event domain.PackageSubmittedEvent) error {
	fmt.Printf("[MOCK EVENT] PackageSubmitted: %s / %s\n", event.PackageID, event.ChaincodeID)
	return nil
}

// PublishDeploymentCommitted logs the event.
func (m *EventPublisher) PublishDeploymentCommitted(_ context.Context, event domain.DeploymentCommittedEvent) error {
	fmt.Printf("[MOCK EVENT] DeploymentCommitted: %s / %s\n", event.DeploymentID, event.ChaincodeID)
	return nil
}

// PublishEmergencyHalt logs the event.
func (m *EventPublisher) PublishEmergencyHalt(_ context.Context, event domain.EmergencyHaltEvent) error {
	fmt.Printf("[MOCK EVENT] EmergencyHalt: %s / %s\n", event.DeploymentID, event.Reason)
	return nil
}

// Ensure interface compliance.
var _ domain.EventPublisher = (*EventPublisher)(nil)
