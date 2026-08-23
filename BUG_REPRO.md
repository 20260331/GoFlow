# GoFlow 缺陷 014 复现

`ExecutionService.Start` 为每次请求先生成新的 API ID，再异步调用引擎。幂等键已经对应一个仍在运行的
execution 时，runtime 的查询边界把这条记录当成不存在，service 因而返回第二个 ID。重复请求的响应
无法指向实际执行，调用方也无法用返回的 ID 查询到正在运行的那一次。

复现命令：

```bash
go test ./internal/service -count=20 -run '^TestStartReusesExistingExecutionIDForIdempotencyKey$'
```
