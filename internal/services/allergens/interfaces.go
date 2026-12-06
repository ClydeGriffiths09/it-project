package allergens

import (
	"context"

	"project/internal/domain/entity"
)

type Repository interface {
	ListAllergens(context.Context, entity.AllergenFilter) ([]entity.Allergen, error)
	GetAllergen(context.Context, int64) (entity.Allergen, error)
	CreateAllergen(context.Context, entity.AllergenInput) (entity.Allergen, error)
	UpdateAllergen(context.Context, int64, entity.AllergenInput) (entity.Allergen, error)
	DeleteAllergen(context.Context, int64) error
}
