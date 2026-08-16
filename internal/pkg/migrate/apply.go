package migrate

import "context"

func applyMigration(ctx context.Context, tx migrationTx, content, version string) error {
	if _, err := tx.ExecContext(ctx, content); err != nil {
		return rollbackMigration(tx, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
		return rollbackMigration(tx, err)
	}
	return tx.Commit()
}
