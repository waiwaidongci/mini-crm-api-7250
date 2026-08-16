package service

import "mini-crm-api/internal/pkg/apperr"

func normalizeDBError(err error) error {
	return apperr.FromDB(err)
}
