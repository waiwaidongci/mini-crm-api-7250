package migrate

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

type fakeMigrationTx struct {
	firstErr       error
	execCalls      int
	commitCalled   bool
	rollbackCalled bool
}

func (f *fakeMigrationTx) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	f.execCalls++
	if f.execCalls == 1 {
		return nil, f.firstErr
	}
	return nil, nil
}

func (f *fakeMigrationTx) Commit() error {
	f.commitCalled = true
	return nil
}

func (f *fakeMigrationTx) Rollback() error {
	f.rollbackCalled = true
	return nil
}

func TestApplyMigrationReturnsStatementError(t *testing.T) {
	statementErr := errors.New("syntax error")
	tx := &fakeMigrationTx{firstErr: statementErr}

	err := applyMigration(context.Background(), tx, "CREATE TABLE broken", "001_broken")
	if !errors.Is(err, statementErr) {
		t.Fatalf("applyMigration() error = %v, want statement error", err)
	}
	if tx.commitCalled {
		t.Fatal("commit was called after a failed statement")
	}
	if !tx.rollbackCalled {
		t.Fatal("rollback was not called")
	}
}
