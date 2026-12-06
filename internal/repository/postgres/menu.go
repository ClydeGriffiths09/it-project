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
	if _, err := r.db.ExecContext(ctx, `INSERT INTO dish_views (dish_id) VALUES ($1)`, id); err != nil {
		return fmt.Errorf("postgres.CreateDishView.insert: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetRestaurant(ctx context.Context) (entity.Restaurant, error) {
	var row restaurantRow
	if err := r.db.GetContext(ctx, &row, `SELECT id, name, description, address FROM restaurant ORDER BY id LIMIT 1`); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.select: %w", notFound(err))
	}
	var contacts []contactRow
	if err := r.db.SelectContext(ctx, &contacts, `SELECT id, type, value FROM restaurant_contacts WHERE restaurant_id = $1 ORDER BY id`, row.ID); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.contacts: %w", err)
	}
	var workingTime []workingHoursRow
	if err := r.db.SelectContext(ctx, &workingTime, `
  SELECT day_of_week, open_time::text AS open_time, close_time::text AS close_time
  FROM restaurant_working_time WHERE restaurant_id = $1 ORDER BY day_of_week`, row.ID); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.workingTime: %w", err)
	}
	var photos []photoRow
	if err := r.db.SelectContext(ctx, &photos, `
  SELECT id, object_key, caption, position FROM restaurant_photos WHERE restaurant_id = $1 ORDER BY position, id`, row.ID); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.photos: %w", err)
	}
	return entity.Restaurant{
		ID: row.ID, Name: row.Name, Description: row.Description, Address: row.Address,
		Contacts:    convertSlice(contacts, contactRow.toEntity),
		WorkingTime: convertSlice(workingTime, workingHoursRow.toEntity),
		Photos:      convertSlice(photos, photoRow.toEntity),
	}, nil
}
