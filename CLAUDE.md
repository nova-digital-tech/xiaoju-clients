# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repository is

The client of 「小J对弈」 (a Chinese chess product: xiangqi and jieqi/揭棋) for Android, iOS, Windows, macOS and Linux, written in Go with the native UI of MyGo (`github.com/egoist/mygo`). One Go module, one code base for the five platforms. This repository is public; `xiaoju-core` (the rule package) and `xiaoju` (the server, the protocol and the project-wide documents) are private.

## Commands

```bash
make check        # gofmt -l . (must print nothing), go vet ./..., go tool mygo vet and go tool mygo i18n check -generated (a warning fails)
make test         # go test ./...
go test -count=1 ./view/ -run TestSettings   # one test
make dev          # run on this Mac with live reload; dev-ios, dev-android DEVICE=<emulator> for the simulators
make release VERSION=1.0.0   # every platform for the production server (its address is in the Makefile); release-macos and so on for one
make build-macos SERVER=wss://<host>/ws   # also build-windows, build-linux, build-android, build-ios, build-all; SERVER is required
go generate ./view/theme     # regenerate view/theme/tokens_gen.go after tokens.json changes
go tool mygo generate        # regenerate locales/catalog_gen.go after a catalog (locales/*.json) changes
go run scripts/sync_api.go -ref <tag-or-commit>   # copy xiaoju's spec/ at that version and record checksums in scripts/api.sum
go run scripts/font_subset.go  # rebuild the font subsets in assets/fonts after a catalog changes; scripts/fonts_test.go fails until then
```

The Makefile is written for macOS: every platform is built there, the Windows and Linux packages by cross-compiling. It only gives short names to `go tool mygo` (the tool is pinned in `go.mod`).

CI runs `make check` and `make test` on Linux (amd64, with Android's fonts) on every push, and on macOS daily. A test must not depend on what differs between them: the last digit of a float (arm64 fuses a multiplication and an addition), or the exact pixels of a font's edges.

## Documents

- `docs/architecture.md` — client architecture: stack, the split between core and UI, constraints, login per platform, the checks to run before development (§5), the structure of the core (§6), of the UI (§7) and of the directories and tests (§8).
- `docs/mygo-usage.md` — how this repository writes MyGo UI: layout, signals, styles, the shared components, adding a page, copy, drawing, tests, known pitfalls. Read it before writing UI code, and before reading MyGo's own source; add a line when a new way of writing something is proven.
- `docs/mygo-game-pages.md` — the part of it that only the pages with a board need: fonts, skins and scene pictures, sound and timers, how performance is measured, dragging, the mouse feedback of the game pages. Read it as well before working on such a page.
- `docs/mygo-verification.md` — results of the MyGo checks. Kept locally and not committed (listed in `.git/info/exclude`); never add it to git.
- The system overview and the API agreed with the server are in the `xiaoju` repository (`docs/architecture.md`, `docs/api.md`, files in `spec/`).

## Architecture in brief

- **Client core (`core/`, pure Go)** holds game state, clocks, the online protocol, per-page view data, codes instead of UI text (results, status codes, rank ids), the characters of move notation, and the skin catalogue (ids, names, the default, the user's choice). It contains no UI code, does not import MyGo and calls no platform API; storage, network and login SDKs are injected as interfaces. It works by snapshots plus notifications on one event queue (`docs/architecture.md` §6).
- **UI (`view/`)** draws from the core's view data and makes no rule decisions. It holds the design values and each skin's appearance, looked up by the skin id the core gives, and turns the core's codes into text. The page stack is MyGo's `ui.Router`; the core keeps no page stack and only notifies where to go. The directory is named `view` to avoid clashing with MyGo's `ui` package.
- **Packages** (names are final, `docs/architecture.md` §8; a new top-level directory or package needs approval):
  - `platform` (interfaces), `platform/native` (real implementations; `nearby` is the native module, Swift and Kotlin, that finds Wi-Fi rooms by mDNS; `mdns` does it in Go for Windows and Linux), `platform/mock` (fakes).
  - `core` (the entry point: queue, snapshots, notifications) and one package per module: `board`, `account`, `settings`, `mode`, `match`, `room`, `conn`, `local`, `online`, `chat`, `lan`, `record`, and `protocol` (hand-written protocol types).
  - `engine` — the engine for games against the computer; it runs in the client.
  - `view` (wiring of the core to the UI, router, toasts, sound and vibration), `view/theme`, `view/component`, `view/skin`, `view/page`.
  - `locales` (message catalogs), `assets` (images and fonts), `scripts`, `spec` (copied from `xiaoju`).
- **Tests that enforce the structure:** `core/deps_test.go` (the import rules of §8), `core/scenario_test.go` (scenarios across modules, with a fake server and a fake clock), `view/rules_test.go` (fails when a file in `view/page`, `view/component` or `view/skin` reads `runtime.GOOS` or holds a colour literal), `scripts/api_test.go` (fails when `spec/` differs from the checksums in `scripts/api.sum`).
- **The rule package** is `github.com/nova-digital-tech/xiaoju-core/rules`. Until `xiaoju-core` has a tag, require it by a commit on its `main`, never one on an issue branch: `go get github.com/nova-digital-tech/xiaoju-core@<commit>`. Server and client require the same commit; a change of it in one repository is reported so the other follows. Set `GOPRIVATE=github.com/nova-digital-tech/*` when fetching modules. Tags are created by the project lead only.
- **The protocol**, the OpenAPI file and status codes are owned by the `xiaoju` repository; this repository copies them into `spec/` with `scripts/sync_api.go` and never edits them by hand.
- **MyGo is in beta:** the version is pinned in `go.mod`. After changing it, run the checks of `docs/architecture.md` §5 again.
- **Copy** for the three languages (简体, English, 繁體) is in the catalogs in `locales/`, source language 简体. The language choice belongs to the UI (MyGo stores it), not to the core's settings.
- **Entry point and configuration:** `main.go` builds the platform implementations, the core and the UI, and opens the window. `mygo.json` is MyGo's packaging configuration and keeps that name. The server address is written in at build time (`main.serverURL`, through `MYGO_LDFLAGS`, which the Makefile sets from `SERVER`, or from `PRODUCTION` for `make release`); `mygo dev` on a desktop builds without those flags, so there the address comes from `XIAOJU_SERVER_URL`. The code has no default address. Where the rest of the app's runtime configuration lives (the WeChat and QQ app ids and the like) is not decided.

## Design values

`view/theme` holds the colours, text styles, spacing, radii and shadows. `tokens_gen.go` is generated from `view/theme/tokens.json`, a copy of the Design System's `project/tokens.json`; never edit the generated file. A value changes in the visual spec first (`materials/design/ui/视觉V1.0.md` in the workspace), then in the Design System, then here by replacing `tokens.json` and regenerating. UI code takes colours and sizes from this package and writes no literal of its own. How each page looks is defined by `materials/design/ui/v1.0.html`. The size and states of each component are in chapter 三 of the visual spec.

The originals of the images and fonts are in the workspace at `materials/design/ui/assets`. Copy a file into `assets/` only when it is needed, then commit the copy.

## Shared rules

- Documents are written in English, as this repository is public. `README.zh-CN.md` is the Chinese copy of `README.md`: change both together. File and directory names are English. Code comments and commit messages are in English.
- Paths under `materials/`, and `TODO.md`, are in the owner's workspace outside this repository, and are not public. Open items are tracked in `TODO.md` at the workspace root; do not copy that list into the repository.
- Third-party packages are allowed, but ask before adding each one.
- Commit messages and pull request descriptions carry no attribution lines (`Co-Authored-By`, "Generated with" and the like). History on `main` is linear: merge by rebase or squash, never with a merge commit.
- Scripts go in the top-level `scripts/` directory (`xiaoju` repository, `docs/architecture.md` §7, rule 12, where the rules shared by the three repositories are).
- New logic has tests.
- Feature scope and interaction are defined by the product document (in the workspace, outside this repository: `materials/design/docs/小J对弈_产品整体功能架构_V1.0.md`). Sections marked 待讨论 or 待定 in `docs/` are not decided; do not fill them in or decide them silently.
