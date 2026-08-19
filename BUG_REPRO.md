# 嵌套 FOR 会覆盖外层循环变量

`FOR` 的 body 再进入一个 `FOR` 时，内层循环把 `$item` 写成自己的值。内层结束后，外层 body 继续执行却读到了内层最后一个值。

复现：

```bash
GOTOOLCHAIN=local go test ./pkg/goflow -run '^TestTargetBehavior$' -count=20
```

正确结果应为 `x,a,x,b`。当前分支稳定得到 `x,x,x,x`，完整测试仍应保持通过。
