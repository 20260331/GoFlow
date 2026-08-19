# GoFlow 打包与验证说明

GoFlow 是一个基于 Go 的组件化工作流编排引擎。项目源码、完整 Go 工具链和可运行示例都保存在镜像内，便于在容器中继续修改、编译、测试和运行。

## 标准构建

在本目录执行：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh goflow linux/amd64
```

构建 ARM64 镜像：

```bash
./build_benzhi_docker.sh goflow linux/arm64
```

脚本固定使用 `benzhi.Dockerfile`，不会覆盖或误用项目自带文件。

## 容器内验证

进入容器：

```bash
docker run --rm -it goflow:latest
```

容器内执行：

```bash
go version
go build ./...
go test ./...
go test -race ./...
go vet ./...
go run ./examples/order-flow
go run ./cmd/goflow validate --file ./rules/order.flow
go run ./cmd/goflow run --file ./rules/order.flow --chain orderFlow --input demo
```

镜像构建阶段已经执行 `go build ./...`。GoFlow 当前没有第三方模块依赖，因此不需要 `go.sum`，也不需要在容器启动后联网下载依赖。

## 目录和文件

- `benzhi.Dockerfile`：规范要求的评测 Dockerfile
- `build_benzhi_docker.sh`：多架构 Docker 构建脚本
- `BENZHI_README.md`：本打包和验证说明
- `README.md`：项目完整功能说明
- `GoFlow项目文档.md`：项目设计、开发顺序和验收标准

Dockerfile 使用官方多架构 `golang:1.22.12-bookworm` 镜像，不复制本机预编译二进制，也不写死 CPU 架构。使用脚本分别传入 `linux/amd64` 和 `linux/arm64` 即可验证两种目标架构。
