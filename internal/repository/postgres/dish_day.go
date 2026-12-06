package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"project/internal/domain/entity"
)

func (r *PostgresRepository) WithDishDayLock(ctx context.Context, selectDish func(context.Context) error) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres.WithDishDayLock.begin: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(73194821)`); err != nil {
		return fmt.Errorf("postgres.WithDishDayLock.lock: %w", err)
	}
	if err := selectDish(context.WithValue(ctx, dishDayTxKey{}, tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres.WithDishDayLock.commit: %w", err)
	}
	return nil
}

func (r *PostgresRepository) dishDB(ctx context.Context) sqlx.ExtContext {
	if tx, ok := ctx.Value(dishDayTxKey{}).(*sqlx.Tx); ok {
		return tx
	}
	return r.db
}

func (r *PostgresRepository) GetDishDay(ctx context.Context) (*entity.DishDaySelection, error) {
	var row dishDayRow
	err := sqlx.GetContext(ctx, r.dishDB(ctx), &row, `SELECT dish_id, selected_at FROM dish_of_day`)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("postgres.GetDishDay.select: %w", err)
	}
	selection := entity.DishDaySelection(row)
	return &selection, nil
}

func (r *PostgresRepository) ListDishViewStats(ctx context.Context, from, until time.Time) ([]entity.DishViewStats, error) {
	var rows []dishViewStatsRow
	if err := sqlx.SelectContext(ctx, r.dishDB(ctx), &rows, `
  SELECT dish_id, count(*) AS view_count, min(viewed_at) AS first_view,
         max(viewed_at) AS last_view, max(id) AS last_id
  FROM dish_views WHERE viewed_at >= $1 AND viewed_at <= $2 GROUP BY dish_id`, from, until); err != nil {
		return nil, fmt.Errorf("postgres.ListDishViewStats.select: %w", err)
	}
	return convertSlice(rows, dishViewStatsRow.toEntity), nil
}

func (r *PostgresRepository) UpsertDishDay(ctx context.Context, selection entity.DishDaySelection) error {
	if _, err := r.dishDB(ctx).ExecContext(ctx, `
  INSERT INTO dish_of_day(dish_id, selected_at) VALUES($1, $2)
  ON CONFLICT(id) DO UPDATE SET dish_id = EXCLUDED.dish_id, selected_at = EXCLUDED.selected_at`,
		selection.DishID, selection.SelectedAt); err != nil {
		return fmt.Errorf("postgres.UpsertDishDay.upsert: %w", err)
	}
	return nil
}

func (r *PostgresRepository) DeleteDishDay(ctx context.Context) error {
	if _, err := r.dishDB(ctx).ExecContext(ctx, `DELETE FROM dish_of_day`); err != nil {
		return fmt.Errorf("postgres.DeleteDishDay.delete: %w", err)
	}
	return nil
}
