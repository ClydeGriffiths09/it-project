package postgres

import (
	"context"

	"fmt"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (r *PostgresRepository) ListCategories(ctx context.Context, f entity.CategoryFilter) ([]entity.Category, error) {
	order := map[string]string{
		"":          "position ASC, id ASC",
		"position":  "position ASC, id ASC",
		"-position": "position DESC, id ASC",
		"name":      "name ASC, id ASC",
		"-name":     "name DESC, id ASC",
	}[f.Sort]

	if order == "" {
		return nil, errs.ErrInvalid
	}

	query := `
		SELECT id, name, position
		FROM categories
		WHERE strpos(lower(name), lower($1)) > 0
		   OR $1 = ''
		ORDER BY ` + order + `
		LIMIT $2 OFFSET $3
	`

	items := make([]categoryRow, 0)
	offset := (f.Page - 1) * f.Limit

	err := r.db.SelectContext(ctx, &items, query, f.Search, f.Limit, offset)

	if err != nil {
		return nil, fmt.Errorf("postgres.ListCategories.select: %w", err)
	}
	return convertSlice(items, categoryRow.toEntity), nil
}

func (r *PostgresRepository) GetCategory(ctx context.Context, id int64) (entity.Category, error) {
	var row categoryRow
	if err := r.db.GetContext(ctx, &row, `SELECT id, name, position FROM categories WHERE id = $1`, id); err != nil {
		return entity.Category{}, fmt.Errorf("postgres.GetCategory.select: %w", notFound(err))
	}
	return row.toEntity(), nil
}
func (r *PostgresRepository) CreateCategory(ctx context.Context, in entity.CategoryInput) (entity.Category, error) {
	const query = `
		INSERT INTO categories (name, position)
		VALUES ($1, COALESCE($2, 0))
		RETURNING id, name, position
	`

	var c categoryRow

	err := r.db.GetContext(ctx, &c, query, in.Name, in.Position)

	if err != nil {
		return entity.Category{}, fmt.Errorf("postgres.CreateCategory.insert: %w", writeError(err, errs.ErrInvalid))
	}
	return c.toEntity(), nil
}

func (r *PostgresRepository) UpdateCategory(ctx context.Context, id int64, in entity.CategoryInput) (entity.Category, error) {
	const query = `
		UPDATE categories
		SET name = COALESCE($2, name),
		    position = COALESCE($3, position)
		WHERE id = $1
		RETURNING id, name, position
	`

	var c categoryRow

	err := r.db.GetContext(ctx, &c, query, id, in.Name, in.Position)

	if err != nil {
		return entity.Category{}, fmt.Errorf("postgres.UpdateCategory.update: %w", writeError(notFound(err), errs.ErrInvalid))
	}
	return c.toEntity(), nil
}

func (r *PostgresRepository) DeleteCategory(ctx context.Context, id int64) error {
	const query = `DELETE FROM categories WHERE id = $1 RETURNING id`
	err := r.db.QueryRowxContext(ctx, query, id).Scan(&id)
	if err != nil {
		return fmt.Errorf("postgres.DeleteCategory.delete: %w", writeError(notFound(err), errs.ErrCategoryInUse))
	}
	return nil
}
