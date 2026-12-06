package ingredients

import (
	"context"
	"fmt"
	"strings"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (s *Service) ListIngredients(ctx context.Context, f entity.IngredientFilter) (entity.IngredientPage, error) {
	if err := validateIngredientFilter(f); err != nil {
		return entity.IngredientPage{}, fmt.Errorf("ingredients.ListIngredients.validate: %w", err)
	}
	items, err := s.repo.ListIngredients(ctx, f)
	if err != nil {
		return entity.IngredientPage{}, fmt.Errorf("ingredients.ListIngredients.list: %w", err)
	}
	return entity.IngredientPage{Items: items, Page: f.Page, Limit: f.Limit}, nil
}

func (s *Service) GetIngredient(ctx context.Context, id int64) (entity.Ingredient, error) {
	if id <= 0 {
		return entity.Ingredient{}, fmt.Errorf("ingredients.GetIngredient.validate: %w", errs.ErrInvalid)
	}
	item, err := s.repo.GetIngredient(ctx, id)
	if err != nil {
		return entity.Ingredient{}, fmt.Errorf("ingredients.GetIngredient.get: %w", err)
	}
	return item, nil
}

func (s *Service) CreateIngredient(ctx context.Context, in entity.IngredientInput) (entity.Ingredient, error) {
	if err := validateIngredient(&in, true); err != nil {
		return entity.Ingredient{}, fmt.Errorf("ingredients.CreateIngredient.validate: %w", err)
	}
	item, err := s.repo.CreateIngredient(ctx, in)
	if err != nil {
		return entity.Ingredient{}, fmt.Errorf("ingredients.CreateIngredient.create: %w", err)
	}
	return item, nil
}

func (s *Service) UpdateIngredient(ctx context.Context, id int64, in entity.IngredientInput) (entity.Ingredient, error) {
	if id <= 0 {
		return entity.Ingredient{}, fmt.Errorf("ingredients.UpdateIngredient.validate: %w", errs.ErrInvalid)
	}
	if err := validateIngredient(&in, false); err != nil {
		return entity.Ingredient{}, fmt.Errorf("ingredients.UpdateIngredient.validate: %w", err)
	}
	item, err := s.repo.UpdateIngredient(ctx, id, in)
	if err != nil {
		return entity.Ingredient{}, fmt.Errorf("ingredients.UpdateIngredient.update: %w", err)
	}
	return item, nil
}

func (s *Service) DeleteIngredient(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("ingredients.DeleteIngredient.validate: %w", errs.ErrInvalid)
	}
	if err := s.repo.DeleteIngredient(ctx, id); err != nil {
		return fmt.Errorf("ingredients.DeleteIngredient.delete: %w", err)
	}
	return nil
}

func validateIngredient(in *entity.IngredientInput, create bool) error {
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || strings.ContainsRune(name, 0) {
			return errs.ErrInvalid
		}
		in.Name = &name
	} else if create {
		return errs.ErrInvalid
	}
	values := []*float64{in.Calories, in.Protein, in.Fat, in.Carbohydrates}
	if !create && in.Name == nil && in.AllergenIDs == nil &&
		in.Calories == nil && in.Protein == nil && in.Fat == nil && in.Carbohydrates == nil {
		return errs.ErrInvalid
	}
	for _, v := range values {
		if v == nil {
			if create {
				return errs.ErrInvalid
			}
			continue
		}
		if !entity.IsValidMeasuredValue(*v) {
			return errs.ErrInvalid
		}
	}
	if in.AllergenIDs != nil {
		seen := make(map[int64]struct{}, len(*in.AllergenIDs))
		for _, id := range *in.AllergenIDs {
			if id <= 0 {
				return errs.ErrInvalid
			}
			if _, ok := seen[id]; ok {
				return errs.ErrInvalid
			}
			seen[id] = struct{}{}
		}
	}
	return nil
}

func validateIngredientFilter(f entity.IngredientFilter) error {
	if !entity.IsValidPagination(f.Page, f.Limit) || strings.ContainsRune(f.Search, 0) {
		return errs.ErrInvalid
	}
	switch f.Sort {
	case "", "name", "-name", "calories", "-calories":
		return nil
	default:
		return errs.ErrInvalid
	}
}
