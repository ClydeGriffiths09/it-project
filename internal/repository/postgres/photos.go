package postgres

import (
	"context"
	"fmt"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (r *PostgresRepository) CreatePhoto(ctx context.Context, kind string, owner int64, key string, position int, primary bool, caption string) (entity.Photo, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return entity.Photo{}, fmt.Errorf("postgres.CreatePhoto.begin: %w", err)
	}
	defer tx.Rollback()
	var found int64
	var p entity.Photo
	p.ObjectKey = key
	p.Position = position
	p.IsPrimary = primary
	p.Caption = caption
	switch kind {
	case "dishes":
		if err = tx.GetContext(ctx, &found, `SELECT id FROM dishes WHERE id=$1 FOR UPDATE`, owner); err == nil && primary {
			_, err = tx.ExecContext(ctx, `UPDATE dish_photos SET is_primary=false WHERE dish_id=$1 AND is_primary`, owner)
		}
		if err == nil {
			err = tx.QueryRowContext(ctx, `INSERT INTO dish_photos(dish_id,object_key,position,is_primary) VALUES($1,$2,$3,$4) RETURNING id`, owner, key, position, primary).Scan(&p.ID)
		}
	case "restaurant":
		if err = tx.GetContext(ctx, &found, `SELECT id FROM restaurant WHERE id=$1 FOR UPDATE`, owner); err == nil {
			err = tx.QueryRowContext(ctx, `INSERT INTO restaurant_photos(restaurant_id,object_key,position,caption) VALUES($1,$2,$3,$4) RETURNING id`, owner, key, position, caption).Scan(&p.ID)
		}
	default:
		return p, fmt.Errorf("postgres.CreatePhoto.kind: %w", errs.ErrInvalid)
	}
	if err != nil {
		return entity.Photo{}, fmt.Errorf("postgres.CreatePhoto.insert: %w", notFound(err))
	}
	if err = tx.Commit(); err != nil {
		return entity.Photo{}, fmt.Errorf("postgres.CreatePhoto.commit: %w", err)
	}
	return p, nil
}

func (r *PostgresRepository) GetPhotoOwner(ctx context.Context, kind string, id int64) (entity.PhotoOwner, error) {
	var query string
	switch kind {
	case "dishes":
		query = `
   SELECT p.object_key, d.is_archived, d.stopped_until
   FROM dish_photos p JOIN dishes d ON d.id = p.dish_id WHERE p.id = $1`
	case "restaurant":
		query = `SELECT object_key FROM restaurant_photos WHERE id = $1`
	default:
		return entity.PhotoOwner{}, fmt.Errorf("postgres.GetPhotoOwner.kind: %w", errs.ErrInvalid)
	}
	var row photoOwnerRow
	if err := r.db.GetContext(ctx, &row, query, id); err != nil {
		return entity.PhotoOwner{}, fmt.Errorf("postgres.GetPhotoOwner.select: %w", notFound(err))
	}
	return entity.PhotoOwner(row), nil
}
func (r *PostgresRepository) DeletePhoto(ctx context.Context, kind string, id int64) (string, error) {
	var q string
	switch kind {
	case "dishes":
		q = `DELETE FROM dish_photos WHERE id=$1 RETURNING object_key`
	case "restaurant":
		q = `DELETE FROM restaurant_photos WHERE id=$1 RETURNING object_key`
	default:
		return "", fmt.Errorf("postgres.DeletePhoto.kind: %w", errs.ErrInvalid)
	}
	var key string
	if err := r.db.GetContext(ctx, &key, q, id); err != nil {
		return "", fmt.Errorf("postgres.DeletePhoto.delete: %w", notFound(err))
	}
	return key, nil
}
