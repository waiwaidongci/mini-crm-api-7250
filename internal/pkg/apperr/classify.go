package apperr

import (
	"fmt"
	"strings"
)

func FromDB(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "no rows") {
		return fmt.Errorf("database lookup failed: %w", err)
	}
	return err
}
