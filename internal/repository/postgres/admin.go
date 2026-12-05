package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func NewAdminRepository(db *sqlx.DB) *AdminRepository { return &AdminRepository{db: db} }

func (r *AdminRepository) ByLogin(ctx context.Context, login string) (entity.Admin, error) {
	var admin entity.Admin
	err := r.db.GetContext(ctx, &admin, `SELECT id, login, password_hash, is_active FROM admins WHERE login=$1`, login)
	if errors.Is(err, sql.ErrNoRows) {
		return admin, fmt.Errorf("postgres.ByLogin.select: %w", errs.ErrNotFound)
	}
	if err != nil {
		return admin, fmt.Errorf("postgres.ByLogin.select: %w", err)
	}
	return admin, nil
}

func (r *AdminRepository) ByID(ctx context.Context, id int64) (entity.Admin, error) {
	var admin entity.Admin
	err := r.db.GetContext(ctx, &admin, `SELECT id, login, password_hash, is_active FROM admins WHERE id=$1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return admin, fmt.Errorf("postgres.ByID.select: %w", errs.ErrNotFound)
	}
	if err != nil {
		return admin, fmt.Errorf("postgres.ByID.select: %w", err)
	}
	return admin, nil
}
