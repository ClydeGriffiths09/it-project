package minio

import "github.com/minio/minio-go/v7"

type PhotoStorage struct {
	client *minio.Client
	bucket string
}
