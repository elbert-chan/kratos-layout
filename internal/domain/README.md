# Domain

可以理解为 biz 包的背包：将领域对象、各种外部依赖的接口（repo、relay）等
本应存放在 biz 包内的内容保存于此目录下，避免 biz 分包后形成循环依赖。

## 本包拥有什么

| 内容 | 示例 |
|---|---|
| 领域对象（DO / Entity / ValueObject） | `Todo`、`TodoStatus` |
| 基础设施侧出站接口（Repo） | `TodoRepo` |
| 外部服务侧出站接口（Relay） | `TodoRelay` |
| 领域事件 | `TodoEvent`、`TodoChangeAction` |
| typed error | `ErrTodoNotFound`、`ErrTodoInvalidArgument` |
| 查询选项 | `ListOption`、`ListOptions`、`ApplyListOptions` |

## 本包**不**拥有什么

- usecase / 业务事务编排 —— 那是 `internal/biz`。
- 存储或下游客户端、PO、`*sql.DB` 这类驱动类型 —— 那是 `internal/data` / `internal/facade`。
- proto 的 request / response 类型 —— 那是 `internal/service`。
- 任何序列化 tag（`json:` / `db:`）—— DO 不绑定传输格式与存储格式。

## 依赖规则

- **可以** import：`api/...`（仅 error reason 枚举）、AIP 的 `filtering` / `ordering`
  值类型、`google/uuid`、`go-kratos/kratos/v3/errors`。
- **禁止** import：`internal/biz`、`internal/data`、`internal/facade`、
  `internal/service`、`internal/server`。

本包是 internal 依赖图的最底层，任何"反向"依赖都会立刻制造循环。

## 为什么需要它

`biz` 迟早会按实体拆包：

```
internal/biz/todo/    usecase 与 Todo 相关
internal/biz/user/    usecase 与 User 相关
```

一旦两个子包需要引用同一份领域对象或接口，互相 import 就成环。
把这些共享词汇下沉到 `domain` 后，依赖关系收敛为：

```
biz/todo ──► domain ◄── biz/user
              ▲ ▲
       data ──┘ └── facade
```

## 接口的归属原则

> 接口声明在**使用方**所在的领域层，实现放在**提供方**的包。

- `TodoRepo` 由领域需要持久化而声明，实现在 `internal/data`。
- `TodoRelay` 由领域需要通知外部而声明，实现在 `internal/facade`。
- 接口方法只使用 DO、`uuid.UUID` 这类基础值类型与标准库类型，
  绝不出现存储原语（SQL、驱动类型）或下游协议类型（HTTP/gRPC 结构）。
