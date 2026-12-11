# Biz

领域内核心业务逻辑以 usecase 形式存放于此目录下。

## 职责

- 编排 `internal/domain` 中声明的领域对象与出站接口（`TodoRepo`、`TodoRelay`），完成一次完整的业务事务。
- 校验业务规则（例如标题不能为空），把失败转换为 `domain` 中定义的 typed error。
- 写入成功后通过 relay 发布领域事件；relay 失败只记日志，不影响已提交的写入。

## 依赖规则

- **可以** import `internal/domain`。
- **禁止** import `api/...`：DTO 与 error reason 枚举由 `service` / `domain` 各自负责，
  biz 不需要触碰协议层。
- **禁止** import `internal/data`、`internal/facade`、`internal/service`、`internal/server`。
- **禁止** 出现 `*sql.DB`、`http.Client`、proto 的 request/response 类型。

## 何时拆分本包

usecase 数量变多后，按领域实体拆成子包（`internal/biz/todo`、`internal/biz/user`）。
拆分后若两个子包需要互相引用对方的领域对象或接口，把它们下沉到 `internal/domain`，
而不是让 `biz` 子包之间互相 import —— 这正是 `internal/domain` 存在的理由。
