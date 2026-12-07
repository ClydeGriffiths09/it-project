package postgres

import (
	"database/sql"
	"errors"
	"fmt"

	"project/internal/domain/errs"

	"github.com/lib/pq"
)

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %w", errs.ErrNotFound, err)
	}
	return err
}

func writeError(err error, foreignKeyError error) error {
	var dbErr *pq.Error
	if !errors.As(err, &dbErr) {
		return err
	}
	var kind error
	switch dbErr.Code {
	case "23505", "40001", "40P01":
		kind = errs.ErrConflict
	case "23001", "23503":
		kind = foreignKeyError
	case "23502", "23514", "22003", "22021":
		kind = errs.ErrInvalid
	default:
		return err
	}
	return fmt.Errorf("%w: %w", kind, err)
}
