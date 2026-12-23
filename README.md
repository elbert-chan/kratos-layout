# Kratos Project Template

## Kratos core

![image](./kratos-core.png)

## 文档

- [应用类型与组合](docs/application-types.md)
- 分层约定：[domain](internal/domain/README.md) / [facade](internal/facade/README.md) / [data](internal/data/README.md) / [biz](internal/biz/README.md) / [service](internal/service/README.md) / [server](internal/server/README.md)
- 后台生命周期工具：[pkg/transport/worker](pkg/transport/worker/README.md)；`internal/server/task.go` 提供 task 角色入口，默认未启用

## 分层模型（DTO / DO / PO）

三种模型沿分层边界流转，`service` / `data` / `facade` 负责边界转换（`(X)` 表示模型，`[X]` 表示层/组件；图只画请求方向，响应沿原路反向转换）：

```text
client ──► (DTO) ──► [service] ──► (DO) ──► [biz/domain] ──► (DO) ──► [data] ──► (PO) ──► storage
                                                    ▲                    ▲
                                            declares│                    │ implements
                                                    └───── Repo IF ──────┘

client ──► (DTO) ──► [service] ──► (DO) ──► [biz/domain] ──► (DO) ──► [facade] ──► third party
                                                    ▲                    ▲
                                            declares│                    │ implements
                                                    └───── Relay IF ─────┘
```

> `[biz/domain]`：v2.1 中 DO 与 Repo/Relay 接口默认在 `biz` 声明并使用；按领域拆分子包后（v3 布局）下沉到 `domain`，由 `biz` 依赖使用。

- **DTO（Data Transfer Object）**：协议请求/响应模型，即 `.proto` 定义的 request/response 及由此生成的 HTTP/gRPC 消息。对外 HTTP/gRPC 的 request body 与 response body 都是 DTO，既不是 DO 也不是 PO；DTO 属于 `api/...`，只在 `service` 边界转换。
- **DO（Domain Object）**：纯业务模型，不带 proto 定义、序列化 tag 或存储 tag。默认在 `biz` 中声明；领域拆分子包后，共享 DO 与 Repo/Relay 接口下沉到 `internal/domain`。
- **PO（Persistent Object）**：存储形态模型，仅当存储结构与 DO 不一致时存在，留在 `internal/data` 内部，不向上层暴露。

边界规则：`service` 只做 DTO ↔ DO，并在返回处直接组装 proto 响应；`biz` 只操作 DO 和 Repo/Relay 接口，不接触 DTO、PO；`data` 在内部做 DO ↔ PO，只接收/返回 DO；`facade` 只接收/返回 DO，上游 payload 类型保持私有。

## Install Kratos
```
go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
```
## Create a service
```
# Create a template project
kratos new myapp --repo-url="https://github.com/elbert-chan/kratos-layout.git"

cd server
# Add a proto template
kratos proto add api/server/server.proto
# Generate the proto code
kratos proto client api/server/server.proto
# Generate the source code of service by proto file
kratos proto server api/server/server.proto -t internal/service

go generate ./...
go build -o ./bin/ ./...
./bin/server -conf ./configs
```
## Generate other auxiliary files by Makefile
```
# Download and update dependencies
make init
# Generate API files (include: pb.go, http, grpc, validate, swagger) by proto file
make api
# Generate all files
make all
```
## Automated Initialization (wire)
```
# install wire
go get github.com/google/wire/cmd/wire

# generate wire
cd cmd/server
wire
```

## Docker
```bash
# build
docker build -t <your-docker-image-name> .

# run
docker run --rm -p 8000:8000 -p 9000:9000 -v </path/to/your/configs>:/data/conf <your-docker-image-name>
```
