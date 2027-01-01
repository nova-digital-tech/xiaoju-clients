# xiaoju-clients

[English](README.md) | 简体中文

小J对弈的客户端：中国象棋与揭棋。用 Go 和 [MyGo](https://github.com/egoist/mygo) 的原生界面编写，一套代码运行在 Android、iOS、Windows、macOS、Linux 上。

> **能读，暂时不能直接构建。** 本仓库依赖规则包 `xiaoju-core`，联机功能需要服务端 `xiaoju`，这两个仓库目前没有公开。没有它们的访问权限时，`go build` 会在拉取依赖这一步失败。

## 文档

| 文档 | 内容 |
|---|---|
| `docs/architecture.md` | 客户端架构：技术栈、核心与界面的分工、约束、登录方式 |
| `docs/mygo-usage.md` | 本仓库怎样写 MyGo 界面：布局、信号、样式、公用组件、加页面、测试、踩过的坑 |
| `docs/mygo-game-pages.md` | 同上，只讲有棋盘的页面：字体、皮肤、场景图、声音、性能、拖动、鼠标反馈 |

文档为英文。与服务端的接口约定在 `spec/`（联机协议、接口定义、状态码），由 `xiaoju` 仓库维护，这里是复制件。系统全貌在 `xiaoju` 仓库的 `docs`（未公开）。

## 相关仓库

| 仓库 | 内容 |
|---|---|
| `xiaoju` | 服务端，也是联机协议、接口定义、状态码的所有者（未公开） |
| `xiaoju-core` | 服务端和客户端共用的 Go 代码，规则包在其中（未公开） |

## 本地运行

首次打开应用是引导页：可以用手机验证码（中国大陆或新加坡号码）登录，也可以不注册、取好昵称和头像直接使用，然后进入首页。没有账号时可以下人机对局、用 Wi-Fi 与身边的好友对弈、看本机的对局记录，其他功能点开时提示登录。首页的「象棋」「揭棋」入口打开各自的页面，里面有排位赛和自由对局：选好后进入模式页，看段位或定级进度和规则，开始匹配（可以取消），匹配到对手后进入联机对局，对局中有双方的计时和吃子、求和与悔棋请求、连接状态，终局显示结果和分数变化，可以再来一局；没有登录时点排位赛或自由对局会提示登录，登录后接着进入。首页的「好友对战」顶部切换在线对战或 Wi-Fi 对战（没有账号时默认 Wi-Fi；切换不提示登录，点在线的创建或加入时才提示）。Wi-Fi 不经过服务器：两台设备连同一个 Wi-Fi，一方创建房间（可以设 4 位数字密码），另一方在附近的房间里选，或扫码、输入地址加入，断线后等 60 秒，没有恢复则本局作废。联网时可以创建房间（选棋种、执子方、时间和步数限制，象棋还可以设置让子）或输入七位房间号加入；在房间里可以复制房间号，客人准备后房主开始对局，房主可以在开局前改设置或关闭房间，终局后可以再来一局回到房间。联机对局中可以打开聊天：快捷短语，好友对局还能发不超过 50 字的文字；可以屏蔽对手，排位和自由对局中可以举报对手；点头像打开玩家名片，显示段位和战绩。「象棋」页面里还有人机对局：先选难度、执红执黑或随机、是否限时，并可以点电脑一方的棋子让子，然后点击或拖动棋子下完一整局；对局中有双方的计时和吃子、左下角的菜单（悔棋、重新开始、设置、认输、退出）、局内的棋盘设置、落子音效，终局弹出结算；点首页的头像打开账户菜单：登录后可以看个人资料、改昵称和头像、看账号绑定、进系统设置、退出登录；没有登录时可以改本机的昵称和头像、登录或注册、进系统设置；系统设置里可以换界面语言、棋盘皮肤，开关落子音效和棋盘坐标。首页的「模拟棋局」（需要登录）可以从棋子区拖子摆出局面（可撤销，可粘贴 FEN），校验通过后在同一块棋盘上开始模拟，双方都由自己走，可以往回看、改走、在沙盘里试走；结束模拟回到摆棋，离开时进度自动存为本机草稿；人机和联机的象棋对局中也可以打开沙盘；「对局记录」列出本机最近 20 场下完的对局，可以逐步回放，并从任一步进入自由摆棋推演；登录用户可以在结算或回放时录入棋谱，在「我的棋谱」里查看、改名和删除，按月分组、可以搜索，也可以导入一局或多局的 PGN 文件，导出当前一局、选中的或全部棋谱。

命令由 Makefile 提供，按 macOS 编写；实际工作由 MyGo 的命令行工具完成（`go tool mygo`，版本锁定在 `go.mod`）。按下面的顺序做一遍，就能在本机开发。

### 1. 准备

需要 Go 1.27.5 或更高版本、Docker（服务端的数据库用），以及能拉取私有仓库 `xiaoju-core` 的 GitHub 权限。服务端在 `xiaoju` 仓库，也要拉到本机。

```bash
export GOPRIVATE='github.com/nova-digital-tech/*'   # 私有模块不走公共代理
make doctor                                         # 检查本机能构建哪些平台
```

`make doctor` 里只在本机运行时，`go`、`macOS` 两行打勾即可；iOS 模拟器另需 `xcode`、`ios sdk`，Android 模拟器另需 `android`、`ndk`、`jdk`。标「optional」的和签名、描述文件两行只影响打包。

### 2. 启动服务端

登录需要服务端。在 `xiaoju` 仓库里：

```bash
make up     # 启动 PostgreSQL 和 Redis
make run    # 启动服务端，占用这个终端；Ctrl-C 停止
```

日志出现 `serving addr=[::]:8080` 即已就绪，`curl -i http://localhost:8080/healthz` 返回 200。本机的短信是替身，不发短信，验证码是手机号的后 6 位。

### 3. 启动客户端

另开一个终端，在本仓库里按要运行的平台选一个。几个平台可以同时开，各占一个终端。每个命令都是：出现 `Watching for changes` 时应用已打开，Ctrl-C 停止。

`make devices` 列出本机能用的模拟器和设备，以及各自是否已启动（`booted` / `shutdown`）。

#### macOS（本机）

```bash
make dev                    # 界面语言按应用里的选择，没选过则跟随系统
make dev LOCALE=zh-Hans     # 这一次用简体中文
```

- 应用直接在桌面上打开一个窗口。关掉这个窗口也会结束 `make dev`。
- 没有 Apple 开发证书时应用是临时签名，每次重新构建后 macOS 会再问一次权限和钥匙串。

#### iOS 模拟器

需要 Xcode 和它的 iOS 模拟器（`make doctor` 的 `xcode`、`ios sdk`、`simulators` 三行）。

```bash
open -a DeviceHub                       # 打开模拟器的窗口
make dev-ios                            # 用已启动的那一台，界面语言没选过时跟随模拟器的系统
make dev-ios LOCALE=zh-Hans             # 这一次用简体中文
make dev-ios DEVICE='iPhone 18 Pro'     # 指定一台，没启动的会被启动；名称取自 make devices
```

- `make dev-ios` 只把应用装进模拟器并运行，不打开模拟器的窗口，所以要先开 DeviceHub，在设备列表里选那一台。Xcode 27 起模拟器由 Xcode 自带的 DeviceHub 显示，不再有 Simulator 这个程序；更早的 Xcode 用 `open -a Simulator`。
- 模拟器和本机共用网络，服务端地址就是 `ws://localhost:8080/ws`。
- 试中文输入要先在模拟器里加键盘：设置 → 通用 → 键盘 → 键盘 → 添加新键盘 → 简体中文。连着 Mac 键盘时不弹出屏幕键盘，用的是 Mac 的输入法。

#### Android 模拟器

需要 Android SDK、NDK、JDK 和至少一个模拟器（`make doctor` 的 `android`、`ndk`、`jdk`、`emulators` 四行）。

```bash
make dev-android DEVICE=Medium_Phone_API_37.0                  # 名称取自 make devices
make dev-android                                               # 已经有一台启动着时可以不给 DEVICE
make dev-android DEVICE=Medium_Phone_API_37.0 LOCALE=zh-Hans   # 这一次用简体中文
```

- 没有已启动的模拟器时必须给 `DEVICE`，命令会启动它并等它开机。`make dev-android` 结束后模拟器继续运行。
- 模拟器里的 `localhost` 是模拟器自己，访问本机要用 `10.0.2.2`，所以默认的服务端地址是 `ws://10.0.2.2:8080/ws`，不用自己改。
- 第一次构建要几分钟，之后快得多。

#### 真机和 Windows

- **iPhone、Android 手机**：`make devices` 里 `KIND` 为 `device` 的就是连着的真机，用 `DEVICE=<名称>` 指定。手机访问不到本机的 `localhost`，要用 `SERVER` 给出本机在局域网里的地址，例如 `make dev-ios DEVICE='<手机名称>' SERVER=ws://192.168.1.20:8080/ws`。iPhone 还需要 Apple 开发证书和描述文件（`make doctor` 的 `signing`、`profiles` 两行）。
- **Windows**：没有 `dev` 命令。在 Mac 上用 `make build-windows SERVER=…` 出包（见下面的「打包」），拿到 Windows 机器上运行。

#### Linux（OrbStack）

没有 `dev` 命令。在 Mac 上出 Linux 包，装到 OrbStack 的一台 Ubuntu 机器里，用远程桌面看。OrbStack 的机器没有显卡，MyGo 改用 CPU 绘制，帧率不作数。

```bash
orb create ubuntu:noble xiaoju-linux
orb -m xiaoju-linux sudo apt-get install -y --no-install-recommends \
  xfce4 xfce4-terminal xorgxrdp xrdp dbus-x11 fcitx5 fcitx5-chinese-addons \
  fcitx5-frontend-gtk4 im-config fonts-noto-cjk libgtk-4-1
make build-linux SERVER=ws://host.orb.internal:8080/ws          # 机器里访问本机用 host.orb.internal
orb -m xiaoju-linux sudo apt install -y ./build/linux-arm64/xiaoju_0.1.0_arm64.deb
orb -m xiaoju-linux sudo passwd $USER                          # 远程桌面登录用的密码
```

- 在机器里的 `~/.xsession` 写上 `export GTK_IM_MODULE=fcitx XMODIFIERS=@im=fcitx`、`fcitx5 -d --replace`、`exec startxfce4`。
- 用 Mac 的 Windows App 连 `orb list` 给出的 IP（不认 `.orb.local` 的名字；要在「隐私与安全性 → 本地网络」里允许 Windows App），用户名是 Mac 的用户名。
- 应用在「游戏 → 小J对弈」，或在终端里运行 `/opt/xiaoju/xiaoju`。
- 切换拼音：Ctrl+Space 被 Mac 占用，在 `~/.config/fcitx5/config` 里把 `[Hotkey/TriggerKeys]` 设为 `F9`，`[Behavior]` 设 `ActiveByDefault=True`。
- 不要用 `orb -m xiaoju-linux …` 直接启动应用：OrbStack 会把 Mac 的代理（`HTTP_PROXY`）带进去，请求走代理后连不上本机的服务端（502）。从远程桌面里启动就没有这个问题。
- 远程桌面不传声音，在这里听不到落子声。机器里没有钥匙串，登录凭证存在应用数据目录的文件里，正好用来测这条路。

#### 换一种语言

界面语言默认跟随系统，模拟器跟随模拟器自己的系统语言；在应用的系统设置里选了语言后，用选的那一种。三个 `dev` 命令都可以加 `LOCALE=<语言>`，只在这一次运行里换语言，可取 `zh-Hans`、`en`、`zh-Hant`。它优先于系统设置里选的语言，这一次运行里在系统设置中的选择也不会保存。

`LOCALE` 做的事是把环境变量 `MYGO_LOCALE` 交给应用。直接写环境变量也可以，但各平台写法不同，所以推荐用 `LOCALE`：

| 平台 | 等价的环境变量写法 |
|---|---|
| macOS | `MYGO_LOCALE=zh-Hans make dev` |
| iOS 模拟器 | `SIMCTL_CHILD_MYGO_LOCALE=zh-Hans make dev-ios`。终端里的变量传不进模拟器，要加 `SIMCTL_CHILD_` 前缀；只写 `MYGO_LOCALE=…` 不起作用 |
| Android 模拟器 | 没有环境变量的写法，用 `LOCALE` |

#### 换一个服务端

三个 `dev` 命令都可以用 `SERVER=<地址>` 换服务端，例如 `make dev SERVER=ws://192.168.1.20:8080/ws`。

### 4. 改代码

三个 `dev` 命令都带热重载：保存后会重新构建并重启应用。提交前运行：

```bash
make check        # gofmt、go vet、MyGo 的界面写法检查和三种语言文案的检查
make test         # go test ./...
```

核心和人机引擎的测试自带替身服务端和替身时钟，不需要启动 `xiaoju`。写界面代码前先读 `docs/mygo-usage.md`。

### 5. 收尾

两个终端各按 Ctrl-C。数据库在 `xiaoju` 仓库里用 `make down` 停掉，数据保留。

### 打包

产物在 `build/`。服务端地址在打包时写进包里，发布后不能改。

**正式包**用 `make release`，地址固定为 `Makefile` 里的 `PRODUCTION`（`wss://api.xiaoj.space/ws`）。必须给 `VERSION`，不能给 `SERVER`：

```bash
make release VERSION=1.0.0           # 五个平台
make release-macos VERSION=1.0.0     # 单个平台，另有 release-windows、release-linux、release-android、release-ios
```

`mygo.json` 没有配置安卓的密钥库（`android.keystore`），所以在开发者的机器上 `make release` 和 `make release-android` 会报错，免得把调试签名的包当成正式包；在本机请逐个平台出包。

**正式发布由 GitHub Actions 完成**（`.github/workflows/release.yml`）。推送标签 `vX.Y.Z` 后，它打出这个版本的 macOS 磁盘映像（Intel 和 Apple 芯片合一）、Windows 安装包（x64 和 ARM64）、Linux 包和安卓包（只含 ARM64 的 `.apk`、含所有处理器的 `.apk`），上传到同名的草稿发布，由人检查后再发布。只有 Google Play 才收的 `.aab` 不在其中：在 Actions 里从这个标签手动运行该工作流（Release，Run workflow，选择标签），它只打出这一个文件，随那次运行保留 30 天。文件按 `xiaoju-<版本>-<系统>-<处理器>` 命名，如 `xiaoju-1.0.0-android-arm64.apk`；`.deb` 和 `.rpm` 保留各自格式规定的名字。版本号取自标签，发布时不改 `mygo.json`。安卓包用正式密钥签名；密钥保存在仓库的 `release` 环境里，只在那一次构建中加入。macOS 应用暂时用自己生成的证书签名（同样保存在那里），等拿到 Apple 的 Developer ID 再换：在别的 Mac 上第一次打开会被系统拦下，用户到「系统设置 → 隐私与安全性」里点「仍要打开」放行。iOS 暂时不由它构建。它需要的密钥和变量列在工作流文件的开头。

**连别的服务端的包**用 `make build-*`，必须用 `SERVER` 给出地址，没有默认值；`VERSION` 可选，不给则用 `mygo.json` 里的版本：

```bash
make build-macos   SERVER=wss://<域名>/ws VERSION=1.0.0   # .app 和 .dmg
make build-windows SERVER=wss://<域名>/ws                 # .exe，x64 和 ARM
make build-linux   SERVER=wss://<域名>/ws                 # x86-64 和 ARM 的 .deb、.rpm、.tar.gz
make build-android SERVER=wss://<域名>/ws                 # .apk 和 .aab，含所有处理器
make build-android-arm64 SERVER=wss://<域名>/ws           # 同上，只含 ARM64，大小约三分之一
make build-ios     SERVER=wss://<域名>/ws                 # .ipa
make build-all     SERVER=wss://<域名>/ws                 # 以上五个
make clean                                                # 删除 build/ 和 .mygo/
```

五个平台的包都在 Mac 上出，Windows 和 Linux 的包是交叉编译的，Windows、Linux 机器只用来安装和测试。各平台还需要：

| 平台 | 还需要什么 |
|---|---|
| macOS | 给别的 Mac 用要有 Developer ID 证书；没有则是临时签名，只能本机运行 |
| Windows | 安装包要先装 NSIS（`brew install makensis`）；没装时只出 `.exe` |
| Linux | 不需要别的；装包的机器要有 GTK 4.14 及以上（Ubuntu 24.04、Debian 13、Fedora 40 起），包里只依赖 GTK。没有系统钥匙串（Secret Service）时，登录凭证存在应用数据目录的普通文件里 |
| Android | 没有配置密钥库时用调试密钥签名，只能自己安装测试 |
| iOS | 要有开发者团队的发布证书和描述文件，否则构建失败 |

### 其他命令

```bash
go test ./core/ -run TestOnline          # 只跑联机对局的用例
go generate ./view/theme                 # tokens.json 改动后重新生成 tokens_gen.go
go tool mygo generate                    # locales/*.json 改动后重新生成 catalog_gen.go
go tool mygo i18n check                  # 检查三种语言的文案是否对应
go run scripts/sync_api.go -ref <提交>   # 从 xiaoju 复制 spec/ 并更新 scripts/api.sum
go run scripts/font_subset.go            # 文案改动后重新生成 assets/fonts 里的字体子集
```

`spec/` 由 `sync_api.go` 写入，不手工修改；它与 `scripts/api.sum` 不一致时 `go test ./scripts/` 会失败。

## 状态

已有设计数值（`view/theme`，由 `tokens.json` 生成）、平台接口和真实平台适配（`platform`、`platform/native`）、客户端核心（`core/`：账号、设置、模式信息、匹配、好友房、本地对局、联机对局（象棋与揭棋）、记录、聊天、Wi-Fi 对战的房间和裁判）、人机引擎（`engine`）、程序入口（`main.go`、`mygo.json`），以及界面的第一部分：核心与界面的连接（`view`）、公用组件和棋盘（`view/component`）、两套皮肤的外观（`view/skin`）、三种语言的文案（`locales`）、图片和字体（`assets`），和启动、引导、登录、昵称头像、首页（含账户菜单）、个人资料、账号绑定、系统设置、人机对局设置、人机对局、象棋、揭棋、模式与匹配、联机对局、好友对战、附近的房间、加入 Wi-Fi 房间、好友房间、聊天与玩家名片、自由摆棋与模拟棋局、沙盘、对局记录与回放、我的棋谱这几个页面（`view/page`），段位徽章和摆棋棋盘（`view/component`），以及落子音效和棋子语音（`view`）。

## 许可

代码以 [MIT 许可](LICENSE) 发布。

`assets/` 下的图片、音效和语音（logo、背景、头像、图标、落子声、棋子语音）不在 MIT 许可之内，保留所有权利；「小J对弈」的名称和标志同样如此。`assets/fonts/` 里的字体各按自己的 SIL Open Font License 发布，许可文本在同一目录。详见 [assets/LICENSE.md](assets/LICENSE.md)。
