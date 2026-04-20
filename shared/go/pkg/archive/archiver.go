// Package archive provides hot/warm/cold storage tiering for the BaaS platform.
//
// It implements automated migration from PostgreSQL (hot) to MinIO Parquet (warm)
// with checksum verification and audit logging. Cold tiering requires manual approval.
//
// ISO/IEC 27001: Information security — media handling and data retention
// Regulatory Directive on DLT Record Keeping: 7-year verifiable retention
package archive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"
)

// Tier represents a storage tier.
type Tier string

const (
	TierHot  Tier = "hot"
	TierWarm Tier = "warm"
	TierCold Tier = "cold"
)

// Archiver orchestrates data migration between storage tiers.
type Archiver struct {
	pgSource   PostgreSQLSource
	minioDest  MinIODestination
	registry   TierRegistry
	logger     *slog.Logger
	batchSize  int
}

// PostgreSQLSource abstracts hot-tier data reads.
type PostgreSQLSource interface {
	QueryRows(ctx context.Context, tableName string, partitionColumn string, cutoff time.Time, offset, limit int) ([]map[string]interface{}, error)
	CountRows(ctx context.Context, tableName string, partitionColumn string, cutoff time.Time) (int64, error)
}

// MinIODestination abstracts warm-tier writes.
type MinIODestination interface {
	UploadParquet(ctx context.Context, bucket, objectKey string, data []byte) error
	DeleteObject(ctx context.Context, bucket, objectKey string) error
}

// TierRegistry tracks tier assignments.
type TierRegistry interface {
	Register(ctx context.Context, entry *TierEntry) error
	GetByTable(ctx context.Context, tableName string) ([]*TierEntry, error)
}

// TierEntry records a partition's tier assignment.
type TierEntry struct {
	ID              string
	TableName       string
	PartitionKey    string
	PartitionValue  string
	Tier            Tier
	Location        string
	CompressedSize  int64
	OriginalSize    int64
	MovedAt         time.Time
	MovedBy         string
	Checksum        string
	RetentionUntil  time.Time
}

// NewArchiver creates a new archiver.
func NewArchiver(pg PostgreSQLSource, minio MinIODestination, registry TierRegistry, logger *slog.Logger) *Archiver {
	if pg == nil {
		panic("archive: pg source is nil")
	}
	if minio == nil {
		panic("archive: minio destination is nil")
	}
	if registry == nil {
		panic("archive: registry is nil")
	}
	if logger == nil {
		panic("archive: logger is nil")
	}
	return &Archiver{
		pgSource:  pg,
		minioDest: minio,
		registry:  registry,
		logger:    logger,
		batchSize: 10000,
	}
}

// ComputeChecksum calculates SHA-256 checksum of data.
func ComputeChecksum(data []byte) string {
	h := sha256.New()
	if _, err := h.Write(data); err != nil {
		panic(fmt.Errorf("sha256.Write: %w", err))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// VerifyChecksum validates data against an expected checksum.
func VerifyChecksum(data []byte, expected string) bool {
	return ComputeChecksum(data) == expected
}
