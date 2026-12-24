# 小J对弈 · 状态码

**状态**　2026-12-12 定稿（标「待定」的清单除外）。

本文件汇总联机协议（`ws.md`）和 HTTP 接口（`openapi.yaml`，清单见 `docs/api.md` 第 3 节）用到的全部代码。服务端只返回代码和参数，给用户看的文字由客户端按界面语言生成。新增代码时先改本文件。

## 1. 错误代码

| 代码 | 出现在 | 情形 |
|---|---|---|
| `bad-message` | 联机 | 消息不是合法的 JSON、`type` 不认识、缺必填字段或类型不对；握手之前发了别的消息 |
| `unsupported-version` | 联机 | 协议版本不支持 |
| `client-too-old` | 联机、HTTP | 客户端版本低于该平台的最低要求 |
| `unauthorized` | 联机、HTTP | 没有令牌、令牌无效或已过期 |
| `unavailable` | 联机、HTTP | 服务端维护或过载 |
| `registered-only` | 联机、HTTP | 游客做了只有正式账号能做的事（测评、棋谱、改资料等） |
| `already-queued` | 联机 | 已在排队 |
| `already-in-room` | 联机 | 已在好友房里 |
| `already-in-game` | 联机 | 有进行中的对局 |
| `not-queued` | 联机 | 没有在排队时取消匹配 |
| `room-not-found` | 联机 | 房间号不存在或房间已解散 |
| `room-full` | 联机 | 房间已有两人 |
| `not-in-room` | 联机 | 不在房间里 |
| `not-host` | 联机 | 只有房主可以做的操作 |
| `not-guest` | 联机 | 只有受邀棋手可以做的操作 |
| `not-ready` | 联机 | 受邀棋手未入座、未准备或不在线时开始 |
| `room-playing` | 联机 | 对局中不能做的房间操作 |
| `bad-settings` | 联机 | 房间设置不合法 |
| `not-in-game` | 联机 | 没有进行中的对局 |
| `not-your-turn` | 联机 | 没有轮到 |
| `stale-seq` | 联机 | 走子带的步数与服务端不一致 |
| `illegal-move` | 联机 | 着法不合法 |
| `perpetual-check` | 联机 | 这一步构成长将，须换一步 |
| `game-over` | 联机 | 对局已结束 |
| `ask-pending` | 联机 | 已有等待回应的请求 |
| `no-asks-left` | 联机 | 求和或悔棋的次数已用完 |
| `takeback-disabled` | 联机 | 本局不开放悔棋 |
| `nothing-to-take-back` | 联机 | 发起方还没有走过棋 |
| `no-pending-ask` | 联机 | 没有可以撤回或回应的请求 |
| `chat-not-allowed` | 联机 | 本局不允许这种聊天消息 |
| `chat-blocked` | 联机 | 文字被内容过滤拦下 |
| `chat-too-long` | 联机 | 文字超过 50 个字符 |
| `chat-too-fast` | 联机 | 发送过快 |
| `bad-code` | 联机 | 表情或快捷语的代码不存在 |
| `bad-request` | HTTP | 请求格式不对、缺字段、带未知字段 |
| `not-found` | HTTP | 资源不存在或不属于自己 |
| `rate-limited` | 联机、HTTP | 请求过于频繁 |
| `sms-too-fast` | HTTP | 验证码发送过于频繁 |
| `invalid-code` | HTTP | 验证码错误或已过期 |
| `login-failed` | HTTP | 一键登录、微信或 QQ 的凭证无效 |
| `provider-unavailable` | HTTP | 号码认证、短信、微信或 QQ 的服务暂不可用 |
| `name-invalid` | HTTP | 昵称长度或字符不合要求 |
| `name-blocked` | HTTP | 昵称未通过内容过滤 |
| `binding-taken` | HTTP | 该登录方式已属于另一个账号 |
| `last-binding` | HTTP | 只剩一种登录方式，不能解绑 |
| `record-invalid` | HTTP | 棋谱的走法走不通 |
| `record-quota-full` | HTTP | 棋谱数量已到额度 |
| `internal` | HTTP | 服务端内部错误 |

HTTP 接口里各代码对应的 HTTP 状态码见 `docs/api.md` 第 3.8 节。

## 2. 对局结束原因

| 代码 | 含义 | 结果 |
|---|---|---|
| `checkmate` | 将死 | 被将死的一方负 |
| `stalemate` | 困毙 | 无子可动的一方负 |
| `perpetual-check` | 所有着法都因长将被禁 | 走子方负 |
| `resign` | 认输 | 认输方负 |
| `quit` | 主动退出 | 退出方负 |
| `timeout` | 超时 | 超时方负 |
| `abandoned` | 断线满 60 秒 | 断线方负；双方同时到时为和（例如服务重启前双方都在线、重启后都没连回） |
| `repetition` | 同一局面第 5 次出现 | 和 |
| `no-capture-limit` | 连续 60 回合无吃子 | 和 |
| `step-limit` | 全局满 400 步 | 和 |
| `insufficient-material` | 子力不足 | 和 |
| `draw-agreed` | 双方同意和棋 | 和 |
| `aborted` | 服务端出错，对局中止 | 和，任何模式都不计分、不计战绩 |

`perpetual-check` 既是错误代码（这一步被禁），也是结束原因（所有着法都被禁）。

## 3. 对局请求的结局

| 代码 | 含义 |
|---|---|
| `accepted` | 对方同意 |
| `declined` | 对方拒绝 |
| `expired` | 15 秒内未回应 |
| `withdrawn` | 发起方撤回 |
| `moved` | 有一方走了棋 |
| `ended` | 对局在等待期间结束 |

## 4. 联机连接的关闭码

| 码 | 含义 | 客户端的处理 |
|---|---|---|
| 4001 | 空闲超时 | 重连 |
| 4002 | 同一账号在别处连接 | 不重连，提示已在其他设备登录 |
| 4003 | 令牌无效或已过期 | 回到登录 |
| 4004 | 服务端暂不可用 | 稍后重连 |
| 4005 | 客户端版本过旧 | 不重连，提示升级 |

## 5. 取值固定的字段

| 字段 | 取值 |
|---|---|
| 棋类 `game` | `xiangqi`、`jieqi` |
| 模式 `mode` | `rated`、`free`、`friend` |
| 一方 `side` | `red`、`black` |
| 平台 `platform` | `android`、`ios`、`windows`、`macos`、`linux` |
| 聊天种类 `kind` | `text`、`emoji`、`quick` |
| 请求种类 `kind` | `draw`、`takeback` |
| 房间阶段 `phase` | `waiting`、`playing` |
| 登录方式 | `phone`、`wechat`、`qq` |
| 验证码用途 `purpose` | `login`、`bind` |
| 棋谱来源 `source` | `rated`、`free`、`friend`、`computer`、`simulation` |

## 6. 预设头像

| 代码 | 头像 |
|---|---|
| `m` | 男 |
| `f` | 女 |

图片随客户端内置，服务端只保存代码。

## 7. 内容清单

清单由产品文档第 19 节确定（2026-12-18）。服务端只认下列代码：聊天的代码不在清单里回 `bad-code`，举报理由不在清单里回 `bad-request`。文字由客户端按界面语言显示。

### 7.1 快捷语

聊天 `quick` 的 `code`。

| 代码 | 快捷语 |
|---|---|
| `hello` | 你好，请多指教 |
| `good-move` | 好棋！ |
| `wait` | 请稍等 |
| `rematch` | 再来一局？ |
| `thanks` | 谢谢，学到了 |
| `misclick` | 不好意思，手滑了 |

### 7.2 表情

聊天 `emoji` 的 `code`。首版的 8 个表情已定，但图还没画好；画好之前清单为空，客户端不提供表情。服务端先查本局是否允许表情：匹配局（测评、自由场）发表情回 `chat-not-allowed`，好友局发任何表情代码都回 `bad-code`。

### 7.3 举报理由

`POST /v1/reports` 的 `reason`。

| 代码 | 理由 |
|---|---|
| `cheating` | 作弊 |
| `abuse` | 辱骂 |
| `stalling` | 故意拖延 |

## 8. 段位分数线

每一级从多少公开分开始（产品文档第 10.2 节）。等级由服务端算出并下发；客户端只用这张表画本级进度和「距下一级」。两种棋各有一列，目前相同。

| 等级 | 象棋 | 揭棋 |
|---|---|---|
| 1 | 0 | 0 |
| 2 | 34 | 34 |
| 3 | 67 | 67 |
| 4 | 100 | 100 |
| 5 | 167 | 167 |
| 6 | 234 | 234 |
| 7 | 300 | 300 |
| 8 | 400 | 400 |
| 9 | 500 | 500 |
| 10 | 600 | 600 |
| 11 | 734 | 734 |
| 12 | 867 | 867 |
| 13 | 1000 | 1000 |
| 14 | 1334 | 1334 |
| 15 | 1667 | 1667 |
| 16 | 2000 | 2000 |
| 17 | 2600 | 2600 |
| 18 | 3200 | 3200 |
