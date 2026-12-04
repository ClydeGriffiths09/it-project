package admin

import (
	"context"
	"time"

	"project/internal/domain/entity"
)

type CategoryRepository interface {
	Categories(context.Context, entity.CategoryFilter) ([]entity.Category, error)
	Category(context.Context, int64) (entity.Category, error)
	CreateCategory(context.Context, entity.CategoryInput) (entity.Category, error)
	UpdateCategory(context.Context, int64, entity.CategoryInput) (entity.Category, error)
	DeleteCategory(context.Context, int64) error
}

type AdminRepository interface {
	ByLogin(context.Context, string) (entity.Admin, error)
	ByID(context.Context, int64) (entity.Admin, error)
}

type SessionRepository interface {
	Create(context.Context, string, int64, time.Duration) error
	AdminID(context.Context, string) (int64, error)
	Delete(context.Context, string) error
}

type DishRepository interface {
	ListDishes(context.Context, entity.DishFilter) (entity.Page, error)
	GetDish(context.Context, int64) (entity.Dish, error)
	SaveDish(context.Context, int64, int64, entity.Dish) (int64, error)
	DeleteDish(context.Context, int64, int64) ([]string, error)
	SetDishState(context.Context, int64, int64, string, bool) error
}
