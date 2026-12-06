package postgres

import (
	"database/sql"
	"errors"
	"fmt"

	"project/internal/domain/errs"
)

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %w", errs.ErrNotFound, err)
	}
	return err
}
