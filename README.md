# xiaoju-clients

小J对弈的客户端。用 Go 和 MyGo 的原生界面编写，一套代码运行在 Android、iOS、Windows、macOS 上。

## 文档

| 文档 | 内容 |
|---|---|
| `docs/architecture.md` | 客户端架构：技术栈、核心与界面的分工、约束、登录方式 |

系统全貌和与服务端的接口约定见 `xiaoju` 仓库的 `docs`。

## 相关仓库

| 仓库 | 内容 |
|---|---|
| `xiaoju` | 服务端，也是联机协议、接口定义、状态码的所有者 |
| `xiaoju-core` | 服务端和客户端共用的 Go 代码，规则包在其中 |

## 本地运行

界面还没有代码，目前没有可以启动的应用。现在能在本机做的是构建并运行客户端核心和人机引擎的测试；核心的场景测试自带替身服务端和替身时钟，不需要启动 `xiaoju`。

需要 Go 1.27.5 或更高版本，以及能拉取私有仓库 `xiaoju-core` 的 GitHub 权限。

```bash
export GOPRIVATE='github.com/nova-digital-tech/*'   # 私有模块不走公共代理

gofmt -l .        # 应无输出
go vet ./...
go test ./...
```

常用的单项命令：

```bash
go test ./core/ -run TestOnline          # 只跑联机对局的用例
go generate ./view/theme                 # tokens.json 改动后重新生成 tokens_gen.go
go run scripts/sync_api.go -ref <提交>   # 从 xiaoju 复制 api/ 并更新 scripts/api.sum
```

`api/` 由 `sync_api.go` 写入，不手工修改；它与 `scripts/api.sum` 不一致时 `go test ./scripts/` 会失败。

与真实服务端联调要等界面和真实平台适配（`platform/native`）接入后进行，服务端的启动方法见 `xiaoju` 仓库的 README。

## 状态

已有设计数值（`view/theme`，由 `tokens.json` 生成）、平台接口（`platform`）、客户端核心（`core/`：账号、设置、模式信息、匹配、好友房、本地对局、联机对局（象棋与揭棋）、记录、聊天）和人机引擎（`engine`）。界面还没有代码。
