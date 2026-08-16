package migrate

import "context"

func applyMigration(ctx context.Context, tx migrationTx, content, version string) error {
	if _, err := tx.ExecContext(ctx, content); err != nil {
		_ = tx.Rollback()
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
		_ = tx.Rollback()
	}
	return tx.Commit()
}
