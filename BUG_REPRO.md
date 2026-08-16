# Bug 复现说明

## Bug 是什么

阶段统计缓存使用普通 map，但没有加锁，多个请求同时读写会触发 data race，严重时直接 `fatal error: concurrent map read and map write`。

## 如何触发

在当前目录运行：

```bash
go test ./internal/repository -run TestStageCountCacheConcurrentAccess -count=20 -race
```

## 错误信息

`go test -race` 会报告 `WARNING: DATA RACE`，并可能随后出现 `fatal error: concurrent map read and map write`。
