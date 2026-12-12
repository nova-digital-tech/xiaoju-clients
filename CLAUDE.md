# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repository is

The client of 「小J对弈」 (a Chinese chess product: xiangqi and jieqi/揭棋) for Android, iOS, Windows and macOS, written in Go with the native UI of MyGo (`github.com/egoist/mygo`). No code exists yet.

## Documents

- `docs/architecture.md` — client architecture: stack, the split between core and UI, constraints, login per platform, the checks to run before development.
- `docs/mygo-verification.md` — results of the MyGo checks. Kept locally and not committed (listed in `.git/info/exclude`); never add it to git.
- The system overview and the API agreed with the server are in the `xiaoju` repository (`docs/architecture.md`, `docs/api.md`, files in `api/`).

## Architecture in brief

- **Client core (pure Go)** holds game state, clocks, the online protocol, per-page view data, copy keys for three UI languages (简体, English, 繁體), design values and skin definitions. It contains no UI code and calls no platform API; storage, network and login SDKs are injected as interfaces.
- **UI** is MyGo's GPU-drawn native UI, one code base for the four platforms. It draws from the core's view data and makes no rule decisions.
- The rule package lives in the `xiaoju-core` repository (`github.com/nova-digital-tech/xiaoju-core/rules`).
- The protocol, the OpenAPI file and status codes are owned by the `xiaoju` repository; this repository copies them and never edits them by hand.
- MyGo is in beta: pin the version, and the checks in `docs/architecture.md` §5 come before feature work.
- Layout (`docs/architecture.md` §8): `core/` (pure Go, must not import MyGo; a test checks this), `view/` (UI on MyGo; named `view` to avoid clashing with MyGo's `ui` package), `platform/` (implements the interfaces in `core/port`; native modules under `platform/modules`), `assets/` (embedded), `resources/` (app icon), `api/` (copied from `xiaoju`). One Go module for the whole repository.
- Assets: the originals are in the workspace at `materials/design/ui/assets`. Copy a file into `assets/` only when it is needed, then commit the copy.
- `mygo.json` is MyGo's packaging configuration and keeps that name. Where the app's runtime configuration lives is not decided.
- `docs/architecture.md` §6–7 (structure of the core and of the UI) are still under discussion; do not treat the sub-directories of `core/` and `view/` as final.

## Shared rules

- Documents are written in Chinese; keep edits in Chinese and match their tone. File and directory names are English.
- Third-party packages are allowed, but ask before adding each one.
- Feature scope and interaction are defined by the product document (in the workspace, outside this repository: `materials/design/docs/小J对弈_产品整体功能架构_V1.0.md`). Sections marked 待讨论 or 待定 in `docs/` are not decided; do not fill them in or decide them silently.
- Open items are tracked in `TODO.md` at the workspace root, outside this repository. Do not copy that list into the repository.
