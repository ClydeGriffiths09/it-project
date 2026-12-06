package auth

import (
	"context"
	"time"

	"project/internal/domain/entity"
)

type AdminRepository interface {
	GetAdminByLogin(context.Context, string) (entity.Admin, error)
	GetAdminByID(context.Context, int64) (entity.Admin, error)
}

type SessionRepository interface {
	Create(context.Context, string, int64, time.Duration) error
	GetAdminID(context.Context, string) (int64, error)
	Delete(context.Context, string) error
}
