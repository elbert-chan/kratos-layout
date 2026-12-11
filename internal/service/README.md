# Service

接入层过后的服务入口，依赖 biz 包。

## 职责

- 实现 `api/...` 中生成的 gRPC / HTTP handler 接口（嵌入 `Unimplemented*Server`）。
- 把 proto 的 DTO 解析成 `domain` 的 DO，把 DO 组装回 proto 响应。
- 解析 AIP 的 `filter` / `order_by` / `page_token`，应用 `field_mask`。
- 在本层完成入参校验（id 是否合法、必填字段是否缺失），再委托给 usecase。

## 依赖规则

- **可以** import `internal/domain`、`internal/biz` 和 `api/...`。
- **禁止** import `internal/data`、`internal/facade`。
- **禁止** 出现 PO、`*sql.DB`、SQL。

## 约定

- 一个资源一个文件：`todo.go`。
- `convertTodo`（DTO → DO）写成本包自由函数；反方向在返回处直接构造 proto 响应。
- 新增可过滤字段必须在 `parseListRequest` 的 `filtering.DeclareIdent` 里登记，否则 `filter=xxx`
  直接 400；bool 字段用存在式（`filter=completed`、`filter=NOT completed`），AIP 库不接受 `= true`。
  示例内存仓储只应用分页，`filter` / `order_by` 的落地在真实仓储里补。
- 流式 RPC 的 HTTP 路由用 `:verb`（`/v1/todos:watch`），避免被 `/v1/todos/{id}` 抢先匹配。
