# Kratos Project Layout (V3)

go-kratos v3 微服务项目模板：官方 [`kratos-layout`](https://github.com/go-kratos/kratos-layout) v3
+ `internal/domain` / `internal/facade` 两层。分层约定见 [AGENTS.md](./AGENTS.md)。

## 架构

![架构图](docs/architecture.png)

实线调用、虚线实现：`biz` 只依赖 `domain` 声明的接口，`data` / `facade` 分别实现它。

## 应用类型与组合

五类应用角色、新项目拆分和历史项目组合应用的约定集中见
[docs/application-types.md](docs/application-types.md)。当前模板提供
`internal/server/task.go` 作为 task 角色入口，`pkg/transport/worker` 作为后台循环的
生命周期工具包；示例默认仍只启动 HTTP/gRPC。

## 快速开始

需要 Go 1.27+、buf 1.76+。

```bash
kratos new myapp --repo-url="https://github.com/elbert-chan/kratos-layout.git"
cd myapp

# 改模块路径：go.mod、proto 的 go_package、手写 Go 的 import。
# 生成物（*.pb.go、wire_gen.go）不要手改，交给 make all 重新生成。
go mod edit -module github.com/your-org/myapp
find . -type f \( -name '*.go' -o -name '*.proto' \) ! -name '*.pb.go' ! -name 'wire_gen.go' \
  -exec perl -pi -e 's#github\.com/go-kratos/kratos-layout#github.com/your-org/myapp#g' {} +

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
- `pkg/transport/worker`（后台循环生命周期工具包）与 `internal/server/task.go`（task 角色适配入口）
- 示例资源 `Todo` 用内存仓储，接真实存储只改 `internal/data`
- CI 增加 `buf lint` / `vet` / `-race`，Makefile 补 `lint` / `test` / `docker`

## License

MIT
