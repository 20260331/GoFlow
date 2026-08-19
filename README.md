# GoFlow

GoFlow 是一个基于 Go 的组件化工作流编排引擎。它将业务流程拆分为可复用 Node，通过声明式规则编排顺序、并行、条件、分支和循环执行。

GoFlow 是嵌入式引擎，也可以通过 HTTP API 作为独立服务运行。它不负责 Cron 定时触发，调用方可以从定时器、消息队列、HTTP 或其他业务入口触发 Chain。

## 功能总览

### 工作流 DSL

- `THEN` 顺序执行
- `WHEN` 并行执行
- `IF` 条件分支
- `SWITCH` 多分支路由
- `FOR` 有界循环
- Chain 嵌套和 Chain 参数语法
- 字符串、数字、布尔和对象字面量
- `$input`、`$context`、`$result` 变量访问
- `==`、`!=`、`>`、`>=`、`<`、`<=` 比较
- `AND`、`OR`、`NOT` 逻辑表达式
- Node 命名参数
- AST 校验、编译、格式化和计划结构检查

示例：

```text
chain orderFlow(input) {
    THEN(
        validateOrder(amount = $input.amount),
        IF($context.riskLevel >= 3, manualReview, autoPass),
        WHEN(chargePayment, sendNotification),
        FOR($input.items, processItem(item = $item)),
    )
}
```

第一阶段的无参数规则仍然兼容：

```text
chain simpleFlow {
    THEN(validate, WHEN(notify, finish))
}
```

### Node 与 SDK

普通 Node 实现 `Execute`：

```go
type Node interface {
    Name() string
    Execute(context.Context, *ExecutionContext) error
}
```

需要接收规则参数的 Node 可以额外实现：

```go
type ParameterizedNode interface {
    ExecuteWithArgs(context.Context, *ExecutionContext, map[string]any) error
}
```

Node 通过 `ExecutionContext` 访问输入、变量、其他节点结果和本节点输出：

```go
registry := goflow.NewRegistry()
registry.Register("validateOrder", func() goflow.Node {
    return validateOrderNode{}
})

engine, err := goflow.New(goflow.Config{
    Registry: registry,
    Rules:    []byte(ruleText),
})
if err != nil {
    panic(err)
}

result, err := engine.Execute(ctx, "orderFlow", input)
```

每次执行都有独立 Context。规则 Reload 会生成不可变 Plan：已经开始的 Execution 使用旧 Plan，新 Execution 使用新 Plan。

### 运行时可靠性

- 全局和 Node 级重试策略
- 固定、线性和指数退避
- Node 参数化超时
- 全局并发限制和有界执行
- 熔断器：Closed、Open、HalfOpen
- Context 取消和优雅关闭
- Saga 风格补偿步骤
- Worker Pool
- Execution 心跳、过期扫描和恢复暂停
- Execution 历史清理策略

SDK 配置示例：

```go
engine, err := goflow.New(goflow.Config{
    Registry: registry,
    Rules: rules,
    MaxConcurrency: 32,
    MaxIterations: 1000,
    RetryAttempts: 3,
    RetryDelay: 100 * time.Millisecond,
    NodePolicies: map[string]goflow.RetryPolicy{
        "chargePayment": {
            MaxAttempts: 2,
            Backoff: "exponential",
            InitialDelay: 200 * time.Millisecond,
        },
    },
    CircuitBreakers: map[string]goflow.CircuitBreakerConfig{
        "chargePayment": {
            FailureThreshold: 5,
            ResetTimeout: time.Second,
        },
    },
})
```

### 规则管理

规则管理通过 `versioning.Service` 和 `versioning.Repository` 实现：

- 文件规则源和轮询监听
- Reload 防抖
- 规则集和版本号
- SHA-256 校验和
- 发布前 Validate
- 发布、归档、回滚
- 规则发布失败保留线上版本
- 版本 Manifest

当前默认提供原子 JSON 文件 Repository，适合单机部署和示例运行。规则管理的 Repository 接口、SQLite 迁移 SQL 和表结构已经定义在 `internal/migration`，后续可以接入 SQLite、PostgreSQL 或其他数据库，而不改上层 Service。

规则版本数据包括：

```text
rule_set_name
version
content
checksum
status
author
change_note
created_at
published_at
```

### Execution 持久化和恢复

Engine 可以通过 `ExecutionRepository` 持久化运行状态：

- 唯一 Execution ID
- Chain 和规则版本
- Created、Running、Succeeded、Failed、Canceled、Paused 状态
- 输入、输出和错误
- Node 执行记录
- 心跳和 Revision
- 幂等键
- 按 Chain、状态和时间查询
- 失败重试和从暂停状态恢复

示例：

```go
store, err := goflow.OpenExecutionFile("./data/executions.json")
if err != nil {
    panic(err)
}

engine, err := goflow.New(goflow.Config{
    Registry: registry,
    Rules: rules,
    ExecutionRepository: store,
})

result, err := engine.ExecuteWithOptions(
    ctx,
    "orderFlow",
    input,
    goflow.ExecuteOptions{IdempotencyKey: "order-1001"},
)
record, err := engine.GetExecution(ctx, result.ExecutionID)
```

### HTTP API

`internal/httpapi.Server` 提供以下 API：

```text
POST /api/v1/executions
GET  /api/v1/executions/{id}
POST /api/v1/executions/{id}/cancel

POST /api/v1/rules/{name}/validate
POST /api/v1/rules/{name}/publish
POST /api/v1/rules/{name}/rollback
GET  /api/v1/rules/{name}/versions

GET /healthz
GET /readyz
GET /metrics
GET /diagnostics
```

创建 Execution 的请求：

```json
{
  "chain": "orderFlow",
  "input": {"order_id": "1001"},
  "idempotency_key": "order-1001"
}
```

HTTP 服务通过 `ExecutionService` 调用 Engine，使用异步 Execution，不会把执行生命周期绑定到创建请求的连接上。

### CLI

校验规则：

```bash
go run ./cmd/goflow validate --file ./rules/order.flow
```

运行 Chain：

```bash
go run ./cmd/goflow run \
  --file ./rules/order.flow \
  --chain orderFlow \
  --input demo
```

保留的兼容用法：

```bash
go run ./cmd/goflow \
  -rule ./rules/order.flow \
  -chain orderFlow \
  -input demo
```

CLI 的规则校验和执行都使用 SDK 的同一套 Parser、Compiler 和 Engine。

### 可观测性和运维

- Execution started/finished 事件
- Node 生命周期事件模型
- 事件订阅和有限历史缓存
- 结构化 JSON 日志
- Prometheus 风格指标输出
- 指标计时器
- Trace ID 和 Request ID
- 审计记录
- 敏感字段脱敏
- `/diagnostics` 运行时诊断
- 健康和就绪检查

事件订阅示例：

```go
bus := events.NewBus()
history := events.NewHistory(1000)
bus.Subscribe(history.Handler())

engine, _ := goflow.New(goflow.Config{
    Registry: registry,
    Rules: rules,
    EventBus: bus,
})
```

## 项目结构

```text
GoFlow/
├── cmd/goflow/              CLI 入口
├── examples/order-flow/     端到端示例
├── internal/ast/            AST 模型
├── internal/parser/         DSL Lexer、Parser、Formatter
├── internal/evaluator/      表达式求值
├── internal/compiler/       AST 到 Plan 编译
├── internal/plan/           不可变计划和结构检查
├── internal/executor/       工作流执行器
├── internal/retry/          重试和退避
├── internal/circuitbreaker/ 熔断器
├── internal/concurrency/    并发限制
├── internal/compensation/   Saga 补偿
├── internal/execution/      Execution 模型、仓储和查询
├── internal/storage/        File Repository 和迁移定义
├── internal/versioning/     规则版本 Service
├── internal/rulesource/     文件规则源
├── internal/rulewatcher/    规则监听
├── internal/service/        Execution/Rule Service
├── internal/httpapi/        HTTP handlers 和中间件
├── internal/transport/      JSON、分页和 Request ID
├── internal/events/         事件总线和历史
├── internal/metrics/        指标注册表
├── internal/audit/          审计存储
├── internal/recovery/       过期 Execution 恢复
├── internal/heartbeat/      心跳监控
├── internal/cleanup/        历史清理
├── internal/workerpool/     Worker Pool
├── internal/cli/            CLI 命令和服务启动
├── pkg/goflow/              对外稳定 SDK
├── rules/                   规则示例
└── GoFlow项目文档.md        设计、开发顺序和验收标准
```

## 运行与验证

```bash
go test ./...
go test -race ./...
go vet ./...
go run ./examples/order-flow
```

当前源码统计口径如下：

- 不包含 `*_test.go`
- 不包含前端页面
- 不包含第三方依赖和生成代码
- 67 个非测试 Go 文件
- 5,029 行非测试 Go 代码

## 设计边界

GoFlow 负责流程编排、执行控制、状态记录和运维信息，不直接负责订单、库存、支付等业务数据库。业务状态由 Node 自己管理，Node 通过 Context 与工作流交换输入和输出。

当前版本是可运行的单进程完整系统基础，已经包含规则、执行、持久化、API、CLI 和运维抽象；分布式 Worker、远程 Node、脚本沙箱和前端管理台属于后续扩展，不会改变现有 Engine 和 Repository 接口。
