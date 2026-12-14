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

## 状态

已有设计数值（`view/theme`，由 `tokens.json` 生成）、平台接口（`platform`）、客户端核心（`core/`：账号、设置、模式信息、匹配、好友房、本地对局、联机对局（象棋与揭棋）、记录、聊天）和人机引擎（`engine`）。界面还没有代码。
