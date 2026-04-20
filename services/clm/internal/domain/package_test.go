package domain_test

import (
	"crypto/sha256"
	"testing"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

func TestNewChaincodePackage(t *testing.T) {
	checksum := sha256.Sum256([]byte("test"))

	tests := []struct {
		name        string
		chaincodeID string
		version     string
		pkgType     domain.PackageType
		checksum    []byte
		packageSize int64
		channelID   string
		wantErr     bool
	}{
		{
			name:        "valid package",
			chaincodeID: "mycc",
			version:     "1.0",
			pkgType:     domain.PackageTypeSourceArchive,
			checksum:    checksum[:],
			packageSize: 1024,
			channelID:   "mychannel",
			wantErr:     false,
		},
		{
			name:        "empty chaincode_id",
			chaincodeID: "",
			version:     "1.0",
			pkgType:     domain.PackageTypeSourceArchive,
			checksum:    checksum[:],
			packageSize: 1024,
			channelID:   "mychannel",
			wantErr:     true,
		},
		{
			name:        "empty version",
			chaincodeID: "mycc",
			version:     "",
			pkgType:     domain.PackageTypeSourceArchive,
			checksum:    checksum[:],
			packageSize: 1024,
			channelID:   "mychannel",
			wantErr:     true,
		},
		{
			name:        "missing checksum",
			chaincodeID: "mycc",
			version:     "1.0",
			pkgType:     domain.PackageTypeSourceArchive,
			checksum:    nil,
			packageSize: 1024,
			channelID:   "mychannel",
			wantErr:     true,
		},
		{
			name:        "invalid package_size",
			chaincodeID: "mycc",
			version:     "1.0",
			pkgType:     domain.PackageTypeSourceArchive,
			checksum:    checksum[:],
			packageSize: 0,
			channelID:   "mychannel",
			wantErr:     true,
		},
		{
			name:        "empty channel_id",
			chaincodeID: "mycc",
			version:     "1.0",
			pkgType:     domain.PackageTypeSourceArchive,
			checksum:    checksum[:],
			packageSize: 1024,
			channelID:   "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pkg, err := domain.NewChaincodePackage(
				tt.chaincodeID, tt.version, tt.pkgType, tt.checksum,
				tt.packageSize, "go", tt.channelID, "tenant-1", "spiffe://test/user",
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewChaincodePackage() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if pkg.ChaincodeID() != tt.chaincodeID {
				t.Errorf("expected chaincodeID %s, got %s", tt.chaincodeID, pkg.ChaincodeID())
			}
			if pkg.Version() != tt.version {
				t.Errorf("expected version %s, got %s", tt.version, pkg.Version())
			}
		})
	}
}

func TestValidateChecksum(t *testing.T) {
	data := []byte("hello world")
	checksum := sha256.Sum256(data)

	pkg, err := domain.NewChaincodePackage(
		"mycc", "1.0", domain.PackageTypeSourceArchive, checksum[:],
		int64(len(data)), "go", "mychannel", "tenant-1", "spiffe://test/user",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	t.Run("valid checksum", func(t *testing.T) {
		if err := pkg.ValidateChecksum(data); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("invalid checksum", func(t *testing.T) {
		badData := []byte("tampered")
		if err := pkg.ValidateChecksum(badData); err == nil {
			t.Error("expected checksum mismatch error")
		}
	})
}

func TestChaincodePackageSetters(t *testing.T) {
	checksum := sha256.Sum256([]byte("test"))
	pkg, _ := domain.NewChaincodePackage(
		"mycc", "1.0", domain.PackageTypeSourceArchive, checksum[:],
		1024, "go", "mychannel", "tenant-1", "spiffe://test/user",
	)

	pkg.SetID("pkg-123")
	if pkg.ID() != "pkg-123" {
		t.Errorf("expected ID pkg-123, got %s", pkg.ID())
	}

	hash := sha256.Sum256([]byte("bytes"))
	pkg.SetPackageBytesHash(hash[:])
	if string(pkg.PackageBytesHash()) != string(hash[:]) {
		t.Error("package bytes hash mismatch")
	}
}
