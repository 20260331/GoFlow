# 005 重试退避期间取消未终止执行

## 症状

第一次 Node 调用失败后，如果调用方在重试退避期间取消 context，执行仍会等完整个退避时间并进入第二次尝试。第二次尝试成功时，公开 API 可能返回成功，丢失调用方的取消信号。

## 复现

```text
go test ./pkg/goflow -count=20 -run '^TestTargetBehavior$'
go test ./... -count=1
```

预期行为是取消立即结束退避，返回可由 `errors.Is` 识别的 `ErrExecutionCanceled`，结果状态为 `ExecutionCanceled`，且不会开始下一次尝试。
