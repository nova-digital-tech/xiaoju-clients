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

现在的应用可以用游客身份或手机验证码登录，手机号首次登录时设置头像和昵称，然后进入首页。首页的「象棋」入口目前打开人机对局：选一个难度，执红先行，点击或拖动棋子下完一整局；其他入口还没有开放。登录需要先启动服务端 `xiaoju`。核心和人机引擎的测试自带替身服务端和替身时钟，不需要启动 `xiaoju`。

需要 Go 1.27.5 或更高版本，以及能拉取私有仓库 `xiaoju-core` 的 GitHub 权限。命令由 Makefile 提供，按 macOS 编写；实际工作由 MyGo 的命令行工具完成（`go tool mygo`，版本锁定在 `go.mod`）。

```bash
export GOPRIVATE='github.com/nova-digital-tech/*'   # 私有模块不走公共代理

make doctor       # 检查本机能构建哪些平台
make check        # gofmt、go vet 和 MyGo 的界面写法检查
make test         # go test ./...
```

### 运行

三个命令都带热重载：改了代码会重新构建并重启应用。

| 命令 | 在哪里运行 | 默认的服务端地址 |
|---|---|---|
| `make dev` | 本机（macOS） | `ws://localhost:8080/ws` |
| `make dev-ios` | iOS 模拟器 | `ws://localhost:8080/ws` |
| `make dev-android DEVICE=<模拟器>` | Android 模拟器 | `ws://10.0.2.2:8080/ws`（模拟器里访问本机的地址） |

- `make devices` 列出可用的模拟器和设备，`DEVICE=<名称>` 指定一个。Android 没有已启动的模拟器时必须给 `DEVICE`，命令会启动它。
- `SERVER=<地址>` 换一个服务端，例如 `make dev SERVER=ws://192.168.1.20:8080/ws`。
- 本机的服务端在 `xiaoju` 仓库用 `make run` 启动。

### 打包

打包必须用 `SERVER` 给出服务端地址，没有默认值；`VERSION` 可选，不给则用 `mygo.json` 里的版本。产物在 `build/`。

```bash
make build-macos   SERVER=wss://<域名>/ws VERSION=1.0.0   # .app 和 .dmg
make build-windows SERVER=wss://<域名>/ws                 # .exe
make build-android SERVER=wss://<域名>/ws                 # .apk 和 .aab
make build-ios     SERVER=wss://<域名>/ws                 # .ipa
make build-all     SERVER=wss://<域名>/ws                 # 以上四个
make clean                                                # 删除 build/ 和 .mygo/
```

四个平台的包都在 Mac 上出，Windows 的包是交叉编译的，Windows 机器只用来安装和测试。各平台还需要：

| 平台 | 还需要什么 |
|---|---|
| macOS | 给别的 Mac 用要有 Developer ID 证书；没有则是临时签名，只能本机运行 |
| Windows | 安装包要先装 NSIS（`brew install makensis`）；没装时只出 `.exe` |
| Android | 没有配置密钥库时用调试密钥签名，只能自己安装测试 |
| iOS | 要有开发者团队的发布证书和描述文件，否则构建失败 |

### 其他命令

```bash
go test ./core/ -run TestOnline          # 只跑联机对局的用例
go generate ./view/theme                 # tokens.json 改动后重新生成 tokens_gen.go
go tool mygo generate                    # locales/*.json 改动后重新生成 catalog_gen.go
go tool mygo i18n check                  # 检查三种语言的文案是否对应
go run scripts/sync_api.go -ref <提交>   # 从 xiaoju 复制 api/ 并更新 scripts/api.sum
```

`api/` 由 `sync_api.go` 写入，不手工修改；它与 `scripts/api.sum` 不一致时 `go test ./scripts/` 会失败。

## 状态

已有设计数值（`view/theme`，由 `tokens.json` 生成）、平台接口和真实平台适配（`platform`、`platform/native`）、客户端核心（`core/`：账号、设置、模式信息、匹配、好友房、本地对局、联机对局（象棋与揭棋）、记录、聊天）、人机引擎（`engine`）、程序入口（`main.go`、`mygo.json`），以及界面的第一部分：核心与界面的连接（`view`）、公用组件和棋盘（`view/component`）、两套皮肤的外观（`view/skin`）、三种语言的文案（`locales`）、图片和字体（`assets`），和启动、登录、首次登录资料、首页、人机对局这几个页面（`view/page`）。联机对局和其他页面还没有代码。
