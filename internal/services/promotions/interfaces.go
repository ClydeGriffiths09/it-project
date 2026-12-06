package promotions

import (
	"context"
	"project/internal/domain/entity"
)

type Repository interface {
	ListPromotions(context.Context, entity.PromotionFilter) ([]entity.Promotion, error)
	GetPromotion(context.Context, int64) (entity.Promotion, error)
	SavePromotion(context.Context, int64, entity.PromotionInput) (entity.Promotion, error)
	DeletePromotion(context.Context, int64) error
}
