package ingredients

import (
	"context"

	"project/internal/domain/entity"
)

type Repository interface {
	ListIngredients(context.Context, entity.IngredientFilter) ([]entity.Ingredient, error)
	GetIngredient(context.Context, int64) (entity.Ingredient, error)
	CreateIngredient(context.Context, entity.IngredientInput) (entity.Ingredient, error)
	UpdateIngredient(context.Context, int64, entity.IngredientInput) (entity.Ingredient, error)
	DeleteIngredient(context.Context, int64) error
}
