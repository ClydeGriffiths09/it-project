package showcase

import (
	"context"
	"time"

	"project/internal/domain/entity"
)

type Repository interface {
	SaveRestaurant(context.Context, entity.RestaurantInput) (int64, bool, error)
	GetRestaurant(context.Context) (entity.Restaurant, error)
	ListDishes(context.Context, int64, string) ([]entity.Dish, error)
	LoadDishPromotions(context.Context, []entity.Dish) error
	LoadDishRelations(context.Context, []entity.Dish, bool) error
	TryDishDayLock(context.Context, func(context.Context) error) (bool, error)
	GetDishDay(context.Context) (*entity.DishDaySelection, error)
	ListDishViewStats(context.Context, time.Time, time.Time) ([]entity.DishViewStats, error)
	UpsertDishDay(context.Context, entity.DishDaySelection) (bool, error)
	DeleteDishDay(context.Context) error
}
