# GoFlow 缺陷 003 复现说明

## 症状

执行记录仓库对外返回 `Record` 时，`Nodes` 切片没有和仓库内部状态隔离。调用方修改 `Get` 或 `List`
返回记录中的节点名称，后续查询会看到被改写的节点。

## 复现命令

```bash
go test ./internal/execution -count=20 -run '^TestTargetBehavior$'
```

## 预期结果

测试应通过。`Get` 和 `List` 返回的记录必须是独立快照；修改返回值不能改变仓库中已经保存的节点记录。

## 当前结果

测试稳定失败。内存仓库和文件仓库都会把返回记录中的 `validate` 改成 `tampered`，后续查询读到被污染的值。

## 修复边界

修复需要同时覆盖 `internal/execution/memory.go` 和 `internal/execution/file.go` 的读取路径，复制
`Nodes` 切片及其元素，并保持现有输入、输出、状态和 HTTP/API 数据格式不变。不能修改、删除或放宽测试。
