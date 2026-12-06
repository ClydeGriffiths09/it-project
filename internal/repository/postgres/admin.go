package postgres

import (
	"context"
	"fmt"

	"project/internal/domain/entity"
)

func (r *PostgresRepository) GetAdminByLogin(ctx context.Context, login string) (entity.Admin, error) {
	var admin adminRow
	err := r.db.GetContext(ctx, &admin, `SELECT id, login, password_hash, is_active FROM admins WHERE login=$1`, login)
	if err != nil {
		return admin.toEntity(), fmt.Errorf("postgres.GetAdminByLogin.select: %w", notFound(err))
	}
	return admin.toEntity(), nil
}

func (r *PostgresRepository) GetAdminByID(ctx context.Context, id int64) (entity.Admin, error) {
	var admin adminRow
	err := r.db.GetContext(ctx, &admin, `SELECT id, login, password_hash, is_active FROM admins WHERE id=$1`, id)
	if err != nil {
		return admin.toEntity(), fmt.Errorf("postgres.GetAdminByID.select: %w", notFound(err))
	}
	return admin.toEntity(), nil
}

func (r *PostgresRepository) CreateInitialAdmin(ctx context.Context, login, passwordHash string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres.CreateInitialAdmin.begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `LOCK TABLE admins IN EXCLUSIVE MODE`); err != nil {
		return fmt.Errorf("postgres.CreateInitialAdmin.lock: %w", err)
	}
	var exists bool
	if err := tx.GetContext(ctx, &exists, `SELECT EXISTS (SELECT 1 FROM admins)`); err != nil {
		return fmt.Errorf("postgres.CreateInitialAdmin.check: %w", err)
	}
	if exists {
		return fmt.Errorf("postgres.CreateInitialAdmin.check: an administrator already exists")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO admins(login, password_hash) VALUES ($1, $2)`, login, passwordHash); err != nil {
		return fmt.Errorf("postgres.CreateInitialAdmin.insert: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres.CreateInitialAdmin.commit: %w", err)
	}
	return nil
}
