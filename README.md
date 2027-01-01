# xiaoju-clients

English | [简体中文](README.zh-CN.md)

The client of 「小J对弈」 (Xiao J Chess): Chinese chess (xiangqi) and jieqi (揭棋). Written in Go with the native UI of [MyGo](https://github.com/egoist/mygo); one code base runs on Android, iOS, Windows, macOS and Linux.

> **Readable, not yet buildable from outside.** This repository depends on the rule package `xiaoju-core`, and online play needs the server `xiaoju`. Neither is public at present. Without access to them, `go build` fails when it fetches the dependencies.

## Documents

| Document | Contents |
|---|---|
| `docs/architecture.md` | Client architecture: the stack, the split between core and UI, constraints, log-in per platform |
| `docs/mygo-usage.md` | How this repository writes MyGo UI: layout, signals, styles, shared components, adding a page, tests, pitfalls |
| `docs/mygo-game-pages.md` | The same for the pages with a board: fonts, skins, scene pictures, sound, performance, dragging, mouse feedback |

The agreement with the server is in `spec/` (the online protocol, the HTTP API, status codes). The `xiaoju` repository owns it; the files here are a copy. The overview of the whole system is in the `xiaoju` repository's `docs` (not public).

## Related repositories

| Repository | Contents |
|---|---|
| `xiaoju` | The server, and the owner of the online protocol, the API definition and the status codes (not public) |
| `xiaoju-core` | Go code shared by server and client; the rule package is in it (not public) |

## What the app does

- **First run.** A welcome page: log in with a phone code (mainland China or Singapore numbers), or skip registration, pick a name and an avatar, and go straight to the home page.
- **Without an account.** Games against the computer, Wi-Fi play with a friend nearby, and the records kept on the device. Other features ask for a log-in when opened.
- **Xiangqi and jieqi.** Each has its own page with rated and free games. The mode page shows the rank or the placement progress and the rules; matching can be cancelled. An online game has both clocks, the captured pieces, draw and takeback requests and the connection status; the result shows the rating change, and a rematch is one tap away.
- **Playing a friend.** A switch at the top chooses online or Wi-Fi (Wi-Fi by default without an account).
  - Wi-Fi play does not go through the server. Both devices join the same Wi-Fi; one creates a room, optionally with a 4-digit password, and the other picks it from the nearby rooms, scans its code or types its address. After a disconnect the game waits 60 seconds, then is void.
  - Online, create a room (variant, side, time and move limits, and a handicap in xiangqi) or join one by its seven-digit number. The guest readies, the host starts; the host can change the settings or close the room before the game, and a rematch returns to the room.
- **Chat.** Quick phrases in every online game, and free text of up to 50 characters in friend games. The opponent can be blocked, and reported in rated and free games. Tapping an avatar opens the player card with rank and record.
- **Against the computer.** Choose the level, the side (or random) and whether to play on the clock; tap the computer's pieces to give a handicap. The game has both clocks, the captured pieces, a menu (takeback, restart, settings, resign, leave), the board settings and the move sound.
- **Account and settings.** The avatar on the home page opens the account menu: profile, name and avatar, bindings, settings, log-out. Settings hold the UI language, the board skin, the move sound and the board coordinates.
- **Simulation** (needs an account). Drag pieces to set up a position (with undo, and FEN paste); once it passes the check, play both sides on the same board, step back, change a move, or try lines in a sandbox. Progress is saved as a draft on the device. The sandbox also opens from xiangqi games against the computer and online.
- **Records.** The last 20 finished games on the device, replayed move by move, with free analysis from any position. Logged-in users can save a game from the result or the replay, then view, rename and delete saved games, grouped by month and searchable, import a PGN file of one game or several, and export one game, the selected ones or all.

## Running it locally

The commands come from the Makefile, which is written for macOS; the work is done by MyGo's command-line tool (`go tool mygo`, pinned in `go.mod`). Follow the steps in order.

### 1. Prepare

You need Go 1.27.5 or later, Docker (for the server's databases), and GitHub access to the private repository `xiaoju-core`. The server is in the `xiaoju` repository; clone it too.

```bash
export GOPRIVATE='github.com/nova-digital-tech/*'   # private modules skip the public proxy
make doctor                                         # which platforms this machine can build
```

To run on the Mac only, `make doctor` needs a tick on `go` and `macOS`. The iOS simulator also needs `xcode` and `ios sdk`; the Android emulator also needs `android`, `ndk` and `jdk`. The lines marked "optional", and the signing and profile lines, matter only for packaging.

### 2. Start the server

Logging in needs the server. In the `xiaoju` repository:

```bash
make up     # start PostgreSQL and Redis
make run    # start the server in this terminal; Ctrl-C stops it
```

It is ready when the log shows `serving addr=[::]:8080`; `curl -i http://localhost:8080/healthz` returns 200. The local SMS provider is a fake that sends nothing: the code is the last six digits of the phone number.

### 3. Start the client

In another terminal, in this repository, pick the platform. Several can run at once, one terminal each. For every command: the app is open when `Watching for changes` appears, and Ctrl-C stops it.

`make devices` lists the simulators, emulators and devices this machine can use, and whether each is running (`booted` / `shutdown`).

#### macOS (this machine)

```bash
make dev                    # UI language as chosen in the app, or the system's if none was chosen
make dev LOCALE=zh-Hans     # Simplified Chinese for this run
```

- The app opens a window on the desktop. Closing the window also ends `make dev`.
- Without an Apple development certificate the app is ad-hoc signed, and macOS asks again for permissions and the keychain after every rebuild.

#### iOS simulator

Needs Xcode and its iOS simulators (the `xcode`, `ios sdk` and `simulators` lines of `make doctor`).

```bash
open -a DeviceHub                       # the simulators' window
make dev-ios                            # the one already booted; the simulator's system language if none was chosen
make dev-ios LOCALE=zh-Hans             # Simplified Chinese for this run
make dev-ios DEVICE='iPhone 18 Pro'     # a named one, booted if it is not; names come from make devices
```

- `make dev-ios` installs and runs the app in the simulator but does not open the simulator's window, so open DeviceHub first and select that device. From Xcode 27 the simulators are shown by DeviceHub, which ships with Xcode, and there is no Simulator app; with an older Xcode use `open -a Simulator`.
- The simulator shares the Mac's network, so the server address is `ws://localhost:8080/ws`.
- To try Chinese input, add the keyboard in the simulator first: Settings → General → Keyboard → Keyboards → Add New Keyboard → Chinese, Simplified. With the Mac's keyboard connected, no on-screen keyboard appears and the Mac's input method is used.

#### Android emulator

Needs the Android SDK, NDK, a JDK and at least one emulator (the `android`, `ndk`, `jdk` and `emulators` lines of `make doctor`).

```bash
make dev-android DEVICE=Medium_Phone_API_37.0                  # names come from make devices
make dev-android                                               # DEVICE may be left out when one is already running
make dev-android DEVICE=Medium_Phone_API_37.0 LOCALE=zh-Hans   # Simplified Chinese for this run
```

- With no emulator running, `DEVICE` is required; the command boots it and waits. The emulator keeps running after `make dev-android` ends.
- Inside the emulator `localhost` is the emulator itself and the Mac is `10.0.2.2`, so the default server address is `ws://10.0.2.2:8080/ws`. There is nothing to change.
- The first build takes a few minutes; later ones are much faster.

#### Real devices and Windows

- **iPhone and Android phones.** In `make devices`, the rows whose `KIND` is `device` are the connected phones; name one with `DEVICE=<name>`. A phone cannot reach the Mac's `localhost`, so give the Mac's address on the local network with `SERVER`, for example `make dev-ios DEVICE='<phone name>' SERVER=ws://192.168.1.20:8080/ws`. An iPhone also needs an Apple development certificate and a provisioning profile (the `signing` and `profiles` lines of `make doctor`).
- **Windows.** There is no `dev` command. Build the package on the Mac with `make build-windows SERVER=…` (see "Packaging" below) and run it on a Windows machine.

#### Linux (OrbStack)

There is no `dev` command. Build the Linux package on the Mac, install it in an Ubuntu machine of OrbStack, and watch it over remote desktop. An OrbStack machine has no GPU, so MyGo draws on the CPU and the frame rate means nothing.

```bash
orb create ubuntu:noble xiaoju-linux
orb -m xiaoju-linux sudo apt-get install -y --no-install-recommends \
  xfce4 xfce4-terminal xorgxrdp xrdp dbus-x11 fcitx5 fcitx5-chinese-addons \
  fcitx5-frontend-gtk4 im-config fonts-noto-cjk libgtk-4-1
make build-linux SERVER=ws://host.orb.internal:8080/ws          # the Mac, as the machine sees it
orb -m xiaoju-linux sudo apt install -y ./build/linux-arm64/xiaoju_0.1.0_arm64.deb
orb -m xiaoju-linux sudo passwd $USER                          # the password for the remote desktop log-in
```

- In the machine's `~/.xsession` write `export GTK_IM_MODULE=fcitx XMODIFIERS=@im=fcitx`, `fcitx5 -d --replace` and `exec startxfce4`.
- Connect with the Mac's Windows App to the IP that `orb list` gives (it does not accept the `.orb.local` names, and Windows App must be allowed under Privacy & Security → Local Network). The user name is the Mac's user name.
- The app is under Games → 小J对弈, or run `/opt/xiaoju/xiaoju` in a terminal.
- To switch to Pinyin: Ctrl+Space is taken by the Mac, so in `~/.config/fcitx5/config` set `[Hotkey/TriggerKeys]` to `F9` and, under `[Behavior]`, `ActiveByDefault=True`.
- Do not start the app with `orb -m xiaoju-linux …`: OrbStack carries the Mac's proxy (`HTTP_PROXY`) in, and requests through the proxy cannot reach the server on the Mac (502). Starting it from the remote desktop avoids this.
- Remote desktop carries no sound, so the move sound cannot be heard here. The machine has no keychain, so the log-in credentials go to a file in the app's data directory, which makes it the place to test that path.

#### Another language

The UI language follows the system by default, and in a simulator the simulator's own system language; once a language is chosen in the app's settings, that one is used. All three `dev` commands take `LOCALE=<language>` to change the language for one run only: `zh-Hans`, `en` or `zh-Hant`. It wins over the language chosen in the settings, and a choice made in the settings during that run is not saved.

`LOCALE` hands the environment variable `MYGO_LOCALE` to the app. Setting the variable directly also works, but differs by platform, so `LOCALE` is recommended:

| Platform | The same with an environment variable |
|---|---|
| macOS | `MYGO_LOCALE=zh-Hans make dev` |
| iOS simulator | `SIMCTL_CHILD_MYGO_LOCALE=zh-Hans make dev-ios`. A variable of the terminal does not reach the simulator without the `SIMCTL_CHILD_` prefix; `MYGO_LOCALE=…` alone does nothing |
| Android emulator | No environment variable form; use `LOCALE` |

#### Another server

All three `dev` commands take `SERVER=<address>`, for example `make dev SERVER=ws://192.168.1.20:8080/ws`.

### 4. Change the code

All three `dev` commands reload: after a save the app is rebuilt and restarted. Before committing, run:

```bash
make check        # gofmt, go vet, MyGo's checks of the UI code and of the three languages' copy
make test         # go test ./...
```

The tests of the core and the engine bring their own fake server and fake clock, so `xiaoju` need not be running. Read `docs/mygo-usage.md` before writing UI code.

### 5. Finish

Ctrl-C in both terminals. Stop the databases with `make down` in the `xiaoju` repository; the data is kept.

### Packaging

The output goes to `build/`. The server address is written into the package at build time and cannot be changed after release.

**Release packages** are built with `make release`. The address is fixed: `PRODUCTION` in the `Makefile` (`wss://api.xiaoj.space/ws`). `VERSION` is required, and `SERVER` is refused:

```bash
make release VERSION=1.0.0           # all five platforms
make release-macos VERSION=1.0.0     # one platform; also release-windows, release-linux, release-android, release-ios
```

`mygo.json` names no Android keystore (`android.keystore`), so on a developer's machine `make release` and `make release-android` fail, to keep a package signed with the debug key from passing as a release. Build the other platforms one by one there.

**Releases are made by GitHub Actions** (`.github/workflows/release.yml`). Pushing a tag `vX.Y.Z` builds that version of the macOS disk image (one for Intel and Apple silicon), the Windows installers (x64 and ARM64), the Linux packages and the Android packages (an `.apk` for ARM64 phones, and an `.apk` for every processor), and uploads them to a draft release of the same name, which a person then checks and publishes. The `.aab`, which only Google Play takes, is not among them: start the workflow by hand from the tag (Actions, Release, Run workflow, choose the tag) and it builds that file alone and leaves it with the run for 30 days. The files are named `xiaoju-<version>-<system>-<processor>`, as `xiaoju-1.0.0-android-arm64.apk`; a `.deb` and an `.rpm` keep the names their formats give them. The version is the tag's; `mygo.json` is not changed for a release. The Android packages are signed with the release key, which is kept in the repository's `release` environment and added to the build there only. The macOS app is signed with a certificate of our own making, kept there too, until there is a Developer ID from Apple: macOS stops it the first time it is opened on another Mac, and its user allows it under System Settings, Privacy & Security, Open Anyway. iOS is not built by it yet. The top of the workflow file lists the secrets and variables it needs.

**Packages for another server** are built with `make build-*`. `SERVER` is required and has no default; `VERSION` is optional and falls back to the version in `mygo.json`:

```bash
make build-macos   SERVER=wss://<host>/ws VERSION=1.0.0   # .app and .dmg
make build-windows SERVER=wss://<host>/ws                 # .exe for x64 and ARM
make build-linux   SERVER=wss://<host>/ws                 # .deb, .rpm and .tar.gz for x86-64 and ARM
make build-android SERVER=wss://<host>/ws                 # .apk and .aab, for every processor
make build-android-arm64 SERVER=wss://<host>/ws           # the same for ARM64 phones alone, a third of the size
make build-ios     SERVER=wss://<host>/ws                 # .ipa
make build-all     SERVER=wss://<host>/ws                 # the five above
make clean                                                # delete build/ and .mygo/
```

All five packages are built on a Mac; the Windows and Linux ones are cross-compiled, and Windows and Linux machines are only for installing and testing. Each platform also needs:

| Platform | What else it needs |
|---|---|
| macOS | A Developer ID certificate to run on other Macs; without one the app is ad-hoc signed and runs on this Mac only |
| Windows | NSIS for the installer (`brew install makensis`); without it only the `.exe` is built |
| Linux | Nothing more. The target machine needs GTK 4.14 or later (Ubuntu 24.04, Debian 13, Fedora 40 onwards); the package depends on GTK only. Without a system keychain (Secret Service) the log-in credentials are stored in a plain file in the app's data directory |
| Android | Without a keystore the debug key signs, which is good for installing and testing yourself only |
| iOS | The team's distribution certificate and provisioning profile, or the build fails |

### Other commands

```bash
go test ./core/ -run TestOnline          # only the online game's tests
go generate ./view/theme                 # regenerate tokens_gen.go after tokens.json changes
go tool mygo generate                    # regenerate catalog_gen.go after locales/*.json changes
go tool mygo i18n check                  # check the three languages' copy against each other
go run scripts/sync_api.go -ref <commit> # copy spec/ from xiaoju and update scripts/api.sum
go run scripts/font_subset.go            # rebuild the font subsets in assets/fonts after the copy changes
```

`spec/` is written by `sync_api.go` and never edited by hand; `go test ./scripts/` fails when it differs from `scripts/api.sum`.

## Status

Built so far: the design values (`view/theme`, generated from `tokens.json`); the platform interfaces and the real platform adapters (`platform`, `platform/native`); the client core (`core/`: accounts, settings, mode information, matching, friend rooms, local games, online games of xiangqi and jieqi, records, chat, and the room and referee of Wi-Fi play); the engine for games against the computer (`engine`); the entry point (`main.go`, `mygo.json`); and the UI: the wiring of the core to the UI (`view`), the shared components and the board (`view/component`), the looks of the two skins (`view/skin`), the copy in three languages (`locales`), the images and fonts (`assets`), and these pages (`view/page`): start, welcome, log-in, name and avatar, home with its account menu, profile, bindings, settings, the settings of a game against the computer, the game against the computer, xiangqi, jieqi, mode and matching, the online game, playing a friend, nearby rooms, joining a Wi-Fi room, the friend room, chat and the player card, free setup and the simulation, the sandbox, records and replay, and saved games; also the rank badges and the setup board (`view/component`), and the move sound and piece voices (`view`).

## Licence

The code is released under the [MIT licence](LICENSE).

The images, sounds and voices under `assets/` (logo, backgrounds, avatars, icons, the move sound, the piece voices) are outside the MIT licence, with all rights reserved; so are the name 「小J对弈」 and its logo. The fonts in `assets/fonts/` are each under their own SIL Open Font License, whose text is in that directory. See [assets/LICENSE.md](assets/LICENSE.md).
