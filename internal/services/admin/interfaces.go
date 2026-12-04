package admin

import (
	"context"
	"project/internal/domain/entity"
)

type CategoryRepository interface {
	Categories(context.Context, entity.CategoryFilter) ([]entity.Category, error)
	Category(context.Context, int64) (entity.Category, error)
	CreateCategory(context.Context, entity.CategoryInput) (entity.Category, error)
	UpdateCategory(context.Context, int64, entity.CategoryInput) (entity.Category, error)
	DeleteCategory(context.Context, int64) error
}
