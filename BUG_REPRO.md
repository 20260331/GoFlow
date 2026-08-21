# GoFlow 缺陷 004 复现说明

## 症状

Node 返回的业务错误经过 executor 和 runtime 后只剩错误文本。调用方无法再用 `errors.Is` 识别
`goflow.ErrNodeFailed`，也无法识别 Node 返回的 sentinel；错误分类和日志告警因此失去稳定的判断依据。

## 复现命令

```bash
go test ./pkg/goflow -count=20 -run '^TestTargetBehavior$'
```

## 预期结果

测试应通过。公开执行入口返回的错误要保留 `ErrNodeFailed` 和 Node 原始错误的包装链，执行结果状态仍为
`ExecutionFailed`。

## 当前结果

测试稳定失败：返回错误包含错误文本，但 `errors.Is` 无法匹配两个 sentinel。

## 修复边界

修复需要同时恢复 `internal/executor/executor.go` 的 Node 错误包装和 `internal/runtime/engine.go` 的
执行边界包装，保持错误消息、重试、Trace 和执行状态行为不变。不能修改、删除或放宽测试。
