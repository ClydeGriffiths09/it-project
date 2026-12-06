package menu

import (
	"context"

	"project/internal/domain/entity"
)

type Repository interface {
	ListMenuCategories(context.Context) ([]entity.Category, error)
	GetCategory(context.Context, int64) (entity.Category, error)
	ListDishes(context.Context, int64, string) ([]entity.Dish, error)
	GetDish(context.Context, int64) (entity.Dish, error)
	LoadDishPromotions(context.Context, []entity.Dish) error
	LoadDishRelations(context.Context, []entity.Dish, bool) error
	CreateDishView(context.Context, int64) error
}
