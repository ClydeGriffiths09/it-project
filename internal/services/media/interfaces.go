package media

import (
	"context"
	"io"
	"project/internal/domain/entity"
)

type Repository interface {
	CreatePhoto(context.Context, string, int64, string, int, bool, string) (entity.Photo, error)
	GetPhotoOwner(context.Context, string, int64) (entity.PhotoOwner, error)
	DeletePhoto(context.Context, string, int64) (string, error)
}

type Storage interface {
	Put(context.Context, string, []byte, string) error
	Open(context.Context, string) (io.ReadCloser, string, error)
	Delete(context.Context, string) error
}
