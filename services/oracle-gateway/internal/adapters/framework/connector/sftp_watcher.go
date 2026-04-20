package connector

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// FileFormat enumerates supported file types.
type FileFormat string

const (
	FormatCSV     FileFormat = "CSV"
	FormatJSON    FileFormat = "JSON"
	FormatParquet FileFormat = "PARQUET"
	FormatExcel   FileFormat = "EXCEL"
)

// SFTWatcher watches an S3/MinIO bucket for new objects and parses them.
type SFTWatcher struct {
	endpoint string
	bucket   string
	prefix   string
	format   FileFormat
	client   *minio.Client
	interval time.Duration
	stopCh   chan struct{}
	seen     map[string]time.Time
}

// NewSFTWatcher creates a watcher.
func NewSFTWatcher(endpoint, bucket, prefix string, format FileFormat, accessKey, secretKey string, interval time.Duration, secure bool) (*SFTWatcher, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: secure,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}
	return &SFTWatcher{
		endpoint: endpoint,
		bucket:   bucket,
		prefix:   prefix,
		format:   format,
		client:   client,
		interval: interval,
		stopCh:   make(chan struct{}),
		seen:     make(map[string]time.Time),
	}, nil
}

// Start polls the bucket for new objects.
func (s *SFTWatcher) Start(ctx context.Context, handler func(ctx context.Context, objectKey string, data []byte) error) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	// Eviction ticker: remove entries older than 24h to prevent unbounded growth
	evictTicker := time.NewTicker(1 * time.Hour)
	defer evictTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.stopCh:
			return nil
		case <-evictTicker.C:
			s.evictOldEntries(24 * time.Hour)
		case <-ticker.C:
			objCh := s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{
				Prefix:    s.prefix,
				Recursive: true,
			})
			for obj := range objCh {
				if obj.Err != nil {
					continue
				}
				if _, ok := s.seen[obj.Key]; ok {
					continue
				}
				reader, err := s.client.GetObject(ctx, s.bucket, obj.Key, minio.GetObjectOptions{})
				if err != nil {
					continue
				}
				data, err := io.ReadAll(reader)
				_ = reader.Close()
				if err != nil {
					continue
				}
				if hErr := handler(ctx, obj.Key, data); hErr == nil {
					s.seen[obj.Key] = time.Now()
				}
			}
		}
	}
}

// evictOldEntries removes seen entries older than maxAge to prevent unbounded growth.
func (s *SFTWatcher) evictOldEntries(maxAge time.Duration) {
	cutoff := time.Now().Add(-maxAge)
	for key, t := range s.seen {
		if t.Before(cutoff) {
			delete(s.seen, key)
		}
	}
}

// Stop ceases polling.
func (s *SFTWatcher) Stop(ctx context.Context) error {
	close(s.stopCh)
	return nil
}
