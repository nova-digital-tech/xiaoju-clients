# 小J对弈 (Xiao J Chess) · Online protocol

**Protocol version** 1  
**Status** Final, 2026-12-12.

This file is the definition of the online protocol and belongs to this repository. The general agreement is in `docs/api.md`. The client repositories copy this directory and do not edit it by hand.

## 1. General conventions

### 1.1 Connection

- Address: `wss://<server>/ws`, on the same host as the HTTP API.
- Each message is one UTF-8 JSON object, told apart by its `type` field.
- The token is not put in the address. It is put in the first message, `hello`.
- One account has only one connection at a time. After a new connection of the same account completes the handshake, the server closes the old connection (close code 4002).

### 1.2 Requests, replies and pushes

| Kind | Direction | Mark |
|---|---|---|
| Request | Client → server | Carries `id`: a string made by the client, not repeated within one connection |
| Reply | Server → client | Carries `re`: the `id` of the request it belongs to. Each request has exactly one reply: on success the message agreed for that request, on failure `error` |
| Push | Server → client | Does not carry `re`. Caused by the opponent's action, by the clock or by a server event |

### 1.3 Errors

```json
{ "type": "error", "re": "c7", "code": "not-your-turn", "params": {}, "message": "not your turn" }
```

| Field | Description |
|---|---|
| `code` | Status code. The client handles the error and shows text by it. The list is in `codes.md` |
| `params` | The parameters needed to produce the text; an empty object when there are none |
| `message` | A description in English, for logs only, not shown to the user |

The client ignores a `type` or a field it does not know. When the server gets a `type` it does not know, or a message with a required field missing or of the wrong type, the reply is `bad-message`.

### 1.4 Times and durations

A point in time is a millisecond timestamp (UTC); its field name ends in `At`. A duration is in milliseconds; its field name ends in `Ms`.

## 2. Session

### 2.1 Handshake

After the connection is made, the client's first message must be `hello`. For any other message sent before `hello-ok` is received, the reply is `bad-message`. If the handshake is not completed within 10 seconds after the connection is made, the server closes the connection (4001).

```json
{ "type": "hello", "id": "c1", "v": 1, "token": "…",
  "app": { "platform": "android", "version": "1.0.0" },
  "core": "v0.1.0" }
```

| Field | Required | Description |
|---|---|---|
| `v` | Yes | Protocol version number |
| `token` | Yes | The session token obtained at login |
| `app.platform` | Yes | `android`, `ios`, `windows`, `macos`, `linux` |
| `app.version` | Yes | Client version number, `major.minor.patch`. A test build may carry a suffix, such as `0.1.0-test`; the server ignores the suffix |
| `core` | Yes | The version number of `xiaoju-core` that the client uses |

```json
{ "type": "hello-ok", "re": "c1", "v": 1, "now": 1797000000000,
  "account": { "id": "a_83f2" },
  "resume": "game" }
```

| Field | Description |
|---|---|
| `now` | The server's current time. The client uses it to correct the difference between its own clock and the server's |
| `account.id` | The account the token belongs to |
| `resume` | The state the account is in now: `none`, `queue` (in a queue), `room` (in a friend room), `game` (has a game in progress, or a game ended while it was disconnected and the result has not been delivered yet, see 8.3). When it is not `none`, the server pushes the matching state message right after (queue state, room state or game snapshot), and the client goes back to the page it was on by it |

The order of the checks and the status code when one fails:

| Order | Check | Failure | Afterwards |
|---|---|---|---|
| 1 | Protocol version | `unsupported-version` | The connection stays; the client asks the user to upgrade |
| 2 | The client version is not lower than the minimum required for the platform | `client-too-old` | The server closes the connection (4005); the client asks the user to upgrade and does not reconnect |
| 3 | Token | `unauthorized` | The server closes the connection (4003); the client goes back to login |

When `core` differs from the server's, the connection is not refused; the server's adjudication decides.

### 2.2 Heartbeat

```json
{ "type": "ping", "id": "c2" }
{ "type": "pong", "re": "c2", "now": 1797000020000 }
```

The client sends `ping` every 20 seconds. When the server gets no message at all for 60 seconds, it closes the connection (4001).

### 2.3 Close codes

| Code | Meaning | What the client does |
|---|---|---|
| 4001 | Idle timeout | Reconnects |
| 4002 | The same account connected elsewhere | Does not reconnect; tells the user the account is logged in on another device |
| 4003 | The token is invalid or expired | Goes back to login |
| 4004 | The server is unavailable for now (maintenance, overload) | Reconnects later |
| 4005 | The client version is too old | Does not reconnect; asks the user to upgrade |

On a disconnect for any other cause (network interruption and so on), the client reconnects by itself: it connects again, does the handshake again, and goes back to its former state by `resume`.

## 3. Matching

### 3.1 Start matching

```json
{ "type": "match", "id": "c3", "game": "xiangqi", "mode": "rated" }
{ "type": "queued", "re": "c3", "game": "xiangqi", "mode": "rated", "since": 1797000030000 }
```

| Field | Description |
|---|---|
| `game` | `xiangqi` (象棋) or `jieqi` (揭棋) |
| `mode` | `rated` (rated games) or `free` (free games) |

- The main time and the move limit are decided by the server from `game` and `mode`; the client does not send them.
- The four queues (two games × two modes) are separate from each other.
- While online, queueing has no timeout on the server. What to show after a long wait is the client's decision.
- While disconnected, the place in the queue is kept, but the player is not paired. After 60 seconds of disconnection the player is removed from the queue; on a reconnect after that, the `resume` of the handshake is `none`.
- When `resume` is `queue` after a reconnect, the server pushes one `queued` without `re`.

Status codes on failure:

| Status code | Case |
|---|---|
| `already-queued` | Already in a queue |
| `already-in-room` | In a friend room |
| `already-in-game` | Has a game in progress |

### 3.2 Cancel matching

```json
{ "type": "cancel-match", "id": "c4" }
{ "type": "match-cancelled", "re": "c4" }
```

The server handles the cancel and the pairing in the order they arrive, and only one of the two takes effect:

- The cancel arrives first: the reply is `match-cancelled`, and the player is not assigned to a game after that.
- The pairing arrives first: the reply is `already-in-game`, and the game starts as usual. The client should then enter the game and should not stay on the page shown after a cancel.

For a cancel when not in a queue, the reply is `not-queued`.

### 3.3 Match found

After a pairing is made, the server pushes one `game-start` to each side (defined in the section on games). It holds the game id, both players' information, the side each plays, the clock settings and the starting position. There is no separate "match found" message.

The sides are decided by the server at random.

## 4. Friend room

### 4.1 Room

The room code is 7 digits. The room still exists after a game ends; both sides go back to the room and get ready again, until the host dissolves it or both have left.

The state of a room is expressed as `Room`. The replies to creating and joining a room and every push of a room change carry the complete `Room`:

```json
{ "type": "room", "room": {
    "code": "4827105", "phase": "waiting",
    "settings": { "game": "xiangqi", "hostSide": "random",
                  "baseMs": 600000, "moveLimitMs": 60000, "handicap": ["b0", "h0"] },
    "host":  { "player": { /* Player, see 5.1 */ }, "online": true },
    "guest": { "player": { /* Player */ }, "online": true, "ready": false } } }
```

| Field | Description |
|---|---|
| `phase` | `waiting` (waiting and getting ready) or `playing` (game in progress) |
| `settings.game` | `xiangqi` or `jieqi` |
| `settings.hostSide` | The host plays `red`, `black` or `random` (chosen at random by the server when the game starts) |
| `settings.baseMs` | Main time |
| `settings.moveLimitMs` | Move limit; 0 means no limit |
| `settings.handicap` | The pieces the host gives up. Only a xiangqi room may have it non-empty. The squares are written on the standard starting position with the host playing red (rows 0–4); when the host plays black, the server turns the board 180 degrees and converts them to the black side, `a0` becoming `i9`: the same square is always the same piece counted from the host's own left hand. It cannot contain the king's square `e0` |
| `guest` | `null` when nobody is seated |

### 4.2 Messages

| Request | Who may send it | Fields | On success | Description |
|---|---|---|---|---|
| `create-room` | Anyone | `settings` | The server replies `room` | A room code is assigned and the host is seated |
| `join-room` | Anyone | `code` | The server replies `room` and pushes `room` to the host | Seated, at first not ready |
| `ready` | Guest | `ready`: true or false | Both sides receive `room` | Get ready or cancel it |
| `update-room` | Host | `settings` | Both sides receive `room` | Can only be changed in `waiting`. After the change the guest's ready state is cleared and the guest must get ready again |
| `start-room` | Host | None | Both sides receive `game-start` (see 5.2) | Can start only when the guest is ready |
| `leave-room` | Guest | None | The server replies `room-left`, and the host receives `room` (`guest` is `null`) | Can only leave in `waiting`; to leave during a game, use `quit` first (see 5.5) |
| `close-room` | Host | None | The server replies `room-closed` and pushes `room-closed` to the guest | Dissolves the room; the room code stops working. Can only be dissolved in `waiting` |

The one the requesting side receives carries `re`; the one the other side receives does not.

After a game ends, the room goes back to `waiting` and the guest's ready state is cleared. 「再来一局」 (play again) is going back to the room and getting ready again; there is no separate message.

Status codes on failure:

| Status code | Case |
|---|---|
| `room-not-found` | The room code does not exist or the room has been dissolved |
| `room-full` | The room already has two people |
| `not-in-room` | Not in a room |
| `not-host` | An action only the host may do |
| `not-guest` | An action only the guest may do |
| `not-ready` | Starting when the guest is not seated or not ready |
| `room-playing` | An action that cannot be done during a game |
| `bad-settings` | The settings are not valid: a jieqi room with a handicap, a handicap that contains the king, a main time or move limit outside the allowed choices |
| `already-queued`, `already-in-room`, `already-in-game` | Already in a queue, already in another room, has a game in progress |

### 4.3 Disconnection and cleanup

- Disconnected in `waiting`: the seat is kept, `online` becomes false and the server pushes `room`. After the reconnect the `resume` of the handshake is `room`, and the server pushes `room`.
- A guest disconnected for 60 seconds is removed from the room. When the host has been disconnected for 60 seconds, the room is dissolved.
- A room that has had no action at all for 30 minutes in a row in the `waiting` state is dissolved.

## 5. Game

### 5.1 Shared types

**`Player`**: the public information of one player.

```json
{ "id": "a_83f2", "name": "松风", "avatar": "…", "level": 7 }
```

| Field | Description |
|---|---|
| `avatar` | The address of the avatar; `null` when there is none |
| `level` | The player's level in the game type of this game, 1–18; `null` when not placed |

**`Clock`**: the state of the clock at the moment the message was made.

```json
{ "redMs": 598000, "blackMs": 600000, "redByoyomi": false, "blackByoyomi": false,
  "active": "black", "deadlineAt": 1797000090000, "flagged": null }
```

| Field | Description |
|---|---|
| `redMs`, `blackMs` | The remaining time shown for each side |
| `redByoyomi`, `blackByoyomi` | Whether the side has entered byoyomi |
| `active` | The side whose clock is running; `null` before the game starts and after it ends |
| `deadlineAt` | The moment the side whose clock is running loses on time. The client counts down locally with it and the time difference obtained at the handshake. `null` when no clock is running (`active` is `null`) |
| `flagged` | The side that ran out of time; `null` when there is none |

**`Step`**: one move.

```json
{ "ply": 1, "move": "h2e2", "side": "red", "captured": null, "check": false,
  "revealed": null, "clock": { /* Clock */ } }
```

| Field | Description |
|---|---|
| `ply` | The number of the move, starting from 1 |
| `captured` | The letter of the captured piece; `null` when nothing was captured |
| `check` | Whether this move gives check |
| `revealed` | Jieqi only. The letter of the piece this move turned over; `null` when the piece moved was already revealed |

In jieqi, when the captured piece is a hidden piece: the `captured` sent to the capturing side is its real identity; the one sent to the other side is `X` (a red hidden piece) or `x` (a black hidden piece).

**`Game`**: the complete snapshot of one game, made for its receiver.

| Field | Description |
|---|---|
| `gameId` | Game id |
| `game` | `xiangqi` or `jieqi` |
| `mode` | `rated`, `free` or `friend` |
| `roomCode` | The room code of a friend game; `null` for the others |
| `you` | The receiver plays `red` or `black` |
| `players` | `{ "red": Player, "black": Player }` |
| `online` | `{ "red": true or false, "black": true or false }` |
| `control` | Clock settings: `baseMs`, `moveLimitMs`, `byoyomiMs`, `incrementMs`; 0 for those not used |
| `startFen` | The starting position (a handicap game does not start from the standard position; in jieqi it is the masked position with every piece hidden) |
| `seq` | The number of moves played |
| `fen` | The current position. In jieqi it is the masked position the receiver can see |
| `steps` | Every `Step` from the start until now |
| `clock` | `Clock` |
| `requests` | The state of the game requests: how many draw requests and takebacks each side has left, and the request waiting for an answer (see section 6) |
| `chatMuted` | Whether the receiver has muted the opponent's chat in this game (see section 7) |
| `status` | `{ "over": false, "winner": null, "reason": null }` |
| `digest` | Digest, see 5.4 |
| `deal` | Jieqi only. During the game it is `{ "commitment": "…", "start": null, "salt": null }`; it is filled in after the game ends |

### 5.2 Start and resume

| Message | When | Content |
|---|---|---|
| `game-start` | A match is found, or the host starts | `{ "type": "game-start", "game": Game }`; each side receives one push |
| `game` | After a reconnect when the `resume` of the handshake is `game`; or when the client requests `get-game` | `{ "type": "game", "game": Game }` |

Red moves first. Red also moves first in a handicap game. The clock starts when `game-start` is sent.

### 5.3 Moves

```json
{ "type": "move", "id": "c9", "seq": 0, "move": "h2e2" }
{ "type": "move", "re": "c9", "seq": 1, "step": { /* Step */ },
  "fen": "…", "clock": { /* Clock */ }, "digest": "…" }
```

- The `seq` in the request is the number of moves the client knows of. It must equal the server's current number of moves.
- After a move succeeds, each side receives one `move`: the mover's carries `re`, the opponent's does not. `seq` is the number of moves after this one.
- When this move ends the game, one `game-end` follows right after the `move` (see section 8).

Status codes on failure:

| Status code | Case |
|---|---|
| `not-in-game` | There is no game in progress |
| `not-your-turn` | It is not the sender's turn |
| `stale-seq` | `seq` differs from the server's. The client should sync first (see 5.4) |
| `illegal-move` | The move is not legal |
| `perpetual-check` | This move makes a perpetual check; another move must be played |
| `game-over` | The game has ended |

### 5.4 Digest and sync

`digest` is the first 32 hexadecimal characters of the SHA-256 of this string:

```
gameId|seq|fen|over|winner|reason
```

Here `fen` is the position the receiver sees, `over` is written `true` or `false`, and `winner` and `reason` are written as empty strings when they are empty.

Each time the client receives one `move`, it computes the digest from the position it has reached itself and compares it with `digest`. When they differ:

| Step | Request | Reply |
|---|---|---|
| 1 | `{ "type": "sync", "id": "…", "fromSeq": 12 }` | `{ "type": "steps", "re": "…", "fromSeq": 12, "seq": 15, "steps": [ … ], "fen": "…", "clock": Clock, "digest": "…" }`, giving the moves after move 12 |
| 2 | Still different, or `fromSeq` is more than the server's number of moves and the reply was `bad-message`: `{ "type": "get-game", "id": "…" }` | `{ "type": "game", "re": "…", "game": Game }` |

### 5.5 Resign and quit

| Request | Result |
|---|---|
| `resign` | Resign. Both sides receive `game-end`, reason `resign` |
| `quit` | Quit by choice. Counted as a resignation; both sides receive `game-end`, reason `quit`. In a friend game, if the one who quits is the guest, the guest also leaves the room; if it is the host, the room is kept |

Win, loss and scoring are the same for the two. The reasons are separate so that the opponent sees a different notice.

### 5.6 Online state and disconnection

When the opponent disconnects or reconnects, the server pushes:

```json
{ "type": "presence", "side": "black", "online": false, "forfeitAt": 1797000150000 }
```

| Field | Description |
|---|---|
| `forfeitAt` | The moment the disconnected side is ruled to have lost (the moment of disconnection plus 60 seconds); `null` when online |

- The clock keeps running while a side is disconnected. If the timeout comes first, the side loses on time; if the 60 seconds come first, the side loses by disconnection (reason `abandoned`). If both sides reach 60 seconds at the same time (for example both were online before a server restart and neither connected back after it), the game is a draw, and the reason is also `abandoned`.
- Each disconnection counts 60 seconds anew.
- After the disconnected side reconnects, the `resume` of the handshake is `game`, the server pushes `game`, and the opponent receives `presence` (`online` is true).

### 5.7 Timeout

The server is the only authority for the clock. When one side runs out of time, the server pushes `game-end` to both sides, reason `timeout`. The client's local countdown is for display only; when it reaches 0 the client does not rule on it by itself.

## 6. Game requests

### 6.1 Rules

| Item | Convention |
|---|---|
| Kinds | `draw` (draw request), `takeback` (takeback) |
| Count | 3 of each per player per game. One is counted as soon as it is sent; a withdrawn, declined or expired one is not given back |
| At the same time | A game has only one request waiting for an answer at any time, whichever side made it |
| Time limit | If the opponent has not answered within 15 seconds after it was sent, it counts as declined |
| Moves | While a request waits for an answer, if either side plays a move, the request is closed at once |
| Clock | The clock keeps running during a request |
| Scope of takeback | Xiangqi only. Which modes allow it is decided by the server by the rules of the mode (not decided); when it is not allowed, the reply is `takeback-disabled` |

### 6.2 Messages

| Request | Who | Fields | Result |
|---|---|---|---|
| `ask` | Either side | `kind` | Both sides receive `asked` |
| `withdraw-ask` | The asking side | None | Both sides receive `ask-closed`; `outcome` is `withdrawn` |
| `answer` | The receiving side | `accept`: true or false | Both sides receive `ask-closed`; `outcome` is `accepted` or `declined` |

```json
{ "type": "asked", "kind": "draw", "from": "red", "expiresAt": 1797000215000,
  "left": { "red": { "draw": 2, "takeback": 3 }, "black": { "draw": 3, "takeback": 3 } } }
{ "type": "ask-closed", "kind": "draw", "from": "red", "outcome": "declined" }
```

The values of `outcome`:

| Value | Meaning |
|---|---|
| `accepted` | The opponent agreed |
| `declined` | The opponent declined |
| `expired` | No answer within 15 seconds |
| `withdrawn` | The asking side withdrew it |
| `moved` | One side played a move |
| `ended` | The game ended while it was waiting |

The one received by the side that made the request or gave the answer carries `re`.

The `requests` field in the `Game` snapshot:

```json
{ "left": { "red": { "draw": 2, "takeback": 3 }, "black": { "draw": 3, "takeback": 3 } },
  "pending": { "kind": "draw", "from": "red", "expiresAt": 1797000215000 } }
```

`pending` is `null` when no request is waiting for an answer.

### 6.3 After acceptance

**Draw request**: `game-end` follows right after `ask-closed`; the game is a draw, reason `draw-agreed`.

**Takeback**: after `ask-closed`, both sides receive:

```json
{ "type": "takeback", "seq": 14, "removed": 2, "fen": "…", "clock": { /* Clock */ }, "digest": "…" }
```

- What is taken back is the asking side's own last move. When the opponent has not yet played an answering move, 1 move is removed; when the opponent has already played one, it is removed together with the asking side's move, 2 moves in all. After the removal it is the asking side's turn.
- `seq` is the number of moves after the removal, and `removed` is the number of moves removed. The client drops that many moves from the end of its own move list.
- The time already used is not given back. `clock` tells whose clock runs after the removal.

### 6.4 Status codes on failure

| Status code | Case |
|---|---|
| `ask-pending` | There is already a request waiting for an answer |
| `no-asks-left` | No requests of this kind are left |
| `takeback-disabled` | Takeback is not allowed in this game (jieqi, or the rules of the mode do not allow it) |
| `nothing-to-take-back` | The asking side has not played a move yet |
| `no-pending-ask` | On a withdrawal or an answer, no request is waiting for an answer, or the request is not one the sender may act on |
| `not-in-game`, `game-over` | Same as in section 5 |

## 7. Chat

### 7.1 Scope

| Game type | What can be sent |
|---|---|
| Friend game | Text, emoji, quick phrases |
| Rated, free | Quick phrases only |

Chat is available only while the game is in progress, and after settlement on the page that is still in the same room or the same game.

### 7.2 Messages

```json
{ "type": "chat", "id": "c21", "kind": "quick", "code": "good-move" }
{ "type": "chat", "id": "c23", "kind": "text", "text": "这步好险！" }
```

| Field | Description |
|---|---|
| `kind` | `text`, `emoji`, `quick` |
| `code` | The code of the emoji or quick phrase. The server passes on only the code; the receiving client shows the text and the picture in its own UI language |
| `text` | Text, at most 50 characters |

After a message is sent successfully, each side receives one:

```json
{ "type": "chat", "re": "c23", "from": "red", "kind": "text", "text": "这步好险！", "at": 1797000220000 }
```

The sender's carries `re`; the opponent's does not.

The lists of emoji and quick phrase codes are in section 7 of `codes.md`. The emoji list is empty until the pictures are drawn, so for now there is no emoji that can be sent.

The server first checks whether this game allows this kind of message, then checks the code: for an emoji sent in a matched game the reply is `chat-not-allowed`; for an emoji or quick phrase not in the list sent in a friend game the reply is `bad-code`.

### 7.3 Filtering, muting, reporting

- **Filtering**: text first goes through the content safety filter. When it is caught, it is not forwarded and the reply is `chat-blocked`.
- **Rate**: at most 1 message per second per player; beyond that the reply is `chat-too-fast`.
- **Muting**: `{ "type": "mute-chat", "id": "…", "on": true }`, with the reply `{ "type": "chat-muted", "re": "…", "on": true }`. After muting, the server no longer forwards the opponent's chat in this game to the side that muted; the opponent is not told. Muting holds for this game only. `chatMuted` in the `Game` snapshot tells whether it is muted now.
- **Reporting**: goes through the HTTP API, not the online protocol.
- **No resend**: after a reconnect, the chat messages from the time of the disconnection and before it are not sent again.

Status codes on failure:

| Status code | Case |
|---|---|
| `chat-not-allowed` | This game does not allow this kind of message (text or emoji sent in a matched game) |
| `chat-blocked` | The text was filtered |
| `chat-too-long` | The text is longer than 50 characters |
| `chat-too-fast` | Sent too fast |
| `bad-code` | The emoji or quick phrase code does not exist |
| `not-in-game` | There is no game to chat in |

## 8. End

### 8.1 `game-end`

When a game ends, the server pushes one to each side. The one received by the side whose request caused the end (such as `resign`) carries `re`.

```json
{ "type": "game-end", "gameId": "g_5c1a", "winner": "red", "reason": "checkmate",
  "seq": 57, "digest": "…",
  "rating": { "placed": true, "placement": { "done": 5, "total": 5 },
              "scoreBefore": 1180, "scoreAfter": 1196, "levelBefore": 7, "levelAfter": 7 },
  "deal": null }
```

| Field | Description |
|---|---|
| `winner` | `red`, `black`; `null` for a draw |
| `reason` | The end reason, see 8.2 |
| `seq`, `digest` | The number of moves and the digest at the end |
| `rating` | Rated games only, `null` for the others; also `null` when the reason is `aborted`. It holds the receiver's own change, not the opponent's |
| `deal` | Jieqi only: `{ "commitment": "…", "start": "…", "salt": "…" }`, publishing the result of the deal so it can be checked |

The fields of `rating`:

| Field | Description |
|---|---|
| `placed` | Whether the player is placed after this game is settled |
| `placement` | Placement progress: games completed and games required |
| `scoreBefore`, `scoreAfter` | The public rated score before and after this game; `null` if not placed at that moment |
| `levelBefore`, `levelAfter` | The level before and after this game, 1–18; `null` if not placed at that moment |

The client tells from the two pairs of values whether it is a placement, a promotion, a demotion or no change.

### 8.2 End reasons

| Code | Meaning | Result |
|---|---|---|
| `checkmate` | Checkmate | The checkmated side loses |
| `stalemate` | Stalemate | The side with no piece to move loses |
| `perpetual-check` | Every move is forbidden because of perpetual check | The side to move loses |
| `resign` | Resignation | The resigning side loses |
| `quit` | Quit by choice | The quitting side loses |
| `timeout` | Timeout | The side that ran out of time loses |
| `abandoned` | Disconnected for 60 seconds | The disconnected side loses |
| `repetition` | The same position appears for the 5th time | Draw |
| `no-capture-limit` | 60 rounds in a row without a capture | Draw |
| `step-limit` | The whole game reaches 400 moves | Draw |
| `insufficient-material` | Insufficient material | Draw |
| `draw-agreed` | Both sides agree to a draw | Draw |
| `aborted` | A server error; the game is aborted | Draw; in every mode no score and no game record is counted |

### 8.3 After the end

- **Friend game**: after `game-end` the server pushes `room`, and the room goes back to `waiting`.
- **Rated, free**: the game is closed. Playing again is sending `match` again.
- **A side not online at the end**: the server keeps the snapshot of the finished game for 10 minutes. If the player reconnects during that time, the `resume` of the handshake is `game`, the server pushes `game` once (`status.over` is true, `steps` is every move, the jieqi `deal` is filled in), then pushes `game-end`, and the client shows the settlement by it. After 10 minutes nothing more is pushed.
