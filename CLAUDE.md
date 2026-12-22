# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repository is

The client of 「小J对弈」 (a Chinese chess product: xiangqi and jieqi/揭棋) for Android, iOS, Windows, macOS and Linux, written in Go with the native UI of MyGo (`github.com/egoist/mygo`). Code so far: the design values in `view/theme`, the API copy and font subset scripts in `scripts/`, the platform interfaces (`platform`, real implementations in `platform/native`, fakes in `platform/mock`), the core's entry point (`core`: the queue, snapshots, notifications), the shared board data and move interaction (`core/board`), the account module (`core/account`: log-in, the session token in secure storage, profile and bindings), the settings module (`core/settings`), the mode information module (`core/mode`: rating, rank, record, placement progress, the rules of each mode), the matching module (`core/match`), the friend room module (`core/room`), the hand-written protocol types (`core/protocol`), the connection module (`core/conn`), the local game module (`core/local`: games against the computer, simulated games, the editor, the sandbox and replay), the online game module (`core/online`: online xiangqi and jieqi games, with moves shown at once, the server's position taken back on any disagreement, and the jieqi end-of-game check), the records module (`core/record`: the local records, one file per account, and the saved games on the server), the chat module (`core/chat`: the chat of an online game, with the unread mark, blocking and reporting the opponent), the engine for games against the computer (`engine`), and the first part of the UI: the wiring of the core to the UI, the router and the toasts (`view`), the shared components, the board, the list row, the switch, the choice card and the menu among them (`view/component`), the looks of the two skins (`view/skin`), the start, log-in, first-log-in profile and home pages, the account menu on the home page, the profile, bindings and settings pages, and the pages of a game against the computer: the settings before the game (level, side, time limit, handicap) and the game page with its clocks, captured pieces, menu, board settings and result in the page, the xiangqi and jieqi pages with their rated and free entries, the rank badges (`view/component`), the rated and free mode pages with matching, the game page of an online xiangqi or jieqi game with its clocks, captured pieces, draw and takeback requests, connection status, result with the rating change and rematch, the friend page with creating and joining a room, the room page, the chat and player card of an online game, the editor and the simulated game, the sandbox, the records with their replay (autoplay, the list of moves, moves tried from any position), and the saved games with their detail, which plays as a replay does, and their rename, export, import from a PGN file and deletion (`view/page`), the move sound, the piece voice, the countdown's tick and the vibration (`view`), the board's hints (the seals of check and checkmate, the lift of the piece picked, the shake and the text of a move refused, the red light of the last seconds, in `view/component`), the message catalogs (`locales`), and the images and fonts (`assets`).

## Commands

```bash
make check        # gofmt -l . (must print nothing), go vet ./..., go tool mygo vet and go tool mygo i18n check -generated (a warning fails)
make test         # go test ./...
make dev          # run on this Mac with live reload; dev-ios, dev-android DEVICE=<emulator> for the simulators
make build-macos SERVER=wss://<host>/ws   # also build-windows, build-linux, build-android, build-ios, build-all; SERVER is required
go generate ./view/theme     # regenerate view/theme/tokens_gen.go after tokens.json changes
go tool mygo generate        # regenerate locales/catalog_gen.go after a catalog (locales/*.json) changes
go tool mygo i18n check      # check the three catalogs against each other
go run scripts/sync_api.go -ref <tag-or-commit>   # copy xiaoju's api/ at that version and record checksums in scripts/api.sum
go run scripts/font_subset.go  # rebuild the font subsets in assets/fonts after a catalog changes; scripts/fonts_test.go fails until then
```

## Design values

`view/theme` holds the colours, text styles, spacing, radii and shadows. `tokens_gen.go` is generated from `view/theme/tokens.json`, a copy of the Design System's `project/tokens.json`; never edit the generated file. A value changes in the visual spec first (`materials/design/ui/视觉V1.0.md` in the workspace), then in the Design System, then here by replacing `tokens.json` and regenerating. UI code takes colours and sizes from this package and writes no literal of its own. How each page looks is defined by `materials/design/ui/v1.0.html`. The size and states of each component are in chapter 三 of the visual spec.

## Documents

- `docs/architecture.md` — client architecture: stack, the split between core and UI, constraints, login per platform, the checks to run before development, the structure of the core (§6), of the UI (§7) and of the directories and tests (§8).
- `docs/mygo-usage.md` — how this repository writes MyGo UI: layout, signals, styles, the shared components, adding a page, copy, drawing, fonts, the board and dragging, tests, known pitfalls. Read it before writing UI code, and before reading MyGo's own source; add a line when a new way of writing something is proven.
- `docs/mygo-verification.md` — results of the MyGo checks. Kept locally and not committed (listed in `.git/info/exclude`); never add it to git.
- The system overview and the API agreed with the server are in the `xiaoju` repository (`docs/architecture.md`, `docs/api.md`, files in `api/`).

## Architecture in brief

- **Client core (pure Go)** holds game state, clocks, the online protocol, per-page view data, codes instead of UI text (results, status codes, rank ids), the characters of move notation, and the skin catalogue (ids, names, the default, the user's choice). It contains no UI code and calls no platform API; storage, network and login SDKs are injected as interfaces.
- **UI** is MyGo's GPU-drawn native UI, one code base for the five platforms. It draws from the core's view data and makes no rule decisions. It also holds the design values (colours, type sizes, spacing, radius, shadow) and each skin's appearance (colours, images), looked up by the skin id the core gives. UI copy for the three languages (简体, English, 繁體) is in MyGo's message catalogs on the UI side, source language 简体; the UI turns the core's codes into text. The page stack is MyGo's `ui.Router`; the core keeps no page stack and only notifies where to go.
- The rule package lives in the `xiaoju-core` repository (`github.com/nova-digital-tech/xiaoju-core/rules`).
- Until `xiaoju-core` has a tag, require it by a commit on its `main`, never one on an issue branch: `go get github.com/nova-digital-tech/xiaoju-core@<commit>`. Server and client require the same commit; a change of it in one repository is reported so the other follows. The repositories are private: set `GOPRIVATE=github.com/nova-digital-tech/*` when fetching modules. Tags are created by the project lead only.
- The protocol, the OpenAPI file and status codes are owned by the `xiaoju` repository; this repository copies them into `api/` with `scripts/sync_api.go` and never edits them by hand. `scripts/api_test.go` fails when `api/` differs from the checksums in `scripts/api.sum`.
- MyGo is in beta: pin the version, and the checks in `docs/architecture.md` §5 come before feature work.
- Layout: `docs/architecture.md` §6–8 define the structure of the core (snapshots plus notifications, one event queue, the modules, platform interfaces), of the UI and of the directories and tests. Package names in §8 are final: platform interfaces in `platform/` (real implementations in `platform/native`, fakes in `platform/mock`), core modules under `core/`, hand-written protocol types in `core/protocol`, UI under `view/` (`theme`, `page`, `component`, `skin`). A new top-level directory or package needs approval. The rules shared by the three repositories are in the `xiaoju` repository, `docs/architecture.md` §7. Only `view`, `view/theme`, `view/component`, `view/skin`, `view/page`, `locales`, `assets`, `scripts/`, `api/`, `platform`, `platform/native`, `platform/mock`, `core`, `core/board`, `core/account`, `core/settings`, `core/mode`, `core/match`, `core/room`, `core/protocol`, `core/conn`, `core/local`, `core/online`, `core/chat`, `core/record` and `engine` exist so far. `core/deps_test.go` enforces the import rules of §8; `core/scenario_test.go` holds the scenario tests across modules (fake server, fake clock). `view/rules_test.go` fails when a file in `view/page`, `view/component` or `view/skin` reads `runtime.GOOS` or holds a colour literal. The engine for games against the computer runs in the client (`engine/`). Language choice belongs to the UI (MyGo stores it), not to the core's settings. The UI directory is named `view` to avoid clashing with MyGo's `ui` package. The core must not import MyGo. One Go module for the whole repository.
- Assets: the originals are in the workspace at `materials/design/ui/assets`. Copy a file into `assets/` only when it is needed, then commit the copy.
- `mygo.json` is MyGo's packaging configuration and keeps that name. `main.go` is the entry point; it builds the platform implementations, the core and the UI, and opens the window. The server address is written in at build time (`main.serverURL`, through `MYGO_LDFLAGS`, which the Makefile sets from `SERVER`); `mygo dev` on a desktop builds without those flags, so there the address comes from `XIAOJU_SERVER_URL`. The code has no default address. Where the rest of the app's runtime configuration lives (the WeChat and QQ app ids and the like) is not decided.
- The Makefile is written for macOS: every platform is built there, the Windows and Linux packages by cross-compiling. It only gives short names to `go tool mygo` (the tool is pinned in `go.mod`).

## Shared rules

- Documents are written in Chinese; keep edits in Chinese and match their tone. File and directory names are English.
- Third-party packages are allowed, but ask before adding each one.
- Commit messages and pull request descriptions carry no attribution lines (`Co-Authored-By`, "Generated with" and the like). History on `main` is linear: merge by rebase or squash, never with a merge commit.
- Scripts go in the top-level `scripts/` directory (`xiaoju` repository, `docs/architecture.md` §7, rule 12).
- Code comments and commit messages are in English.
- New logic has tests.
- Feature scope and interaction are defined by the product document (in the workspace, outside this repository: `materials/design/docs/小J对弈_产品整体功能架构_V1.0.md`). Sections marked 待讨论 or 待定 in `docs/` are not decided; do not fill them in or decide them silently.
- Open items are tracked in `TODO.md` at the workspace root, outside this repository. Do not copy that list into the repository.
