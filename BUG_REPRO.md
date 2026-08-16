# Bug 复现说明

## Bug 是什么

迁移执行器在 SQL 语句失败后只回滚但不立即返回，接着继续执行记录语句并提交，导致原始错误被吞掉。

## 如何触发

在当前目录运行：

```bash
go test ./internal/pkg/migrate -run TestApplyMigrationReturnsStatementError -count=20
```

## 错误信息

测试失败，提示 `applyMigration() error = <nil>, want statement error`，并检测到错误后仍然调用了提交。
