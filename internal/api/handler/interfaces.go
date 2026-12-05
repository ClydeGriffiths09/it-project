package handler

import (
	"context"
	"encoding/json"

	"project/internal/domain/entity"
)

type MenuService interface {
	Categories(context.Context) ([]entity.Category, error)
	Category(context.Context, int64) (entity.Category, error)
	Dishes(context.Context, entity.DishFilter) (entity.Page, error)
	Dish(context.Context, int64) (entity.Dish, error)
}

type ShowcaseService interface {
	Restaurant(context.Context) (json.RawMessage, error)
	Home(context.Context) (entity.Home, error)
}

type AdminService interface {
	Login(context.Context, string, string) (string, error)
	Authenticate(context.Context, string) (entity.Admin, error)
	Logout(context.Context, string) error
}

type DishManagementService interface {
	ListDishes(context.Context, entity.DishFilter) (entity.Page, error)
	GetDish(context.Context, int64) (entity.Dish, error)
	SaveDish(context.Context, int64, int64, entity.Dish) (int64, error)
	SetDishState(context.Context, int64, int64, string, bool) error
	DeleteDish(context.Context, int64, int64) ([]string, error)
}
