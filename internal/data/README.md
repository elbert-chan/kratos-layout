# Data

实现 `biz`（或拆分后的 `domain`）声明的 `Repo` 接口，隔离存储细节。

- `NewData` 持有数据库、缓存、消息队列等共享客户端及 cleanup；各 Repo 接收
  `*Data`，不自行创建连接。
- 构造函数返回接口：`func NewGreeterRepo(data *Data, logger log.Logger) biz.GreeterRepo`。
- 不写业务规则，不 import `service` / `server`，不暴露驱动类型。
- 当前 `greeterRepo` 是空实现（方法直接返回入参或 nil）；接入真实存储时替换实现，
  并在 Repo 内把驱动错误转换为领域错误。
