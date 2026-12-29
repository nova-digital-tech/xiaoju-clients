# 「小J对弈」 (Xiao J Chess) · Status codes

**Status** Final on 2026-12-12 (except the lists marked "to be decided").

This file collects every code used by the online protocol (`ws.md`) and the HTTP API (`openapi.yaml`; the list of endpoints is in `docs/api.md` section 3). The server returns only codes and parameters. The client produces the text shown to the user, in the UI language. When you add a code, change this file first.

## 1. Error codes

| Code | Appears in | Case |
|---|---|---|
| `bad-message` | Online | The message is not valid JSON, its `type` is unknown, a required field is missing or has the wrong type; another message was sent before the handshake |
| `unsupported-version` | Online | The protocol version is not supported |
| `client-too-old` | Online, HTTP | The client version is lower than the minimum for its platform |
| `unauthorized` | Online, HTTP | No token, or the token is invalid or has expired |
| `unavailable` | Online, HTTP | The server is under maintenance or overloaded |
| `already-queued` | Online | Already in the queue |
| `already-in-room` | Online | Already in a friend room |
| `already-in-game` | Online | Has a game in progress |
| `not-queued` | Online | Cancelled matching while not in the queue |
| `room-not-found` | Online | The room number does not exist or the room has been closed |
| `room-full` | Online | The room already has two players |
| `not-in-room` | Online | Not in a room |
| `not-host` | Online | An operation only the host may do |
| `not-guest` | Online | An operation only the guest may do |
| `not-ready` | Online | Started while the guest is not seated, not ready or not online |
| `room-playing` | Online | A room operation that is not allowed during a game |
| `bad-settings` | Online | The room settings are not valid |
| `not-in-game` | Online | No game in progress |
| `not-your-turn` | Online | It is not your turn |
| `stale-seq` | Online | The move number sent with the move differs from the server's |
| `illegal-move` | Online | The move is not legal |
| `perpetual-check` | Online | This move makes a perpetual check; another move must be played |
| `game-over` | Online | The game has ended |
| `ask-pending` | Online | A request is already waiting for an answer |
| `no-asks-left` | Online | No draw or takeback requests left |
| `takeback-disabled` | Online | Takeback is not allowed in this game |
| `nothing-to-take-back` | Online | The requesting side has not made a move yet |
| `no-pending-ask` | Online | There is no request to withdraw or answer |
| `chat-not-allowed` | Online | This kind of chat message is not allowed in this game |
| `chat-blocked` | Online | The text was stopped by the content filter |
| `chat-too-long` | Online | The text is longer than 50 characters |
| `chat-too-fast` | Online | Sending too fast |
| `bad-code` | Online | The emoji or quick phrase code does not exist |
| `bad-request` | HTTP | The request has a wrong format, a missing field or an unknown field |
| `not-found` | HTTP | The resource does not exist or does not belong to the caller |
| `rate-limited` | Online, HTTP | Too many requests |
| `sms-too-fast` | HTTP | Verification codes are sent too often |
| `invalid-code` | HTTP | The verification code is wrong or has expired |
| `login-failed` | HTTP | The one-tap, WeChat or QQ credential is invalid |
| `provider-unavailable` | HTTP | The number authentication, SMS, WeChat or QQ service is unavailable for now |
| `name-invalid` | HTTP | The length or characters of the nickname do not meet the rules |
| `name-blocked` | HTTP | The nickname did not pass the content filter |
| `binding-taken` | HTTP | This log-in method already belongs to another account |
| `last-binding` | HTTP | Only one log-in method is left; it cannot be unbound |
| `record-invalid` | HTTP | The moves of the saved game cannot be played through |
| `record-quota-full` | HTTP | The number of saved games has reached the quota |
| `internal` | HTTP | Internal server error |

For the HTTP status code of each code in the HTTP API, see `docs/api.md` section 3.8.

## 2. Game end reasons

| Code | Meaning | Result |
|---|---|---|
| `checkmate` | Checkmate | The checkmated side loses |
| `stalemate` | Stalemate | The side with no move loses |
| `perpetual-check` | Every move is forbidden by perpetual check | The side to move loses |
| `resign` | Resign | The resigning side loses |
| `quit` | Left the game on purpose | The side that left loses |
| `timeout` | Timeout | The side that ran out of time loses |
| `abandoned` | Disconnected for a full 60 seconds | The disconnected side loses; a draw when both sides reach the limit at the same time (for example, both were online before a server restart and neither came back after it) |
| `repetition` | The same position appears for the 5th time | Draw |
| `no-capture-limit` | 60 rounds in a row without a capture | Draw |
| `step-limit` | The game reaches 400 moves | Draw |
| `insufficient-material` | Insufficient material | Draw |
| `draw-agreed` | Both sides agree to a draw | Draw |
| `aborted` | Server error, the game is aborted | Draw; in any mode it does not count for rating or for the win-loss record |

`perpetual-check` is both an error code (this move is forbidden) and an end reason (every move is forbidden).

## 3. Outcomes of in-game requests

| Code | Meaning |
|---|---|
| `accepted` | The opponent agreed |
| `declined` | The opponent refused |
| `expired` | No answer within 15 seconds |
| `withdrawn` | The requesting side withdrew it |
| `moved` | One side made a move |
| `ended` | The game ended while waiting |

## 4. Close codes of the online connection

| Code | Meaning | What the client does |
|---|---|---|
| 4001 | Idle timeout | Reconnect |
| 4002 | The same account connected elsewhere | Do not reconnect; tell the user the account is logged in on another device |
| 4003 | The token is invalid or has expired | Go back to log-in |
| 4004 | The server is unavailable for now | Reconnect later |
| 4005 | The client version is too old | Do not reconnect; tell the user to upgrade |

## 5. Fields with fixed values

| Field | Values |
|---|---|
| Game type `game` | `xiangqi`, `jieqi` |
| Mode `mode` | `rated`, `free`, `friend` |
| Side `side` | `red`, `black` |
| Platform `platform` | `android`, `ios`, `windows`, `macos`, `linux` |
| Chat kind `kind` | `text`, `emoji`, `quick` |
| Request kind `kind` | `draw`, `takeback` |
| Room phase `phase` | `waiting`, `playing` |
| Log-in method | `phone`, `wechat`, `qq` |
| Verification code purpose `purpose` | `login`, `bind` |
| Saved game source `source` | `rated`, `free`, `friend`, `computer`, `simulation` |

## 6. Preset avatars

| Code | Avatar |
|---|---|
| `m` | 男 (male) |
| `f` | 女 (female) |
| `k` | 棋客 (chess traveller) |

The pictures are built into the client. The server stores only the code.

## 7. Content lists

The lists are set by section 19 of the product document (2026-12-18). The server accepts only the codes below: a chat code not in the list gets `bad-code`, a report reason not in the list gets `bad-request`. The client shows the text in the UI language.

### 7.1 Quick phrases

The `code` of a `quick` chat message.

| Code | Quick phrase |
|---|---|
| `hello` | 你好，请多指教 (Hello, I look forward to learning from you) |
| `good-move` | 好棋！ (Good move!) |
| `wait` | 请稍等 (One moment, please) |
| `rematch` | 再来一局？ (Another game?) |
| `thanks` | 谢谢，学到了 (Thanks, I learned something) |
| `misclick` | 不好意思，手滑了 (Sorry, my finger slipped) |

### 7.2 Emoji

The `code` of an `emoji` chat message. The 8 emoji of the first version are decided, but the pictures are not drawn yet; until they are, the list is empty and the client offers no emoji. The server first checks whether this game allows emoji: in a matching game (rated, free) an emoji gets `chat-not-allowed`; in a friend game any emoji code gets `bad-code`.

### 7.3 Report reasons

The `reason` of `POST /v1/reports`.

| Code | Reason |
|---|---|
| `cheating` | 作弊 (cheating) |
| `abuse` | 辱骂 (abuse) |
| `stalling` | 故意拖延 (stalling on purpose) |

## 8. Rank score lines

The public rating at which each level starts (product document section 10.2). The server computes the level and sends it; the client uses this table only to draw the progress within the level and "distance to the next level". Each of the two games has its own column; they are the same for now.

| Level | Xiangqi | Jieqi |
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
