package migrate

func rollbackMigration(tx migrationTx, cause error) error {
	_ = tx.Rollback()
	return cause
}
