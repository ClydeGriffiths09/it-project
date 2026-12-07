package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (r *PostgresRepository) GetRestaurant(ctx context.Context) (entity.Restaurant, error) {
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.begin: %w", err)
	}
	defer tx.Rollback()
	var row restaurantRow
	if err := tx.GetContext(ctx, &row, `SELECT id, name, description, address FROM restaurant ORDER BY id LIMIT 1`); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.select: %w", notFound(err))
	}
	var contacts []contactRow
	if err := tx.SelectContext(ctx, &contacts, `SELECT id, type, value FROM restaurant_contacts WHERE restaurant_id = $1 ORDER BY id`, row.ID); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.contacts: %w", err)
	}
	var workingTime []workingHoursRow
	if err := tx.SelectContext(ctx, &workingTime, `
  SELECT day_of_week, open_time::text AS open_time, close_time::text AS close_time
  FROM restaurant_working_time WHERE restaurant_id = $1 ORDER BY day_of_week`, row.ID); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.workingTime: %w", err)
	}
	var photos []photoRow
	if err := tx.SelectContext(ctx, &photos, `
  SELECT id, object_key, caption, position FROM restaurant_photos WHERE restaurant_id = $1 ORDER BY position, id`, row.ID); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.photos: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return entity.Restaurant{}, fmt.Errorf("postgres.GetRestaurant.commit: %w", err)
	}
	return entity.Restaurant{
		ID: row.ID, Name: row.Name, Description: row.Description, Address: row.Address,
		Contacts:    convertSlice(contacts, contactRow.toEntity),
		WorkingTime: convertSlice(workingTime, workingHoursRow.toEntity),
		Photos:      convertSlice(photos, photoRow.toEntity),
	}, nil
}

func (r *PostgresRepository) SaveRestaurant(ctx context.Context, in entity.RestaurantInput) (int64, bool, error) {
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, false, fmt.Errorf("postgres.SaveRestaurant.begin: %w", writeError(err, errs.ErrInvalid))
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `LOCK TABLE restaurant IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return 0, false, fmt.Errorf("postgres.SaveRestaurant.lock: %w", writeError(err, errs.ErrInvalid))
	}
	var id int64
	err = tx.GetContext(ctx, &id, `SELECT id FROM restaurant ORDER BY id LIMIT 1`)
	created := errors.Is(err, sql.ErrNoRows)
	switch {
	case created:
		if in.Name == nil || in.Address == nil {
			return 0, false, fmt.Errorf("postgres.SaveRestaurant.required: %w", errs.ErrInvalid)
		}
		err = tx.GetContext(ctx, &id, `INSERT INTO restaurant (name, description, address) VALUES ($1, COALESCE($2, ''), $3) RETURNING id`, in.Name, in.Description, in.Address)
	case err == nil:
		_, err = tx.ExecContext(ctx, `UPDATE restaurant SET name = COALESCE($2, name), description = COALESCE($3, description),
  address = COALESCE($4, address) WHERE id = $1`, id, in.Name, in.Description, in.Address)
	}
	if err != nil {
		return 0, false, fmt.Errorf("postgres.SaveRestaurant.save: %w", writeError(err, errs.ErrInvalid))
	}

	if in.Contacts != nil {
		if _, err := tx.ExecContext(ctx, `DELETE FROM restaurant_contacts WHERE restaurant_id = $1`, id); err != nil {
			return 0, false, fmt.Errorf("postgres.SaveRestaurant.deleteContacts: %w", writeError(err, errs.ErrInvalid))
		}
		for _, contact := range in.Contacts {
			if _, err := tx.ExecContext(ctx, `INSERT INTO restaurant_contacts (restaurant_id, type, value) VALUES ($1, $2, $3)`, id, contact.Type, contact.Value); err != nil {
				return 0, false, fmt.Errorf("postgres.SaveRestaurant.insertContact: %w", writeError(err, errs.ErrInvalid))
			}
		}
	}
	if in.WorkingTime != nil {
		if _, err := tx.ExecContext(ctx, `DELETE FROM restaurant_working_time WHERE restaurant_id = $1`, id); err != nil {
			return 0, false, fmt.Errorf("postgres.SaveRestaurant.deleteWorkingTime: %w", writeError(err, errs.ErrInvalid))
		}
		for _, day := range in.WorkingTime {
			if _, err := tx.ExecContext(ctx, `INSERT INTO restaurant_working_time (restaurant_id, day_of_week, open_time, close_time) VALUES ($1, $2, $3, $4)`, id, day.DayOfWeek, day.OpenTime, day.CloseTime); err != nil {
				return 0, false, fmt.Errorf("postgres.SaveRestaurant.insertWorkingTime: %w", writeError(err, errs.ErrInvalid))
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, false, fmt.Errorf("postgres.SaveRestaurant.commit: %w", writeError(err, errs.ErrInvalid))
	}
	return id, created, nil
}
