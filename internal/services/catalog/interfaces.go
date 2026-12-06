package catalog

import (
	"context"
	"time"

	"project/internal/domain/entity"
)

type Repository interface {
	ListCategories(context.Context, entity.CategoryFilter) ([]entity.Category, error)
	GetCategory(context.Context, int64) (entity.Category, error)
	CreateCategory(context.Context, entity.CategoryInput) (entity.Category, error)
	UpdateCategory(context.Context, int64, entity.CategoryInput) (entity.Category, error)
	DeleteCategory(context.Context, int64) error
	ListDishes(context.Context, int64, string) ([]entity.Dish, error)
	LoadDishPromotions(context.Context, []entity.Dish) error
	LoadDishRelations(context.Context, []entity.Dish, bool) error
	GetDish(context.Context, int64) (entity.Dish, error)
	CreateDish(context.Context, int64, entity.Dish) (int64, error)
	UpdateDish(context.Context, int64, int64, entity.Dish) (int64, error)
	DeleteDish(context.Context, int64, int64) ([]string, error)
	UpdateDishAvailability(context.Context, int64, int64, *bool, *time.Time) error
}
