package postgres

import (
	"context"
	"fmt"

	"project/internal/domain/entity"
)

func (r *PostgresRepository) ListMenuCategories(ctx context.Context) ([]entity.Category, error) {
	result := []categoryRow{}
	err := r.db.SelectContext(ctx, &result, `SELECT id,name,position FROM categories ORDER BY position,id`)
	if err != nil {
		return nil, fmt.Errorf("postgres.ListMenuCategories.select: %w", err)
	}
	return convertSlice(result, categoryRow.toEntity), nil
}

func (r *PostgresRepository) CreateDishView(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx, `INSERT INTO dish_views (dish_id) SELECT id FROM dishes WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres.CreateDishView.insert: %w", err)
	}
	return nil
}
