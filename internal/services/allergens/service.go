package allergens

import (
	"context"
	"fmt"
	"strings"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (s *Service) ListAllergens(ctx context.Context, f entity.AllergenFilter) (entity.AllergenPage, error) {
	if err := validateAllergenFilter(f); err != nil {
		return entity.AllergenPage{}, fmt.Errorf("allergens.ListAllergens.validate: %w", err)
	}
	items, err := s.repo.ListAllergens(ctx, f)
	if err != nil {
		return entity.AllergenPage{}, fmt.Errorf("allergens.ListAllergens.list: %w", err)
	}
	return entity.AllergenPage{Items: items, Page: f.Page, Limit: f.Limit}, nil
}

func (s *Service) GetAllergen(ctx context.Context, id int64) (entity.Allergen, error) {
	if id <= 0 {
		return entity.Allergen{}, fmt.Errorf("allergens.GetAllergen.validate: %w", errs.ErrInvalid)
	}
	item, err := s.repo.GetAllergen(ctx, id)
	if err != nil {
		return entity.Allergen{}, fmt.Errorf("allergens.GetAllergen.get: %w", err)
	}
	return item, nil
}

func (s *Service) CreateAllergen(ctx context.Context, in entity.AllergenInput) (entity.Allergen, error) {
	if err := validateAllergen(&in); err != nil {
		return entity.Allergen{}, fmt.Errorf("allergens.CreateAllergen.validate: %w", err)
	}
	item, err := s.repo.CreateAllergen(ctx, in)
	if err != nil {
		return entity.Allergen{}, fmt.Errorf("allergens.CreateAllergen.create: %w", err)
	}
	return item, nil
}

func (s *Service) UpdateAllergen(ctx context.Context, id int64, in entity.AllergenInput) (entity.Allergen, error) {
	if id <= 0 {
		return entity.Allergen{}, fmt.Errorf("allergens.UpdateAllergen.validate: %w", errs.ErrInvalid)
	}
	if err := validateAllergen(&in); err != nil {
		return entity.Allergen{}, fmt.Errorf("allergens.UpdateAllergen.validate: %w", err)
	}
	item, err := s.repo.UpdateAllergen(ctx, id, in)
	if err != nil {
		return entity.Allergen{}, fmt.Errorf("allergens.UpdateAllergen.update: %w", err)
	}
	return item, nil
}

func (s *Service) DeleteAllergen(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("allergens.DeleteAllergen.validate: %w", errs.ErrInvalid)
	}
	if err := s.repo.DeleteAllergen(ctx, id); err != nil {
		return fmt.Errorf("allergens.DeleteAllergen.delete: %w", err)
	}
	return nil
}

func validateAllergen(in *entity.AllergenInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || strings.ContainsRune(in.Name, 0) {
		return errs.ErrInvalid
	}
	return nil
}

func validateAllergenFilter(f entity.AllergenFilter) error {
	if !entity.IsValidPagination(f.Page, f.Limit) {
		return errs.ErrInvalid
	}
	switch f.Sort {
	case "", "name", "-name":
	default:
		return errs.ErrInvalid
	}
	if strings.ContainsRune(f.Search, 0) {
		return errs.ErrInvalid
	}
	return nil
}
