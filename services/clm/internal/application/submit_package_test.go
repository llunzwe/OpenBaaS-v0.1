package application_test

import (
	"context"
	"testing"

	"github.com/sovereign-baas-kernel/services/clm/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/clm/internal/application"
	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

func TestSubmitPackageHandler(t *testing.T) {
	ctx := context.Background()
	pkgRepo := mock.NewPackageRepository()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()
	idempotency := mock.NewIdempotencyStore()

	handler := application.NewSubmitPackageHandler(pkgRepo, auditLog, publisher, idempotency)

	t.Run("successful package submission", func(t *testing.T) {
		cmd := application.SubmitPackageCommand{
			ChaincodeID:    "mycc",
			Version:        "1.0",
			PackageTarball: []byte("tarball-data"),
			Language:       "go",
			ChannelID:      "mychannel",
			PackageType:    domain.PackageTypeSourceArchive,
			TenantID:       "tenant-1",
			SubmittedBy:    "spiffe://test/user",
			CorrelationID:  "corr-123",
		}

		pkg, err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if pkg.ID() == "" {
			t.Error("expected package to have an ID after creation")
		}
		if pkg.ChaincodeID() != "mycc" {
			t.Errorf("expected chaincodeID mycc, got %s", pkg.ChaincodeID())
		}
		if len(auditLog.Events) != 1 {
			t.Errorf("expected 1 audit event, got %d", len(auditLog.Events))
		}
	})

	t.Run("idempotent submission", func(t *testing.T) {
		cmd := application.SubmitPackageCommand{
			ChaincodeID:    "mycc",
			Version:        "2.0",
			PackageTarball: []byte("tarball-data-2"),
			Language:       "go",
			ChannelID:      "mychannel",
			PackageType:    domain.PackageTypeSourceArchive,
			TenantID:       "tenant-1",
			SubmittedBy:    "spiffe://test/user",
			CorrelationID:  "corr-idem-1",
		}

		pkg1, err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error on first submission: %v", err)
		}

		pkg2, err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error on second submission: %v", err)
		}

		if pkg1.ID() != pkg2.ID() {
			t.Error("expected idempotent submission to return same package")
		}
	})

	t.Run("missing chaincode_id rejected", func(t *testing.T) {
		cmd := application.SubmitPackageCommand{
			ChaincodeID:    "",
			Version:        "1.0",
			PackageTarball: []byte("tarball-data"),
			Language:       "go",
			ChannelID:      "mychannel",
			PackageType:    domain.PackageTypeSourceArchive,
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for empty chaincode_id")
		}
	})

	t.Run("missing channel_id rejected", func(t *testing.T) {
		cmd := application.SubmitPackageCommand{
			ChaincodeID:    "mycc",
			Version:        "1.0",
			PackageTarball: []byte("tarball-data"),
			Language:       "go",
			ChannelID:      "",
			PackageType:    domain.PackageTypeSourceArchive,
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for empty channel_id")
		}
	})

	t.Run("checksum validation fails on tampered data", func(t *testing.T) {
		// This test verifies the aggregate validates checksum during creation
		cmd := application.SubmitPackageCommand{
			ChaincodeID:    "mycc",
			Version:        "1.0",
			PackageTarball: []byte("original-data"),
			Language:       "go",
			ChannelID:      "mychannel",
			PackageType:    domain.PackageTypeSourceArchive,
		}

		pkg, err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// ValidateChecksum should succeed with original data
		if err := pkg.ValidateChecksum([]byte("original-data")); err != nil {
			t.Errorf("unexpected checksum error: %v", err)
		}

		// ValidateChecksum should fail with tampered data
		if err := pkg.ValidateChecksum([]byte("tampered-data")); err == nil {
			t.Error("expected checksum mismatch error")
		}
	})
}

func TestInstallChaincodeHandler(t *testing.T) {
	ctx := context.Background()
	pkgRepo := mock.NewPackageRepository()
	deploymentRepo := mock.NewDeploymentRepository()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()

	// Pre-submit a package
	submitHandler := application.NewSubmitPackageHandler(pkgRepo, auditLog, publisher, mock.NewIdempotencyStore())
	pkg, _ := submitHandler.Handle(ctx, application.SubmitPackageCommand{
		ChaincodeID:    "mycc",
		Version:        "1.0",
		PackageTarball: []byte("tarball"),
		Language:       "go",
		ChannelID:      "mychannel",
		PackageType:    domain.PackageTypeSourceArchive,
	})

	installHandler := application.NewInstallChaincodeHandler(pkgRepo, deploymentRepo, auditLog, publisher)

	t.Run("successful installation", func(t *testing.T) {
		cmd := application.InstallChaincodeCommand{
			PackageID:   pkg.ID(),
			TargetPeers: []string{"peer1", "peer2"},
			Actor:       "spiffe://test/admin",
		}

		deployment, err := installHandler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if deployment.ID() == "" {
			t.Error("expected deployment to have an ID")
		}
		if deployment.Status() != domain.DeploymentStatusScanning {
			t.Errorf("expected status SCANNING, got %s", deployment.Status())
		}
	})

	t.Run("missing package_id rejected", func(t *testing.T) {
		_, err := installHandler.Handle(ctx, application.InstallChaincodeCommand{
			PackageID:   "",
			TargetPeers: []string{"peer1"},
		})
		if err == nil {
			t.Fatal("expected error for empty package_id")
		}
	})

	t.Run("missing target_peers rejected", func(t *testing.T) {
		_, err := installHandler.Handle(ctx, application.InstallChaincodeCommand{
			PackageID:   pkg.ID(),
			TargetPeers: []string{},
		})
		if err == nil {
			t.Fatal("expected error for empty target_peers")
		}
	})
}

func TestApproveChaincodeHandler(t *testing.T) {
	ctx := context.Background()
	deploymentRepo := mock.NewDeploymentRepository()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()

	// Pre-create a deployment
	deployment, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", []byte("checksum"))
	_ = deployment.TransitionToScanning()
	_ = deployment.TransitionToPendingApproval()
	_ = deploymentRepo.Save(ctx, deployment)

	approveHandler := application.NewApproveChaincodeHandler(deploymentRepo, auditLog, publisher)

	t.Run("tenant approval", func(t *testing.T) {
		cmd := application.ApproveChaincodeCommand{
			DeploymentID:      deployment.ID(),
			ApprovalType:      domain.ApprovalTypeTenantAdmin,
			ApprovalSignature: []byte("tenant-sig"),
			Organization:      "Org1",
			ApproverSpiffeID:  "spiffe://test/tenant-admin",
		}

		d, err := approveHandler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusApprovedTenant {
			t.Errorf("expected APPROVED_TENANT, got %s", d.Status())
		}
	})

	t.Run("security approval makes fully approved", func(t *testing.T) {
		cmd := application.ApproveChaincodeCommand{
			DeploymentID:      deployment.ID(),
			ApprovalType:      domain.ApprovalTypeSecurityOfficer,
			ApprovalSignature: []byte("security-sig"),
			Organization:      "Org2",
			ApproverSpiffeID:  "spiffe://test/security",
		}

		d, err := approveHandler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !d.IsFullyApproved() {
			t.Error("expected deployment to be fully approved")
		}
	})

	t.Run("duplicate approval type rejected", func(t *testing.T) {
		cmd := application.ApproveChaincodeCommand{
			DeploymentID:      deployment.ID(),
			ApprovalType:      domain.ApprovalTypeTenantAdmin,
			ApprovalSignature: []byte("another-sig"),
			Organization:      "Org3",
			ApproverSpiffeID:  "spiffe://test/other",
		}

		_, err := approveHandler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for duplicate approval type")
		}
	})
}

func TestCommitChaincodeHandler(t *testing.T) {
	ctx := context.Background()
	deploymentRepo := mock.NewDeploymentRepository()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()

	// Pre-create a fully approved deployment
	deployment, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", []byte("checksum"))
	deployment.SetID("dep-commit-1")
	_ = deployment.TransitionToScanning()
	_ = deployment.TransitionToPendingApproval()
	a1, _ := domain.NewApproval("Org1", "spiffe://a", []byte("s1"), domain.ApprovalTypeTenantAdmin, deployment.ID())
	a2, _ := domain.NewApproval("Org2", "spiffe://b", []byte("s2"), domain.ApprovalTypeSecurityOfficer, deployment.ID())
	_ = deployment.AddApproval(*a1)
	_ = deployment.AddApproval(*a2)
	_ = deploymentRepo.Save(ctx, deployment)

	commitHandler := application.NewCommitChaincodeHandler(deploymentRepo, auditLog, publisher)

	t.Run("successful commit", func(t *testing.T) {
		cmd := application.CommitChaincodeCommand{
			DeploymentID: deployment.ID(),
			CommittedBy:  "spiffe://test/committer",
			BlockNumber:  "100",
		}

		d, err := commitHandler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusCommitted {
			t.Errorf("expected COMMITTED, got %s", d.Status())
		}
	})

	t.Run("commit without approvals fails", func(t *testing.T) {
		freshDeployment, _ := domain.NewDeploymentRecord("mycc2", "1.0", "1", "tenant-1", "mychannel", "pkg-2", []byte("checksum"))
		_ = deploymentRepo.Save(ctx, freshDeployment)

		cmd := application.CommitChaincodeCommand{
			DeploymentID: freshDeployment.ID(),
			CommittedBy:  "spiffe://test/committer",
		}

		_, err := commitHandler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error committing unapproved deployment")
		}
	})
}
