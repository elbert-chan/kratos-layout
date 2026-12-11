# Kratos Project Layout (V3)

go-kratos v3 微服务项目模板：官方 [`kratos-layout`](https://github.com/go-kratos/kratos-layout) v3
+ `internal/domain` / `internal/facade` 两层。分层约定见 [AGENTS.md](./AGENTS.md)。

## 架构

```mermaid
%%{init: {"flowchart": {"curve": "basis", "nodeSpacing": 42, "rankSpacing": 48}}}%%
flowchart LR
    CLIENT([client]):::ext -->|HTTP / gRPC| SERVER(["server<br/>HTTP · gRPC"]):::transport --> SERVICE(["service<br/>DTO ↔ DO"]):::transport --> BIZ(["biz<br/>usecase"]):::core
    BIZ --> DATA(["data<br/>Repo 实现"]):::infra
    DATA --> DB[("数据库")]:::ext
    DATA --> CACHE[("缓存")]:::ext
    DATA --> MQ[("消息队列")]:::ext
    BIZ --> FACADE(["facade<br/>Relay 实现"]):::infra --> THIRD[("第三方服务")]:::ext
    DATA -.->|实现| DOMAIN{{"domain<br/>DO · Repo · Relay"}}:::contract
    FACADE -.->|实现| DOMAIN

    classDef transport fill:#eef2ff,stroke:#6366f1,stroke-width:1.5px,color:#312e81
    classDef core fill:#f5f3ff,stroke:#8b5cf6,stroke-width:1.5px,color:#4c1d95
    classDef contract fill:#fff1f2,stroke:#fb7185,stroke-width:1.5px,color:#881337
    classDef infra fill:#ecfdf5,stroke:#34d399,stroke-width:1.5px,color:#065e46
    classDef ext fill:#f8fafc,stroke:#cbd5e1,stroke-width:1.5px,color:#334155
```

实线调用、虚线实现：`biz` 只依赖 `domain` 声明的接口，`data` / `facade` 分别实现它。
PlantUML 版：[`docs/architecture.puml`](./docs/architecture.puml)。

## 快速开始

需要 Go 1.27+、buf 1.76+。

```bash
kratos new myapp --repo-url="https://github.com/elbert-chan/kratos-layout.git"
cd myapp

# 改模块路径：go.mod、proto 的 go_package、Go import
go mod edit -module github.com/your-org/myapp
grep -rl "github.com/go-kratos/kratos-layout" --include="*.go" --include="*.proto" . \
  | xargs sed -i '' 's#github.com/go-kratos/kratos-layout#github.com/your-org/myapp#g'

make init && make all && go test ./...
```

运行（示例仓储在内存，不需要数据库）：

```bash
go run ./cmd/server -conf ./configs     # HTTP :8000 · gRPC :9000
```

配置用 `${KEY:默认值}` 占位，`KRATOS_<KEY>` 环境变量覆盖。

## 常用命令

```bash
make init       # 安装 buf / wire
make api        # 生成 proto 与 openapi.yaml
make config     # 生成 internal/conf
make generate   # wire + go mod tidy
make all        # 以上全部
make lint       # buf lint
make test       # go test -race ./...
make build      # 编译到 bin/
make docker     # 构建镜像
```

`*.pb.go`、`*_http.pb.go`、`wire_gen.go`、`openapi.yaml` 是生成物，勿手改。

## 与官方模板的差异

- 多 `internal/domain`（DO、Repo/Relay 接口、typed error、ListOption）与 `internal/facade`（第三方调用）
- 示例资源 `Todo` 用内存仓储，接真实存储只改 `internal/data`
- CI 增加 `buf lint` / `vet` / `-race`，Makefile 补 `lint` / `test` / `docker`

## License

MIT
