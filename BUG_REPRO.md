# Bug 复现说明

## Bug 是什么

服务层在调用 store 前把请求 context 换成了 `context.Background()`，导致客户端取消后，用户、客户和列表查询仍继续执行。

## 如何触发

在当前目录运行：

```bash
go test ./internal/service -run 'TestAuthServicePropagatesCanceledContext|TestCustomerServicePropagatesCanceledContext|TestUserServicePropagatesCanceledContext' -count=20
```

## 错误信息

测试失败，提示实际返回 `nil` 或后续查询错误，而期望返回 `context.Canceled`。
