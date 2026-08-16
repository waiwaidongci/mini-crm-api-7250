package apperr

import (
	"database/sql"
	"errors"
)

func FromDB(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return err
}
