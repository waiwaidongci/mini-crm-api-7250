package migrate

import (
	"context"
	"database/sql"
)

type migrationTx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Commit() error
	Rollback() error
}
