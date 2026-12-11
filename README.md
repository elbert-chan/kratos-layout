# Kratos Project Layout (V3)

面向 **go-kratos v3** 的微服务项目模板：官方 [`kratos-layout`](https://github.com/go-kratos/kratos-layout)
V3 版本 + 本项目长期使用的 `domain` / `facade` 分层（已从占位目录补成可运行、可测试的实现）。

---

## 1. 架构

请求从左往右穿过四层；出站两条边都绕回 `domain`。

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

实线是调用，虚线是实现。`biz` 只 import `domain`，调 `data`/`facade` 时也只用 `domain` 的类型；
接口在 `domain` 声明、在 `data`/`facade` 实现，由 `cmd` 的 wire 注入——依赖方向与调用方向相反。

同一张图的 PlantUML 版：[`docs/architecture.puml`](./docs/architecture.puml)，渲染结果见
[`docs/architecture.png`](./docs/architecture.png)（`plantuml -tpng docs/architecture.puml` 可重新生成）。

### 分层

| 层        | 拥有                                               | 边界上流动的 | 只 import                         |
|-----------|----------------------------------------------------|--------------|-----------------------------------|
| `service` | —                                                  | DTO ↔ DO     | `api`、`biz`、`domain`            |
| `biz`     | usecase                                            | DO           | `domain`                          |
| `domain`  | DO、`Repo`/`Relay` 接口、typed error、`ListOption` | DO           | `api` 的 error reason、AIP 值类型 |
| `data`    | PO、存储客户端                                     | DO ↔ PO      | `domain`                          |
| `facade`  | 上游 wire 结构、出站客户端                         | DO           | `domain`、`conf`                  |
| `server`  | HTTP/gRPC server                                   | —            | `service`、`api`                  |

`cmd` 只做 wire 装配，不算一层。反向 import 是分层缺陷：修设计，不要修 import。

### 三种模型

| 形状 | 是什么                                | 只在     |
|------|---------------------------------------|----------|
| DTO  | proto 的 request / response           | `api`    |
| DO   | 纯领域模型，无 proto 类型、无存储 tag | `domain` |
| PO   | 存储形状，仅当与 DO 分叉时才有        | `data`   |

`domain` 单独成包，是为了 `biz` 拆成 `biz/todo`、`biz/user` 子包后不互相 import 成环。

### 适配器

数据库、缓存、消息队列都只是 `Repo` 的实现，落在哪种基础设施上不改变上层；缓存通常做装饰器，
示例用内存 map，接真实存储只改 `data`：

| 实现                           | 接口               | 连到                                       |
|--------------------------------|--------------------|--------------------------------------------|
| `todoRepo`（已实现）           | `domain.TodoRepo`  | 进程内 map；重启即清空                     |
| `cachedTodoRepo`（加缓存时）   | `domain.TodoRepo`  | Redis，包住另一个 Repo：读穿透，写只落底层 |
| `kafkaTodoRepo`（加 Kafka 时） | `domain.TodoRepo`  | Kafka                                      |
| `todoRelay`（已实现）          | `domain.TodoRelay` | 第三方 HTTP，在 `facade`                   |

构造函数一律返回接口——`NewTodoRepo(d *Data)`、`NewTodoRelay(c *conf.Endpoint, logger)`——
登记进 `ProviderSet`，由 wire 组合。`ListOptions.Filter` / `OrderBy` 已由 service 解析校验，
示例仓储只做分页；真实存储在 `data` 里把它们翻译成自己的查询。

---

## 2. 包含什么

- Kratos v3 的 HTTP / gRPC server 装配与中间件（`recovery`、`validate`）。
- proto 定义与生成的 Go 代码；生成器版本钉死在 `buf.gen*.yaml`，本机无需装插件。
- OpenAPI 文档生成（`openapi.yaml`）。
- Wire 依赖注入，`cmd` 是唯一装配点。
- 分层：`service` / `biz` / `domain` / `data` / `facade`。
- 示例资源 `Todo` 的内存仓储：不接数据库也能跑。
- AIP 列表语义（`page_size` / `page_token` / `filter` / `order_by`）与 `field_mask` 部分更新。
- 服务端流（SSE）与双向流（WebSocket）示例。
- 各层单测：domain / biz / data / facade / service。

## 3. API 约定

- 资源风格方法：Create / Get / List / Update / Delete。
- HTTP 注解用 `google.api.http`；流式端点用 `:verb`（`/v1/todos:watch`、`/v1/todos:sync`），
  避免被 `/v1/todos/{id}` 抢先匹配。
- 必填字段标 `google.api.field_behavior = REQUIRED`，由 `validate` 中间件统一校验。
- 列表请求统一 `page_size` / `page_token` / `filter` / `order_by`，分页用
  `go.einride.tech/aip/pagination`。
- 可过滤字段要在 `parseListRequest` 里登记（`filtering.DeclareIdent`）；示例内存仓储只应用分页。
- 部分更新用 `google.protobuf.FieldMask` + `fieldmask.Update`，`update_mask` 必填。
- 流式：服务端流 `WatchTodos`（SSE）与双向流 `SyncTodos`（WebSocket）。

## 4. 目录结构

```text
.
├── api/todo/v1/              proto 契约与生成的 DTO
├── cmd/server/               main.go、wire.go、wire_gen.go
├── configs/config.yaml       运行配置，支持 ${ENV:default}
├── internal/
│   ├── conf/                 配置 proto（私有，不进 buf.gen.yaml）
│   ├── domain/               DO、Repo/Relay 接口、error、ListOption
│   ├── biz/                  usecase
│   ├── data/                 Repo 实现（示例为内存 map）
│   ├── facade/               Relay 实现（第三方 HTTP/gRPC）
│   ├── service/              DTO ↔ DO，AIP 参数解析
│   └── server/               HTTP / gRPC 装配
├── docs/architecture.puml    架构图（PlantUML 源文件 + 渲染图）
├── buf.yaml / buf.lock       proto 依赖与锁
├── buf.gen*.yaml             生成模板
├── openapi.yaml              生成物
├── AGENTS.md                 分层契约
└── .github/workflows/go.yml  lint + build + vet + test
```

---

## 5. 快速开始

### 5.0 环境

| 工具   | 版本         | 说明                                                             |
|--------|--------------|------------------------------------------------------------------|
| Go     | **1.27+**    | `go.mod` 声明 `go 1.27.0`；低于 1.27 的 x/net 会让 grpc 编译失败 |
| buf    | 1.76+        | 需要 `buf.yaml` 的 `v2` 配置                                     |
| Docker | 任意近期版本 | 仅 `make docker` 需要；模板运行不依赖数据库                      |

### 5.1 新建项目

```bash
kratos new myapp --repo-url="https://github.com/elbert-chan/kratos-layout.git"
cd myapp

# 改模块路径：go.mod、proto 的 go_package、Go import
go mod edit -module github.com/your-org/myapp
grep -rl "github.com/go-kratos/kratos-layout" --include="*.go" --include="*.proto" . \
  | xargs sed -i '' 's#github.com/go-kratos/kratos-layout#github.com/your-org/myapp#g'

make init && make all && go test ./...
```

### 5.2 本地运行

```bash
make init          # 安装 buf / wire
make all           # 生成 api、config、wire
go run ./cmd/server -conf ./configs
```

HTTP `0.0.0.0:8000`，gRPC `0.0.0.0:9000`。示例仓储是内存实现，启动不需要任何外部依赖
（接真实存储时在 `internal/data` 里加客户端）。

`configs/config.yaml` 里的 `${KEY:默认值}` 由 kratos 默认 resolver 解析，取值来自
`KRATOS_<KEY>` 环境变量（`KRATOS_ENDPOINT_WEBHOOK_ADDR` 这类嵌套写法不生效）：

```bash
KRATOS_WEBHOOK_ADDR=http://127.0.0.1:8081 go run ./cmd/server -conf ./configs
```

`endpoint.webhook.addr` 留空时 facade 退化为 no-op relay。

### 5.3 Make 目标

```bash
make lint       # buf lint
make api        # pb.go / grpc / http / openapi.yaml
make config     # internal/conf 的 conf.pb.go
make generate   # wire + go mod tidy
make all        # 以上全部
make test       # go test -race ./...
make build      # 编译到 bin/
make docker     # 构建镜像
```

`go.mod` 里 `github.com/google/wire` 的版本必须等于 `Makefile` 的 `WIRE_VERSION`，否则 `make generate` 冲突。

---

## 6. 代码生成

生成器全部用 `go run <plugin>@<版本>` 调用，本机无需安装 protoc 插件，版本钉死在
`buf.gen.yaml` / `buf.gen.config.yaml`。

| buf.yaml 项 | 内容                                                    |
|-------------|---------------------------------------------------------|
| `modules`   | `api`（对外契约）、`internal`（私有配置 proto）         |
| `deps`      | `buf.build/googleapis/googleapis`                       |
| `lint`      | STANDARD，按 kratos/AIP 惯例关 6 条，每条例外都注了原因 |

外部依赖的 commit 与 digest 由 `buf.lock` 钉死；模块缓存在 `~/.cache/buf`，
只有新机器首次构建和 `buf dep update` 需要联网。

新增依赖：改 `buf.yaml` → `buf dep update` → `make api && go build ./... && go test ./...`，
`buf.yaml` 与 `buf.lock` 一起提交。

生成物不可手改：`*.pb.go`、`*_grpc.pb.go`、`*_http.pb.go`、
`wire_gen.go`、`openapi.yaml`。`.gitattributes` 已标 `linguist-generated`，review 时折叠 diff。

---

## 7. 新增一个资源

五步，每步对应一个 `ProviderSet`，漏一个 wire 就报错。

1. **DTO**：`api/<domain>/<version>/` 定义 Create / Get / List / Update / Delete，`make api`。
2. **DO + 接口**：`internal/domain/` 加 DO、`<Resource>Repo`、按需 `<Resource>Relay`、typed error、`ListOption`。
3. **Repo 实现**：`internal/data/` 实现 `domain.<Resource>Repo`；要持久化时在这里接存储。
4. **Relay 实现**（可选）：`internal/facade/`，加入 `facade.ProviderSet`。
5. **装配**：登记 `data` / `biz` / `service` 的 `ProviderSet`，在 `internal/server` 注册 service，`make all`。

---

## 8. 测试

| 层        | 方式                        | 文件                            |
|-----------|-----------------------------|---------------------------------|
| `domain`  | 纯函数与常量映射            | `internal/domain/todo_test.go`  |
| `biz`     | fake repo + fake relay      | `internal/biz/todo_test.go`     |
| `data`    | 直接单测内存仓储            | `internal/data/todo_test.go`    |
| `facade`  | `httptest` 假上游           | `internal/facade/todo_test.go`  |
| `service` | fake repo 测转换与 AIP 校验 | `internal/service/todo_test.go` |

```bash
go test -race ./...
```

`data` 没有数据库依赖：内存仓储直接测，`go test` 不需要 Docker 或 MySQL。

---

## 9. Docker

```bash
make docker

docker run --rm -p 8000:8000 -p 9000:9000 \
  -v </path/to/your/configs>:/data/conf \
  <your-image>
```

---

## 10. 与旧版 layout 的差异

| 旧版（kratos v2）             | 本模板（kratos v3）                        |
|-------------------------------|--------------------------------------------|
| `kratos/v2`                   | `kratos/v3`                                |
| `log.Logger` + `log.Helper`   | `*slog.Logger`                             |
| `protoc` + `third_party`      | `buf` v2 + `deps:` 远端依赖                |
| 无 ORM                        | 内存仓储（旧版 data 是 TODO 占位）         |
| 手写分页参数                  | AIP `page_size/page_token/filter/order_by` |
| `internal/domain` 只有 README | 真实共享层：DO + Repo/Relay 接口 + error   |
| `internal/facade` 只有 README | 真实 webhook relay：no-op 降级 + httptest  |
| `greeter` 示例                | `todo` 示例：CRUD、列表语义、流式 RPC      |

与官方 main 的差异：多了 `internal/domain`（供 biz 分包共享）、多了 `internal/facade`
（第三方调用与基础设施分离）、CI 增加 `buf lint`、补了 `make lint/test/docker`；
数据层则回到 v3.0.0 的内存仓储（官方 main 已换成 ent + MySQL）。

接真实存储只动 `internal/data`，`biz`、`service` 一行不改。

---

## 11. License

MIT，见 [LICENSE](./LICENSE)。
