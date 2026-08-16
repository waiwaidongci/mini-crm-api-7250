# Bug 复现说明

## Bug 是什么

标签 ID 去重函数直接复用调用方 slice 的底层数组，导致返回结果和原始输入互相污染，且结果顺序不稳定。

## 如何触发

在当前目录运行：

```bash
go test ./internal/service -run TestNormalizeTagIDsDoesNotAliasCallerSlice -count=20
```

## 错误信息

测试失败，提示 `NormalizeTagIDs() = [3 1 2], want [1 2 3]`，并且修改返回值会反向影响原始输入。
