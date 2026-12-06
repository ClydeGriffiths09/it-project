package catalog

import (
	"context"
	"fmt"
	"math"
	"strings"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (s *Service) Categories(ctx context.Context, f entity.CategoryFilter) (entity.CategoryPage, error) {
	if !entity.IsValidPagination(f.Page, f.Limit) {
		return entity.CategoryPage{}, fmt.Errorf("catalog.Categories.validate: %w", errs.ErrInvalid)
	}
	switch f.Sort {
	case "", "name", "-name", "position", "-position":
	default:
		return entity.CategoryPage{}, fmt.Errorf("catalog.Categories.validate: %w", errs.ErrInvalid)
	}
	if strings.ContainsRune(f.Search, 0) {
		return entity.CategoryPage{}, fmt.Errorf("catalog.Categories.validate: %w", errs.ErrInvalid)
	}
	items, err := s.repo.ListCategories(ctx, f)
	if err != nil {
		return entity.CategoryPage{}, fmt.Errorf("catalog.Categories.list: %w", err)
	}
	return entity.CategoryPage{Items: items, Page: f.Page, Limit: f.Limit}, nil
}

func (s *Service) Category(ctx context.Context, id int64) (entity.Category, error) {
	if id <= 0 {
		return entity.Category{}, fmt.Errorf("catalog.Category.validate: %w", errs.ErrInvalid)
	}
	item, err := s.repo.GetCategory(ctx, id)
	if err != nil {
		return entity.Category{}, fmt.Errorf("catalog.Category.get: %w", err)
	}
	return item, nil
}

func (s *Service) CreateCategory(ctx context.Context, in entity.CategoryInput) (entity.Category, error) {
	if err := validateCategory(&in, true); err != nil {
		return entity.Category{}, fmt.Errorf("catalog.CreateCategory.validate: %w", err)
	}
	item, err := s.repo.CreateCategory(ctx, in)
	if err != nil {
		return entity.Category{}, fmt.Errorf("catalog.CreateCategory.create: %w", err)
	}
	return item, nil
}

func (s *Service) UpdateCategory(ctx context.Context, id int64, in entity.CategoryInput) (entity.Category, error) {
	if id <= 0 {
		return entity.Category{}, fmt.Errorf("catalog.UpdateCategory.validate: %w", errs.ErrInvalid)
	}
	if err := validateCategory(&in, false); err != nil {
		return entity.Category{}, fmt.Errorf("catalog.UpdateCategory.validate: %w", err)
	}
	item, err := s.repo.UpdateCategory(ctx, id, in)
	if err != nil {
		return entity.Category{}, fmt.Errorf("catalog.UpdateCategory.update: %w", err)
	}
	return item, nil
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("catalog.DeleteCategory.validate: %w", errs.ErrInvalid)
	}
	if err := s.repo.DeleteCategory(ctx, id); err != nil {
		return fmt.Errorf("catalog.DeleteCategory.delete: %w", err)
	}
	return nil
}

func validateCategory(in *entity.CategoryInput, create bool) error {
	if in.Name == nil && (create || in.Position == nil) {
		return errs.ErrInvalid
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || strings.ContainsRune(name, 0) {
			return errs.ErrInvalid
		}
		in.Name = &name
	}
	if in.Position != nil && (*in.Position < 0 || int64(*in.Position) > math.MaxInt32) {
		return errs.ErrInvalid
	}
	return nil
}
