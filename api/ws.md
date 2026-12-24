# 小J对弈 · 联机协议

**协议版本**　1  
**状态**　2026-12-12 定稿。

本文件是联机协议的定义，归本仓库所有。总的约定见 `docs/api.md`。客户端仓库复制本目录使用，不手工修改。

## 1. 通用约定

### 1.1 连接

- 地址：`wss://<服务器>/ws`，与 HTTP 接口同一个主机。
- 每条消息是一个 UTF-8 的 JSON 对象，用 `type` 字段区分。
- 令牌不放在地址里，放在第一条消息 `hello` 里。
- 一个账号同一时间只有一条连接。同一账号的新连接握手成功后，旧连接被服务端关闭（关闭码 4002）。

### 1.2 请求、回应和推送

| 种类 | 方向 | 标记 |
|---|---|---|
| 请求 | 客户端 → 服务端 | 带 `id`：客户端生成的字符串，在一条连接内不重复 |
| 回应 | 服务端 → 客户端 | 带 `re`：对应请求的 `id`。每个请求恰好有一个回应，成功时是该请求约定的消息，失败时是 `error` |
| 推送 | 服务端 → 客户端 | 不带 `re`。由对手的操作、计时或服务端的事件引起 |

### 1.3 错误

```json
{ "type": "error", "re": "c7", "code": "not-your-turn", "params": {}, "message": "not your turn" }
```

| 字段 | 说明 |
|---|---|
| `code` | 状态码，客户端据此处理和显示文字。清单见 `codes.md` |
| `params` | 生成提示文字所需的参数，没有时为空对象 |
| `message` | 英文说明，只用于日志，不显示给用户 |

客户端收到不认识的 `type` 或字段时忽略。服务端收到不认识的 `type`、缺少必填字段或类型不对的消息时回 `bad-message`。

### 1.4 时间和时长

时间点是毫秒时间戳（UTC），字段名以 `At` 结尾。时长以毫秒计，字段名以 `Ms` 结尾。

## 2. 会话

### 2.1 握手

连接建立后，客户端的第一条消息必须是 `hello`。在收到 `hello-ok` 之前发其他消息，回 `bad-message`。连接建立后 10 秒内没有完成握手，服务端关闭连接（4001）。

```json
{ "type": "hello", "id": "c1", "v": 1, "token": "…",
  "app": { "platform": "android", "version": "1.0.0" },
  "core": "v0.1.0" }
```

| 字段 | 必填 | 说明 |
|---|---|---|
| `v` | 是 | 协议版本号 |
| `token` | 是 | 登录后得到的会话令牌。游客也有令牌 |
| `app.platform` | 是 | `android`、`ios`、`windows`、`macos`、`linux` |
| `app.version` | 是 | 客户端版本号，`主.次.修订`。测试包可以带后缀，如 `0.1.0-test`，服务端忽略后缀 |
| `core` | 是 | 客户端引用的 `xiaoju-core` 版本号 |

```json
{ "type": "hello-ok", "re": "c1", "v": 1, "now": 1797000000000,
  "account": { "id": "a_83f2", "kind": "registered" },
  "resume": "game" }
```

| 字段 | 说明 |
|---|---|
| `now` | 服务端当前时间，客户端用它校正本机时钟与服务端的差 |
| `account.kind` | `registered`（正式账号）或 `guest`（游客） |
| `resume` | 该账号当前所处的状态：`none`、`queue`（排队中）、`room`（在好友房里）、`game`（有进行中的对局，或有一局在掉线期间结束、结果还没有送达，见 8.3）。不是 `none` 时，服务端紧接着推送对应的状态消息（排队状态、房间状态或对局快照），客户端据此回到原来的页面 |

检查的顺序和失败时的状态码：

| 顺序 | 检查 | 失败 | 之后 |
|---|---|---|---|
| 1 | 协议版本 | `unsupported-version` | 连接保持，客户端提示升级 |
| 2 | 客户端版本不低于该平台的最低要求 | `client-too-old` | 服务端关闭连接（4005），客户端提示升级，不再重连 |
| 3 | 令牌 | `unauthorized` | 服务端关闭连接（4003），客户端回到登录 |

`core` 与服务端的不一致时不拒绝，以服务端的判定为准。

### 2.2 心跳

```json
{ "type": "ping", "id": "c2" }
{ "type": "pong", "re": "c2", "now": 1797000020000 }
```

客户端每 20 秒发一次 `ping`。服务端 60 秒收不到任何消息就关闭连接（4001）。

### 2.3 关闭码

| 码 | 含义 | 客户端的处理 |
|---|---|---|
| 4001 | 空闲超时 | 重连 |
| 4002 | 同一账号在别处连接 | 不重连，提示已在其他设备登录 |
| 4003 | 令牌无效或已过期 | 回到登录 |
| 4004 | 服务端暂不可用（维护、过载） | 稍后重连 |
| 4005 | 客户端版本过旧 | 不重连，提示升级 |

其他情况下的断开（网络中断等），客户端自动重连：重新连接、重新握手，按 `resume` 回到原来的状态。

## 3. 匹配

### 3.1 开始匹配

```json
{ "type": "match", "id": "c3", "game": "xiangqi", "mode": "rated" }
{ "type": "queued", "re": "c3", "game": "xiangqi", "mode": "rated", "since": 1797000030000 }
```

| 字段 | 说明 |
|---|---|
| `game` | `xiangqi`（象棋）或 `jieqi`（揭棋） |
| `mode` | `rated`（测评）或 `free`（自由场） |

- 局时、步时由服务端按 `game` 和 `mode` 决定，客户端不传。
- 四个队列（两种棋 × 两种模式）互不相通。
- 在线时排队没有服务端的超时。等待较久时给出什么提示由客户端决定。
- 掉线期间保留位置，但不参与配对。掉线满 60 秒移出队列，之后重连，握手的 `resume` 为 `none`。
- 重连后 `resume` 为 `queue` 时，服务端推送一条不带 `re` 的 `queued`。

失败的状态码：

| 状态码 | 情形 |
|---|---|
| `registered-only` | 游客请求测评 |
| `already-queued` | 已在排队 |
| `already-in-room` | 在好友房里 |
| `already-in-game` | 有进行中的对局 |

### 3.2 取消匹配

```json
{ "type": "cancel-match", "id": "c4" }
{ "type": "match-cancelled", "re": "c4" }
```

取消和配对在服务端按先后顺序处理，二者只有一个生效：

- 取消先到：回 `match-cancelled`，此后不会再被分配到对局。
- 配对先到：回 `already-in-game`，对局照常开始。客户端此时应进入对局，不应停留在取消后的页面。

没有在排队时取消，回 `not-queued`。

### 3.3 匹配成功

配对成功后，服务端向双方各推送一条 `game-start`（定义见对局一节），其中有对局编号、双方信息、执子方、计时设置和开局局面。没有单独的「匹配成功」消息。

执子方由服务端随机决定。

## 4. 好友房

### 4.1 房间

房间号是 7 位数字。房间在一局结束后仍然存在，双方回到房间重新准备，直到房主解散或双方都离开。

房间的状态用 `Room` 表示，建房、加入的回应和所有房间变化的推送都带完整的 `Room`：

```json
{ "type": "room", "room": {
    "code": "4827105", "phase": "waiting",
    "settings": { "game": "xiangqi", "hostSide": "random",
                  "baseMs": 600000, "moveLimitMs": 60000, "handicap": ["b0", "h0"] },
    "host":  { "player": { /* Player，见 5.1 */ }, "online": true },
    "guest": { "player": { /* Player */ }, "online": true, "ready": false } } }
```

| 字段 | 说明 |
|---|---|
| `phase` | `waiting`（等候和准备）或 `playing`（对局中） |
| `settings.game` | `xiangqi` 或 `jieqi` |
| `settings.hostSide` | 房主执 `red`、`black` 或 `random`（开局时由服务端随机） |
| `settings.baseMs` | 局时 |
| `settings.moveLimitMs` | 步时，0 表示不限 |
| `settings.handicap` | 房主让出的棋子，只有象棋房可以不为空。按房主执红时的标准开局写格子（第 0–4 行）；房主执黑时服务端把棋盘转 180 度换算到黑方一侧，`a0` 对应 `i9`：同一个格子始终是房主自己左手起的同一枚棋子。不能包含帅的格子 `e0` |
| `guest` | 没有人入座时为 `null` |

### 4.2 消息

| 请求 | 谁可以发 | 字段 | 成功时 | 说明 |
|---|---|---|---|---|
| `create-room` | 任何人 | `settings` | 回应 `room` | 分配房间号，房主入座 |
| `join-room` | 任何人 | `code` | 回应 `room`，房主收到推送 `room` | 入座，初始为未准备 |
| `ready` | 受邀棋手 | `ready`：真或假 | 双方收到 `room` | 准备或取消准备 |
| `update-room` | 房主 | `settings` | 双方收到 `room` | 只能在 `waiting` 时改。改后受邀棋手的准备状态清除，须重新准备 |
| `start-room` | 房主 | 无 | 双方收到 `game-start`（见 5.2） | 受邀棋手已准备才能开始 |
| `leave-room` | 受邀棋手 | 无 | 回应 `room-left`，房主收到 `room`（`guest` 为 `null`） | 只能在 `waiting` 时离开；对局中要离开先用 `quit`（见 5.5） |
| `close-room` | 房主 | 无 | 回应 `room-closed`，受邀棋手收到推送 `room-closed` | 解散房间，房间号失效。只能在 `waiting` 时解散 |

发起请求的一方收到的那一条带 `re`，另一方收到的不带。

一局结束后，房间回到 `waiting`，受邀棋手的准备状态清除。「再来一局」就是回到房间重新准备，没有单独的消息。

失败的状态码：

| 状态码 | 情形 |
|---|---|
| `room-not-found` | 房间号不存在或房间已解散 |
| `room-full` | 房间已有两人 |
| `not-in-room` | 不在房间里 |
| `not-host` | 只有房主可以做的操作 |
| `not-guest` | 只有受邀棋手可以做的操作 |
| `not-ready` | 受邀棋手未入座或未准备时开始 |
| `room-playing` | 对局中不能做的操作 |
| `bad-settings` | 设置不合法：揭棋房带让子、让子包含帅、局时或步时不在可选范围内 |
| `already-queued`、`already-in-room`、`already-in-game` | 已在排队、已在别的房间、有进行中的对局 |

### 4.3 掉线和清理

- 在 `waiting` 时掉线：席位保留，`online` 变为假并推送 `room`。重连后握手的 `resume` 为 `room`，服务端推送 `room`。
- 受邀棋手掉线满 60 秒，移出房间。房主掉线满 60 秒，房间解散。
- 房间在 `waiting` 状态连续 30 分钟没有任何操作，解散。

## 5. 对局

### 5.1 共用的类型

**`Player`**：一位棋手的公开信息。

```json
{ "id": "a_83f2", "name": "松风", "avatar": "…", "guest": false, "level": 7 }
```

| 字段 | 说明 |
|---|---|
| `avatar` | 头像的地址；没有时为 `null` |
| `guest` | 是否游客 |
| `level` | 该棋手在本局这种棋上的等级，1–18；未定级或游客为 `null` |

**`Clock`**：计时在消息生成那一刻的状态。

```json
{ "redMs": 598000, "blackMs": 600000, "redByoyomi": false, "blackByoyomi": false,
  "active": "black", "deadlineAt": 1797000090000, "flagged": null }
```

| 字段 | 说明 |
|---|---|
| `redMs`、`blackMs` | 双方显示的剩余时间 |
| `redByoyomi`、`blackByoyomi` | 是否已进入读秒 |
| `active` | 正在计时的一方；开局前和结束后为 `null` |
| `deadlineAt` | 正在计时的一方超时判负的时刻。客户端用它和握手时得到的时间差在本机倒计时。没有在计时时（`active` 为 `null`）为 `null` |
| `flagged` | 超时的一方；没有为 `null` |

**`Step`**：一步棋。

```json
{ "ply": 1, "move": "h2e2", "side": "red", "captured": null, "check": false,
  "revealed": null, "clock": { /* Clock */ } }
```

| 字段 | 说明 |
|---|---|
| `ply` | 第几步，从 1 开始 |
| `captured` | 被吃的棋子的字母；没有吃子为 `null` |
| `check` | 这一步是否将军 |
| `revealed` | 只有揭棋有。这一步翻开的棋子的字母；走的是明子时为 `null` |

揭棋里被吃的是暗子时：发给吃子方的 `captured` 是它的真实身份；发给另一方的是 `X`（红方的暗子）或 `x`（黑方的暗子）。

**`Game`**：一局棋的完整快照，按接收者生成。

| 字段 | 说明 |
|---|---|
| `gameId` | 对局编号 |
| `game` | `xiangqi` 或 `jieqi` |
| `mode` | `rated`、`free` 或 `friend` |
| `roomCode` | 好友局的房间号；其他为 `null` |
| `you` | 接收者执 `red` 或 `black` |
| `players` | `{ "red": Player, "black": Player }` |
| `online` | `{ "red": 真或假, "black": 真或假 }` |
| `control` | 计时设置：`baseMs`、`moveLimitMs`、`byoyomiMs`、`incrementMs`，不用的为 0 |
| `startFen` | 开局局面（让子局不是标准开局；揭棋是全暗子的遮盖局面） |
| `seq` | 已走的步数 |
| `fen` | 当前局面。揭棋是接收者能看到的遮盖局面 |
| `steps` | 从开局到现在的全部 `Step` |
| `clock` | `Clock` |
| `requests` | 对局请求的状态：双方各自剩余的求和、悔棋次数，以及正在等待回应的请求（见第 6 节） |
| `chatMuted` | 接收者是否已屏蔽对手本局的聊天（见第 7 节） |
| `status` | `{ "over": 假, "winner": null, "reason": null }` |
| `digest` | 校验值，见 5.4 |
| `deal` | 只有揭棋有。对局中是 `{ "commitment": "…", "start": null, "salt": null }`，结束后补全 |

### 5.2 开局与恢复

| 消息 | 何时 | 内容 |
|---|---|---|
| `game-start` | 匹配成功，或房主开始 | `{ "type": "game-start", "game": Game }`，双方各收到一条推送 |
| `game` | 重连后握手的 `resume` 为 `game`；或客户端请求 `get-game` | `{ "type": "game", "game": Game }` |

红方先走。让子局也是红方先走。计时从 `game-start` 发出时开始。

### 5.3 走子

```json
{ "type": "move", "id": "c9", "seq": 0, "move": "h2e2" }
{ "type": "move", "re": "c9", "seq": 1, "step": { /* Step */ },
  "fen": "…", "clock": { /* Clock */ }, "digest": "…" }
```

- 请求里的 `seq` 是客户端已知的步数，必须等于服务端的当前步数。
- 走子成功后，双方各收到一条 `move`：走子方的带 `re`，对方的不带。`seq` 是走完后的步数。
- 这一步使对局结束时，`move` 之后紧跟一条 `game-end`（见第 8 节）。

失败的状态码：

| 状态码 | 情形 |
|---|---|
| `not-in-game` | 没有进行中的对局 |
| `not-your-turn` | 没有轮到 |
| `stale-seq` | `seq` 与服务端不一致。客户端应先同步（见 5.4） |
| `illegal-move` | 着法不合法 |
| `perpetual-check` | 这一步构成长将，须换一步 |
| `game-over` | 对局已结束 |

### 5.4 校验与同步

`digest` 是下面这个字符串的 SHA-256 的前 32 个十六进制字符：

```
gameId|seq|fen|over|winner|reason
```

其中 `fen` 是接收者看到的局面，`over` 写 `true` 或 `false`，`winner` 和 `reason` 为空时写空字符串。

客户端每收到一条 `move`，用自己走到的局面算一遍，与 `digest` 比较。不一致时：

| 步骤 | 请求 | 回应 |
|---|---|---|
| 1 | `{ "type": "sync", "id": "…", "fromSeq": 12 }` | `{ "type": "steps", "re": "…", "fromSeq": 12, "seq": 15, "steps": [ … ], "fen": "…", "clock": Clock, "digest": "…" }`，给出第 12 步之后的各步 |
| 2 | 仍不一致，或 `fromSeq` 比服务端的步数多而回 `bad-message`：`{ "type": "get-game", "id": "…" }` | `{ "type": "game", "re": "…", "game": Game }` |

### 5.5 认输和退出

| 请求 | 结果 |
|---|---|
| `resign` | 认输。双方收到 `game-end`，原因 `resign` |
| `quit` | 主动退出。按认输计算，双方收到 `game-end`，原因 `quit`。好友局里，退出的如果是受邀棋手，同时离开房间；如果是房主，房间保留 |

两者的输赢和计分相同，原因分开是为了让对方看到的提示不同。

### 5.6 在线状态和断线

对手掉线或重连时，服务端推送：

```json
{ "type": "presence", "side": "black", "online": false, "forfeitAt": 1797000150000 }
```

| 字段 | 说明 |
|---|---|
| `forfeitAt` | 掉线的一方被判负的时刻（掉线时刻加 60 秒）；在线时为 `null` |

- 掉线期间计时照走。超时先到，按超时判负；满 60 秒先到，按断线判负（原因 `abandoned`）。双方同时满 60 秒（例如服务重启前双方都在线、重启后都没连回）为和，原因也是 `abandoned`。
- 每次掉线重新计 60 秒。
- 掉线的一方重连后，握手的 `resume` 为 `game`，服务端推送 `game`，对方收到 `presence`（`online` 为真）。

### 5.7 超时

服务端是计时的唯一依据。一方超时，服务端向双方推送 `game-end`，原因 `timeout`。客户端本机的倒计时只用于显示，走到 0 时不自行判定。

## 6. 对局请求

### 6.1 规则

| 项目 | 约定 |
|---|---|
| 种类 | `draw`（求和）、`takeback`（悔棋） |
| 次数 | 每位棋手每局各 3 次。发出即计一次，撤回、被拒绝、超时都不退还 |
| 同时 | 一局里同一时间只有一个等待回应的请求，不分哪一方发起 |
| 时限 | 发出后 15 秒内对方未回应，视为拒绝 |
| 走子 | 请求等待回应期间，任何一方走了一步，请求随即关闭 |
| 计时 | 请求期间计时照走 |
| 悔棋的范围 | 只有象棋有。哪些模式开放由服务端按场规决定（待定），不开放时回 `takeback-disabled` |

### 6.2 消息

| 请求 | 谁 | 字段 | 结果 |
|---|---|---|---|
| `ask` | 任一方 | `kind` | 双方收到 `asked` |
| `withdraw-ask` | 发起方 | 无 | 双方收到 `ask-closed`，`outcome` 为 `withdrawn` |
| `answer` | 接收方 | `accept`：真或假 | 双方收到 `ask-closed`，`outcome` 为 `accepted` 或 `declined` |

```json
{ "type": "asked", "kind": "draw", "from": "red", "expiresAt": 1797000215000,
  "left": { "red": { "draw": 2, "takeback": 3 }, "black": { "draw": 3, "takeback": 3 } } }
{ "type": "ask-closed", "kind": "draw", "from": "red", "outcome": "declined" }
```

`outcome` 的取值：

| 值 | 含义 |
|---|---|
| `accepted` | 对方同意 |
| `declined` | 对方拒绝 |
| `expired` | 15 秒内未回应 |
| `withdrawn` | 发起方撤回 |
| `moved` | 有一方走了棋 |
| `ended` | 对局在等待期间结束 |

发起请求或回应的一方收到的那一条带 `re`。

`Game` 快照里的 `requests` 字段：

```json
{ "left": { "red": { "draw": 2, "takeback": 3 }, "black": { "draw": 3, "takeback": 3 } },
  "pending": { "kind": "draw", "from": "red", "expiresAt": 1797000215000 } }
```

没有等待回应的请求时 `pending` 为 `null`。

### 6.3 同意之后

**求和**：`ask-closed` 之后紧跟 `game-end`，和棋，原因 `draw-agreed`。

**悔棋**：`ask-closed` 之后，双方收到：

```json
{ "type": "takeback", "seq": 14, "removed": 2, "fen": "…", "clock": { /* Clock */ }, "digest": "…" }
```

- 悔的是发起方自己的上一步。对方还没有应着时撤回 1 步；对方已经应着时，连同对方的应着一起撤回，共 2 步。撤回后轮到发起方走。
- `seq` 是撤回后的步数，`removed` 是撤回的步数。客户端从自己的着法列表末尾去掉这几步。
- 用掉的时间不退还。`clock` 给出撤回后轮到谁计时。

### 6.4 失败的状态码

| 状态码 | 情形 |
|---|---|
| `ask-pending` | 已有等待回应的请求 |
| `no-asks-left` | 这种请求的次数已用完 |
| `takeback-disabled` | 本局不开放悔棋（揭棋，或场规不允许） |
| `nothing-to-take-back` | 发起方还没有走过棋 |
| `no-pending-ask` | 撤回或回应时没有等待回应的请求，或请求不是自己可以操作的 |
| `not-in-game`、`game-over` | 同第 5 节 |

## 7. 聊天

### 7.1 范围

| 对局类型 | 可以发 |
|---|---|
| 好友局 | 文字、表情、快捷语 |
| 测评、自由场 | 只有快捷语 |

聊天只在对局进行中和结算后仍在同一房间或同一局的页面里可用。

### 7.2 消息

```json
{ "type": "chat", "id": "c21", "kind": "quick", "code": "good-move" }
{ "type": "chat", "id": "c23", "kind": "text", "text": "这步好险！" }
```

| 字段 | 说明 |
|---|---|
| `kind` | `text`、`emoji`、`quick` |
| `code` | 表情或快捷语的代码。服务端只传代码，文字和图由接收方的客户端按自己的界面语言显示 |
| `text` | 文字，最多 50 个字符 |

发送成功后，双方各收到一条：

```json
{ "type": "chat", "re": "c23", "from": "red", "kind": "text", "text": "这步好险！", "at": 1797000220000 }
```

发送方的带 `re`，对方的不带。

表情和快捷语的代码清单见 `codes.md` 第 7 节。表情的清单在图画好之前为空，所以目前没有能发出去的表情。

服务端先查本局是否允许这种消息，再查代码：匹配局发表情回 `chat-not-allowed`，好友局发不在清单里的表情或快捷语回 `bad-code`。

### 7.3 过滤、屏蔽、举报

- **过滤**：文字先经过内容安全过滤，命中时不转发，回 `chat-blocked`。
- **频率**：每位棋手每秒最多 1 条，超出回 `chat-too-fast`。
- **屏蔽**：`{ "type": "mute-chat", "id": "…", "on": true }`，回应 `{ "type": "chat-muted", "re": "…", "on": true }`。屏蔽后，服务端不再把对手本局的聊天转发给屏蔽方；对手不会得到通知。屏蔽只对本局有效。`Game` 快照里用 `chatMuted` 给出当前是否已屏蔽。
- **举报**：走 HTTP 接口，不在联机协议里。
- **不补发**：重连后不补发断线期间和之前的聊天消息。

失败的状态码：

| 状态码 | 情形 |
|---|---|
| `chat-not-allowed` | 本局不允许这种消息（匹配局发文字或表情） |
| `chat-blocked` | 文字被过滤 |
| `chat-too-long` | 文字超过 50 个字符 |
| `chat-too-fast` | 发送过快 |
| `bad-code` | 表情或快捷语的代码不存在 |
| `not-in-game` | 没有可以聊天的对局 |

## 8. 结束

### 8.1 `game-end`

对局结束时，服务端向双方各推送一条。引起结束的请求（如 `resign`）的发起方收到的那一条带 `re`。

```json
{ "type": "game-end", "gameId": "g_5c1a", "winner": "red", "reason": "checkmate",
  "seq": 57, "digest": "…",
  "rating": { "placed": true, "placement": { "done": 5, "total": 5 },
              "scoreBefore": 1180, "scoreAfter": 1196, "levelBefore": 7, "levelAfter": 7 },
  "deal": null }
```

| 字段 | 说明 |
|---|---|
| `winner` | `red`、`black`；和棋为 `null` |
| `reason` | 结束原因，见 8.2 |
| `seq`、`digest` | 结束时的步数和校验值 |
| `rating` | 只有测评有，其他为 `null`；原因是 `aborted` 时也为 `null`。内容是接收者自己的变化，不含对手的 |
| `deal` | 只有揭棋有：`{ "commitment": "…", "start": "…", "salt": "…" }`，公布发牌结果供核对 |

`rating` 的字段：

| 字段 | 说明 |
|---|---|
| `placed` | 本局结算后是否已定级 |
| `placement` | 定级进度：已完成场数和所需场数 |
| `scoreBefore`、`scoreAfter` | 本局前后的公开测评分；该时刻未定级则为 `null` |
| `levelBefore`、`levelAfter` | 本局前后的等级，1–18；该时刻未定级则为 `null` |

客户端由前后两组值判断是定级、晋级、降级还是不变。

### 8.2 结束原因

| 代码 | 含义 | 结果 |
|---|---|---|
| `checkmate` | 将死 | 被将死的一方负 |
| `stalemate` | 困毙 | 无子可动的一方负 |
| `perpetual-check` | 所有着法都因长将被禁 | 走子方负 |
| `resign` | 认输 | 认输方负 |
| `quit` | 主动退出 | 退出方负 |
| `timeout` | 超时 | 超时方负 |
| `abandoned` | 断线满 60 秒 | 断线方负 |
| `repetition` | 同一局面第 5 次出现 | 和 |
| `no-capture-limit` | 连续 60 回合无吃子 | 和 |
| `step-limit` | 全局满 400 步 | 和 |
| `insufficient-material` | 子力不足 | 和 |
| `draw-agreed` | 双方同意和棋 | 和 |
| `aborted` | 服务端出错，对局中止 | 和，任何模式都不计分、不计战绩 |

### 8.3 结束之后

- **好友局**：`game-end` 之后服务端推送 `room`，房间回到 `waiting`。
- **测评、自由场**：对局关闭。再来一局就是重新发 `match`。
- **结束时不在线的一方**：服务端把终局的对局快照保留 10 分钟。这期间该棋手重连，握手的 `resume` 为 `game`，服务端推送一次 `game`（`status.over` 为真，`steps` 是全部着法，揭棋的 `deal` 已补全），随后推送 `game-end`，客户端据此显示结算。超过 10 分钟不再推送。
