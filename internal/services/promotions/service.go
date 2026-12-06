package promotions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (s *Service) ListPromotions(ctx context.Context, f entity.PromotionFilter) (entity.PromotionPage, error) {
	if !entity.IsValidPagination(f.Page, f.Limit) {
		return entity.PromotionPage{}, fmt.Errorf("promotions.ListPromotions.pagination: %w", errs.ErrInvalid)
	}
	switch f.Sort {
	case "", "name", "-name", "starts_at", "-starts_at", "discount_percent", "-discount_percent":
	default:
		return entity.PromotionPage{}, fmt.Errorf("promotions.ListPromotions.sort: %w", errs.ErrInvalid)
	}
	f.Search = strings.TrimSpace(f.Search)
	items, err := s.repo.ListPromotions(ctx, f)
	if err != nil {
		return entity.PromotionPage{}, fmt.Errorf("promotions.ListPromotions.list: %w", err)
	}
	return entity.PromotionPage{Items: items, Page: f.Page, Limit: f.Limit}, nil
}

func (s *Service) GetPromotion(ctx context.Context, id int64) (entity.Promotion, error) {
	item, err := s.repo.GetPromotion(ctx, id)
	if err != nil {
		return entity.Promotion{}, fmt.Errorf("promotions.GetPromotion.get: %w", err)
	}
	return item, nil
}

func (s *Service) SavePromotion(ctx context.Context, id int64, in entity.PromotionInput) (entity.Promotion, error) {
	if err := validatePromotion(&in); err != nil {
		return entity.Promotion{}, fmt.Errorf("promotions.SavePromotion.validate: %w", err)
	}
	item, err := s.repo.SavePromotion(ctx, id, in)
	if err != nil {
		return entity.Promotion{}, fmt.Errorf("promotions.SavePromotion.save: %w", err)
	}
	return item, nil
}

func (s *Service) DeletePromotion(ctx context.Context, id int64) error {
	if err := s.repo.DeletePromotion(ctx, id); err != nil {
		return fmt.Errorf("promotions.DeletePromotion.delete: %w", err)
	}
	return nil
}

func validatePromotion(in *entity.PromotionInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || strings.ContainsRune(in.Name, 0) || in.DiscountPercent <= 0 || in.DiscountPercent >= 100 || !entity.IsValidMeasuredValue(in.DiscountPercent) || in.StartsAt.IsZero() || in.EndsAt.IsZero() || in.IsEnabled == nil || in.AppliesToAll == nil {
		return errs.ErrInvalid
	}
	in.StartsAt = in.StartsAt.Round(time.Microsecond)
	in.EndsAt = in.EndsAt.Round(time.Microsecond)
	if !in.StartsAt.Before(in.EndsAt) || (*in.AppliesToAll && len(in.DishIDs) != 0) || (!*in.AppliesToAll && len(in.DishIDs) == 0) {
		return errs.ErrInvalid
	}
	seen := make(map[int64]struct{}, len(in.DishIDs))
	for _, id := range in.DishIDs {
		if id <= 0 {
			return errs.ErrInvalid
		}
		if _, ok := seen[id]; ok {
			return errs.ErrInvalid
		}
		seen[id] = struct{}{}
	}
	if in.DishIDs == nil {
		in.DishIDs = []int64{}
	}
	return nil
}
