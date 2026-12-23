# Domain

当 `biz` 按领域拆子包，或同一业务需要多个 Repo/Relay 实现时，把共享的领域对象（DO）
和出站接口放在这里，避免 `biz` 子包互相 import 形成循环依赖。

## 放什么

- 领域对象（DO / Entity / ValueObject）。
- 出站接口：`Repo`（存储）、`Relay`（第三方调用）。
- typed error、领域事件、查询选项。

## 不放什么

- usecase 与业务事务编排 —— 属于 `internal/biz`。
- PO、存储/下游客户端、驱动类型 —— 属于 `internal/data` / `internal/facade`。
- proto/HTTP/gRPC 的 request/response DTO —— 属于 `api/...` 与 `internal/service`。
- 任何序列化 tag（`json:` / `db:`）—— DO 不绑定传输格式和存储格式。

## DO / DTO / PO

- DO：纯业务模型，不带 proto 定义和存储 tag；默认在 `biz` 中声明，拆分领域后共享 DO 下沉到这里。
- DTO：协议请求/响应模型（外部 HTTP/gRPC 的 request body / response body），由 `service` 负责 DTO ↔ DO。
- PO：存储形态模型，只存在于 `internal/data` 内部，由 `data` 负责 DO ↔ PO，不进入本包。

## 依赖规则

- 可以 import `api/...`（仅 error reason 枚举）及查询参数值类型。
- 禁止 import `biz`、`data`、`facade`、`service`、`server`。
- 不放存储 tag、协议 DTO、基础设施客户端。本包是 internal 依赖图的最底层，反向依赖会立刻制造循环。

## 接口归属原则

接口声明在使用方所在的领域层，实现放在提供方的包：

- `Repo` 由领域需要持久化而声明，实现在 `internal/data`。
- `Relay` 由领域需要调用第三方而声明，实现在 `internal/facade`。
- 接口方法只使用 DO、基础值类型与标准库类型，不出现存储原语（SQL、驱动类型）或下游协议类型（HTTP/gRPC 结构）。

> 当前 `Greeter` 示例仍在 `internal/biz` 中声明 `Greeter` 和 `GreeterRepo`；
> 领域拆分后，再把共享内容下沉到这里。
