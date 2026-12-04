package postgres

import (
	"context"
	"fmt"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (r *DishRepository) CreatePhoto(ctx context.Context, kind string, owner int64, key string, position int, primary bool, caption string) (entity.Photo, error) {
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
		return entity.Photo{}, fmt.Errorf("postgres.CreatePhoto.insert: %w", dbError(err))
	}
	if err = tx.Commit(); err != nil {
		return entity.Photo{}, fmt.Errorf("postgres.CreatePhoto.commit: %w", err)
	}
	p.URL = fmt.Sprintf("/api/v1/photos/%s/%d", kind, p.ID)
	return p, nil
}

func (r *DishRepository) PhotoKey(ctx context.Context, kind string, id int64, admin bool) (string, error) {
	var q string
	switch kind {
	case "dishes":
		q = `SELECT p.object_key FROM dish_photos p JOIN dishes d ON d.id=p.dish_id WHERE p.id=$1 AND ($2 OR (` + visible + `))`
	case "restaurant":
		q = `SELECT object_key FROM restaurant_photos WHERE id=$1 AND ($2 OR true)`
	default:
		return "", fmt.Errorf("postgres.PhotoKey.kind: %w", errs.ErrInvalid)
	}
	var key string
	if err := r.db.GetContext(ctx, &key, q, id, admin); err != nil {
		return "", fmt.Errorf("postgres.PhotoKey.select: %w", dbError(err))
	}
	return key, nil
}

func (r *DishRepository) DeletePhoto(ctx context.Context, kind string, id int64) (string, error) {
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
		return "", fmt.Errorf("postgres.DeletePhoto.delete: %w", dbError(err))
	}
	return key, nil
}
