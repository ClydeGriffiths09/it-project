package minio

import "github.com/minio/minio-go/v7"

type MinioRepository struct {
	client *minio.Client
	bucket string
}
