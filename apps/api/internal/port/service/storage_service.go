package service

import (
	"context"
	"io"
)

// StorageService defines the contract for object storage (S3/MinIO).
type StorageService interface {
	Upload(ctx context.Context, bucket, key string, body io.Reader, size int64) (string, error)
	Delete(ctx context.Context, bucket, key string) error
	PresignedURL(ctx context.Context, bucket, key string) (string, error)
}
