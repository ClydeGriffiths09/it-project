package minio

import (
	"context"
	"fmt"
	"net"
	"time"

	"project/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func New(cfg *config.MinioConfig) (*MinioRepository, error) {
	client, err := minio.New(net.JoinHostPort(cfg.Host, cfg.Port), &minio.Options{Creds: credentials.NewStaticV4(cfg.User, cfg.Password, ""), Secure: cfg.UseSSL})
	if err != nil {
		return nil, fmt.Errorf("minio.New.createClient: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exists, err := client.BucketExists(ctx, cfg.BucketName)
	if err != nil {
		return nil, fmt.Errorf("minio.New.checkBucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.BucketName, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("minio.New.createBucket: %w", err)
		}
	}
	return &MinioRepository{client: client, bucket: cfg.BucketName}, nil
}
