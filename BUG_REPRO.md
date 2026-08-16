# Bug 复现说明

## Bug 是什么

数据库 `no rows` 错误在进入业务层前被包成普通错误，导致 `errors.Is` 无法识别，最终登录不存在用户和查询不存在客户都被映射成 500。

## 如何触发

在当前目录运行：

```bash
go test ./internal/service -run 'TestAuthServiceMissingUserMapsToInvalidCredentials|TestCustomerServiceMissingCustomerMapsToNotFound' -count=20
```

## 错误信息

测试失败，提示 `Login() error = database lookup failed: sql: no rows in result set, want ErrInvalidCredentials`，以及 `Get() error = database lookup failed: sql: no rows in result set, want ErrNotFound`。
