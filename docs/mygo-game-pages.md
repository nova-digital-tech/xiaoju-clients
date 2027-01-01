# MyGo usage: the game pages

The part of [`mygo-usage.md`](mygo-usage.md) that only the pages with a board need: fonts and text on the canvas, skins and scene pictures, sound and timers, how performance is measured, pointer and dragging, and the mouse feedback of the game pages. Read `mygo-usage.md` first; the rule for adding a line there holds here too.

## 1. Fonts, the board and dragging


The ways of writing in this section come from the technical verification sample (`spike/mygo-verify/main.go` in the workspace) and have been verified on three platforms. The sample is only for verification: follow its ways of writing, but do not copy its structure, and do not hard-code colours as it does.

**Fonts**

- The subsets of the Kai and Song fonts are in `assets/fonts/` (TrueType), registered by `view/component/font.go` when the program starts (`ui.RegisterFont`). Which font family maps to which registered name is written only in that one place.
- A subset holds only the characters in the three catalogs, the characters in the strings of the UI code (`view/`) (the pieces, 楚河漢界 (the river text on the board), the coordinate numbers), and English letters, digits and punctuation; it is generated from the original fonts by `go run scripts/font_subset.go`. After a catalog changes, generate again: `scripts/fonts_test.go` fails when the copy has a character outside the subset. Characters typed by users (nicknames, chat, names of saved games) are not included; the system font fills them in.
- Use: text styles go through `component.TextStyle`, which already carries the font family; characters that are not in a text style (the pieces, 楚河漢界) use `component.Font(theme.FamilyKai)`. Characters the font does not have are filled in by the system font, and no boxes appear.
- LXGW WenKai (霞鹜文楷) cannot keep its original name when packaged into an application, so the generating script changes the file name and the name inside the font to XJ Kai; the glyphs are untouched. The two licence texts are carried into every platform's installation package by `resources` in `mygo.json`.

**Writing text on the canvas**

```go
l := ui.ShapeText("帥", s.Of(component.Font(theme.FamilyKai), s.FontSize(size)), 0) // 0 means no wrapping
p.Text(l, cx-l.Width/2, cy-l.Height/2, colour)                        // centred
```

Shaped text can be drawn again and again. Shape the same character at the same font size only once, store it and reuse it; do not shape it for every piece in every frame.

**Skins**

- The current skin is the signal `App.Skin` (`*skin.Skin`); all the colours of the game page come from it, not from `view/theme`. A part that a skin does not have is the zero value, transparent; just draw it, with no need to check which skin it is. `view/skin` only does the combining; the colour values are all in `view/theme`, with the same names as in the Design System's `tokens.json` (the entries that begin with `game-`, `board-`, `piece-`, `chunxiao-`; those with `shanting` or `chunxiao` in the name belong to that skin only, and those without have one value for each of the two skins, taken from `theme.Skins[id]`), and `view/rules_test.go` checks this. The scene of 山亭夜弈 (Night Game in the Mountain Pavilion) is the background picture `assets/bg-game-pavilion.jpg`, which is `Scene.Picture` in the skin; 海棠春晓 (Crabapple at Spring Dawn) also has a landscape picture for wide windows, `Scene.Wide`, used instead in the three-column layout and filling the window. The board of 海棠春晓 is porcelain (`Board.Porcelain`), in the vertical layout the two players' name plates are above and below the board (`Skin.Stacked`), and its overlays have their own look (`Overlay.Own`: buttons, panels and confirm dialogs in the game page use `component.SkinButton`, `SkinSheet`, `Confirm.Look`, while pages without a board still use `PrimaryButton`, `Sheet`). The size of the board is also given by the skin, so pass the skin in when computing the board's position (`component.BoardGrid`, `BoardAspect`).
- In a style: `s.Dynamic(func() s.Attr { return s.Background(sk.Get().Overlay.Face) })`.
- Reading a signal in `Draw` registers no dependency, so a change of skin does not repaint by itself. Use `Peek()` inside, and write a separate `ui.Effect(func() { sk.Get(); board.Repaint() })`. For an example see `view/skin_test.go`.
- To draw the background under the phone's status bar and bottom bar: an absolutely positioned box whose four insets are the negative values of `SafeArea` (see `page.scene`).

**The scene pictures of a skin**

- `skin.Picture` keeps only the embedded JPEG, and calls `Bitmap()` to decode only when it is to be drawn, not at start-up. It holds only a weak reference itself: whoever shows the picture holds it, the garbage collector takes it once nobody holds it, and it is decoded again when used again.
- The game pages share `scenes` in the `page` package, which keeps only the pictures the current skin has shown (portrait, landscape). A page must not keep them itself: the router caches the pages left.
- The skin preview on the settings page does not decode the scene picture; it uses a separate small picture, `Scene.Preview` (`assets/bg-preview-*.jpg`, 360×320, a middle section of the portrait picture; how it is made is written in `assets/assets.go`). When a scene picture changes it must be generated again, and `TestPreviews` of `view/skin` compares the two. The settings page holds the small pictures of both skins at once, so it uses `r.KeepAlive(false)` and the whole page is dropped after leaving.
- **Drawing a scene neither decodes nor waits for decoding.** Decoding one scene picture takes 11 to 20 milliseconds, and a frame does not have that much time. `sceneView.picture()` returns at once: if the picture is in the cache it uses the picture; if not, it first draws the "rough picture" of this picture (`Scene.Rough`, `Scene.WideRough`, `assets/bg-low-*.jpg`, the whole scene scaled down to a quarter of the width, decoded in under 1 millisecond) and at the same time lets another goroutine decode. When decoding is done, it goes back to the main thread with `c.Post`, puts the picture into `scenes`, then changes the signal `sceneArrived`, and the page repaints with the real picture. The positions of the board and the name plates do not change. On the main thread use only `Picture.Ready()` (no decoding, no waiting); `Picture.Load()` blocks and is called only in another goroutine.
- A picture has four states: already in the cache; being decoded (`scenes.loading`; at most one goroutine for the same picture at a time, and repeated repaints or repeated window resizes start no more); decoding failed (`scenes.failed`; not retried every frame, `PrepareScene` tries once more the next time the user comes near a board page); not asked for yet.
- Preparing ahead: after the home page has rested for 0.4 seconds (`homeRest`), one picture is prepared, for the current skin and for the layout the board page will use, so that when the user goes straight from the home page into the simulation, a game against the computer or the records, the picture is already there. `page.PrepareScene` is also called on reaching the mode page, the matching page, the room page, the lists of saved games and of records, and the game page itself. On the desktop the portrait or landscape picture is chosen by the board window size the user saved. Two skins or two orientations are never prepared at the same time.
- That preparation on the home page is a delay that can be cancelled: it is cancelled on leaving the home page, the 0.4 seconds are counted again on coming back, and at most one is waiting at a time. When the time comes, if a memory warning was received in the meantime (`memoryWarnings` changed), or the application is in the background, or the window cannot be seen, it is not done: nobody wants this picture, and it will be loaded on demand when a board page is really entered.
- When a background decode comes back it must be checked: if `scenes.gen` has changed (a memory warning, a change of skin) the result is dropped and not put into the cache; a page still showing asks again by itself when it repaints. The callback only writes the cache and the signal and does not touch the page, so it does not matter if the page has already been left.
- When a picture is shown scaled to less than half, the drawing holds only the scaled-down copy and does not keep the original for you; store a `*ui.Bitmap` yourself.
- Do not use `ReleasePixels` on a scene picture: MyGo releases the texture in the graphics card after the window has been still for 2 seconds, and if the pixels were gone too, every later repaint would first have to decode again, and a move would stutter.
- When a phone is short of memory, `OnMemoryWarning` in `main.go` calls `view.ReleaseMemory`: it releases the scene pictures that no page is showing (`page.ForgetScenes`) and the decoded piece voices. A picture being shown is held by the drawing itself and is not affected.

**Sound, timers and resources at start-up**

- The piece voice has two layers. The resources belong to the whole application: `voiceBank` decodes the lines one by one in the background, with check, checkmate, stalemate and capture first, and holds no lock while decoding; a move takes only what is already decoded, a line not yet decoded is not spoken for this move and is not made up later; leaving a game does not drop the resources. The playing state belongs to one game: `voicer` remembers the move just lifted, the line waiting to be played (60 milliseconds after the piece lands) and the time of the last move; `voices.clear()` clears all of these and stops the line being played.
- When to clear: on leaving a page with a board, when the game changes on the same page (a game against the computer starts again, a game is closed, the id of an online game changes), and when the voice or the move sound is turned off. This is written in the several `Watch` calls in `view/view.go`. The end of a game itself does not clear, and checkmate and check play to the end as usual; overlays such as the menu and confirm dialogs do not clear either.
- The simulation stays on one page from setting up, starting and restarting to the end, and the route does not change, so it watches the `Study` snapshot as well: clear when `Active` or `Playing` changes, or when the main line goes from having moves to empty (`Total` returns to zero, which only restarting does; going back to the first move, stepping back and forth, and playing another move instead do not). The sandbox watches the `Sandbox` snapshot: clear when it opens, closes or resets (the tried moves go from some to none). Do not use `Ply == 0` to detect restarting.
- `voiceBank` has only one goroutine decoding at a time. On a memory warning `forget()` invalidates it at once, but it exits only after finishing the line in hand; a `prepare()` that comes in the meantime only notes "wanted again", and the goroutine starts a new round as it exits. If nobody asks again after `forget()`, it does not reload by itself.
- A voice line that cannot be read or decoded is skipped and counted: `settled()` means this round has ended (including the number of failures), and `ready()` is true only when all succeeded. To wait for loading to end, wait for `settled()`; waiting for `ready()` never ends when there is a bad file. Failed ones are not retried on every move; they are loaded again only after `forget()`.
- `audio.DecodeSound` and `ui.DecodeBitmap` are both only computations on bytes, and MyGo's documents state that they can be called on any goroutine; changing signals and touching pages is still done only on the main thread.
- The move sound, the countdown sound and the refusal sound take less than 0.3 milliseconds to decode the first time, and are still decoded at their first play.
- The UI refresh of the game clock uses `page.ticker`: a place that changes with time calls `tick.now()` when it computes; there is a timer only while somebody reads, and when nobody reads (no time limit, already ended, the clock not running) it stops at the next beat. It only looks after the UI: the real timing is in the core and the server, and goes on as usual while the page cannot be seen. Whether a page "can be seen" is decided in one place by `Env.seen()`, and all three conditions must hold: the router is showing this page (`Env.Shown`, that is `Route.Active`, false when another page covers it), the window is not hidden as a whole (`c.WindowHidden()`), and the application is in the foreground (`Env.Away`). While it cannot be seen, no timer is set and no binding is triggered; when it is seen again it recomputes once at once from the time then, and does not run each missed beat. A menu or a confirm dialog covering the board does not count as not seen. Do not write a `c.After` that loops from the start any more.
- These three states are three different things: a phone going to the background is notified by `mygo.Power.OnSuspend` / `OnResume`, and the window does not necessarily report hidden at the same time, so it is registered once in `view.New` and goes back to the main thread through `a.post` to change `Env.Away`; `Env.Suspends` (the number of times it went to the background, which the autoplay of a replay relies on to pause) stays as before. Do not poll, and do not register again in a page.
- The tick and the vibration of the last ten seconds (`countdown`, `view/page/plate.go`) also look at `Env.seen()`: while the page cannot be seen, there is no sound and no vibration even when a new game snapshot arrives, and the game state updates as usual; after it is seen again nothing is made up, and each second after that goes as usual.
- No pictures are decoded in package-level variables: the avatars and the WeChat and QQ icons use `sync.OnceValue` and are decoded when first shown. The fonts, the logo and the line icons needed for the first screen are still prepared at initialisation.
- The size and position of the desktop window (`view/window.go`) are written only when they differ from what was last saved; a failed write does not count as saved, and it is written again the next time a board page is left. Only when data was read, or "nothing there" was read (`platform.ErrNotFound`), or what was read is not a size, is the result remembered and not read again; other errors are treated as temporary faults, and it is read again next time. When reading fails the board window opens at the default size, and it is not written back unless the user has changed it, so that the default size does not overwrite what was saved before; it is written only after the user has adjusted it.

**How performance is measured, and the standards**

- For the cost of decoding see `go test ./view -bench 'Decode|FirstMove' -benchmem`: a scene picture 11 to 20 milliseconds and 7 to 9 MB; a preview picture and a rough picture about 1 millisecond and under 1 MB; the voice cost of one move on the main thread under 1 microsecond.
- `BenchmarkFirstMove` has three kinds: `first-of-a-game` (a brand-new voice bank and playing state; look at `main-ns/op`, which is the main thread's part; `ns/op` includes waiting for the background task to finish), `lines-not-ready` (the background is decoding), `lines-ready` (everything decoded); for the cost of a full decode see `BenchmarkDecode/voices-all`. A benchmark that starts a background task must use a controllable decoder in every round and wait for it to end (`settleBank`); it is not left for the next round, and hiding the log is not relied on.
- "Not waiting" is not tested by timing but with a stuck decoder: while decoding is not let through, the page still produces frames (`TestBoardPagesNeverWaitForTheScene`, `TestFirstMoveDoesNotWait`). Timing depends on the machine and is not written into assertions.
- For timers use `tt.Timers()`, for bindings `tt.Stats().Bindings`: both should be 0 when the home page is still, in a game without a time limit, after the end, and when the page cannot be seen (`view/clock_timer_test.go`).
- A cold-start measurement must first release the caches and confirm that decoding really happened again: two `runtime.GC()` calls after `ReleaseMemory()`, and in tests `Picture.Forget()` as well. Record the time of the first frame and the time the real picture is ready separately; do not count the frame that draws the rough picture as loading finished.
- All of these are results in the MyGo Tester, not frame rates on a real device.

**Drawing pictures and shadows**

- `p.Image(picture, rectangle, ui.Cover)` draws a bitmap or an SVG.
- `p.Shadow(rectangle, radius, x, y, blur, spread, colour)` is the same as the CSS box-shadow and draws only outside the rectangle.
- The centre of a radial gradient: `ui.RadialGradient{…, Center: ui.Point{X: 0.38, Y: 0.34}}`, as proportions within the rectangle.

**Pointer and dragging**

```go
ui.Box().Ref(&board).Label("棋盘").Draw(draw).OnPointer(func(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:   // pressed
	case ui.PointerMove:    // moved
	case ui.PointerRelease: // released
	case ui.PointerCancel:  // interrupted by the system; treat it as no move made
	}
})
```

- `ev.X` and `ev.Y` are coordinates relative to the element's own top-left corner. The rectangle `r` that `Draw` receives is in window coordinates, so add `r.X` and `r.Y` when drawing. Both places use the same function that computes the grid spacing; the rectangles passed in have different origins.
- The ground that does not move (the board and its lines) and the pieces that move are two elements stacked on each other, and only the pieces' element is redrawn during a drag.
- `board.Bounds()` gives the size of the element; when the data has changed but no signal notifies, repaint with `board.Repaint()`.
- Mouse and finger both go through this; they need not be written separately.

**Animation**

In `Draw`, take the time of this frame with `p.Now()` to compute positions, and while the animation has not ended call `p.AnimationFrame()` to ask for the next frame. Do not use `time.Now()`: tests cannot advance real time.

**Tests**

- `tt.Drag(start, end)` presses, moves and releases; to do them separately use `tt.Press(point, 0)`, `tt.MoveTo(point)`, `tt.Release(point)`. Coordinates are in the window; first take the board's rectangle with `tt.Find("棋盘")` and then convert.
- Releasing outside the board: give `tt.Drag` an end point outside the board.
- `tt.FrameRequested()` tells whether an animation in `Draw` is still moving; `tt.Animating()` only looks at style transitions and `ui.OnFrame`, and does not count `p.AnimationFrame()`.

## 2. Mouse feedback on the game pages (visual spec 3.6.2)


The pages with a board (game, simulation, sandbox, replay, saved game detail) and their panels. The parts are in `view/component/gamehover.go` and, for the board itself, `view/component/board_hover.go`; the numbers are in `view/theme/hover.go`, the colours the tokens `game-risk*`, `game-action-*`, `game-hover-*`, `mark-move-bed`, `mark-place*`, `game-chat-*`, which a page reads as `e.keys()` (`skin.Keys`). A page never writes its own hover style. What shows only, is disabled, or lies under a dialog answers nothing: no hand, no light, no sinking.

| What the key is | Inside `component.Key(onClick).Children(func() { … })` |
|---|---|
| A key with a face of its own (a drawn key, a button of a panel) | `component.KeyLit(radius)` as the last thing inside the face: lighter under the mouse, darker while pressed. `SkinButton`, `panels.choice` and the work keys have it |
| A key that is an icon alone (menu, chat, settings, close, back) | `component.IconLit(radius)` inside the face |
| A row (a menu's line, a move of the list, a line of 棋谱管理) | `component.RowLit()` first inside the key |
| 沙盘 and the like beside the board | `component.GoldEdge(radius)` inside the face: a gold edge, no growing. The key that opens a sandbox glows (`boardTool`): two `p.Shadow` under its face, still, and `component.GlowEdge(glow, radius)` for the stronger light under the mouse; nothing of it asks for frames |
| A quick phrase of the wide chat panel | `component.ActionLit(e.keys, radius)` inside the face: the skin's `game-action-hover` and `game-action-pressed`, with the light edge. 求和, 悔棋 and 重新开始 are keys with a face of their own (`KeyLit`) |
| What ends or destroys (认输, 退出, 举报, 结束模拟, 删除, a danger confirm) | `component.RiskLit(e.keys, radius)` inside the face, with `component.RiskOff()` on the face for when it is disabled and `theme.GameRiskText` for its ink: the skin's `game-risk*`, whatever the button's own colours. 返回原局 and 退出推演 destroy nothing and are plain keys |
| A player's avatar that opens the card | `component.AvatarFace(func() { the avatar })`, the one of the other pages: the warm light around it, smaller while pressed. The clocks stay outside the key |

- What is inside a key sinks with `component.Dip()`; colours change in 100 ms (`GameFeedback`, which is `Feedback` with the game pages' time). As off the game pages: no hover in a window that is not the active one, none from a finger, and with less motion nothing moves while the colours still change.
- **The board** (`component.Board`) answers the mouse by itself where it takes taps (a nil `onTap` shows only): a piece that can be picked rises (`theme.HoverPieceUp`, its shadow lower and darker) and the mouse is a hand; with a piece picked, a point it can go to grows over a jade bed and a piece it can take has its corners closer, darker and thicker. Which squares answer comes from the board data alone (`CanMove`, `Turn`, `Selected`, `Targets`): nothing is asked of the rules as the mouse moves, a move within one square draws nothing, and only the pieces' layer is drawn again. The selected piece, a flight and a drag come first. A drag lights only the points the picked piece can go to, and the mouse is the grabbing hand. New board data, a finger, the mouse leaving, and the window losing the keyboard clear what no longer holds.
- The editor (`component.NewEditor`) lights a piece of the box that is left, a piece that can be moved, and, with one picked, the empty points (what the core then places or refuses is unchanged); the half board of the handicap lights the pieces that can be given.
- The player card (`view/page/playercard.go`) opens from the plate: in a wide window it is as wide as the plate and goes on from its edge (B), in an upright one a card of its own points at the avatar (C). It is a `ui.DialogBase` without a scrim, placed by a `Placer` from the plate's `Bounds()`, so a press outside closes it and reaches nothing, and the plates with their clocks stay where they are. A key of the panel laid over the other player's plate (its `Bounds()`, from the same `Placer`) shows that player's card in its place. MyGo plays `s.Enter`/`s.Exit` on the dialog's panel only, with constants: what moves inside the panel follows a signal set in `ui.AfterFrame` (coming) and when `open` turns false (going), with a plain `ui.Animate` transition, and the panel's own `s.Exit` keeps it until that is over. B is uncovered so: a clipping box moves one way and the card inside it as far the other way.
- **A name the plate cuts** (`view/page/nick.go`). The name is a `ui.Text` with `s.SingleLine(true)`: MyGo ends it in "…" by the font's own measure, and `text.Truncated()` is the reader that says so (true from the frame after the layout). The whole name shows in a panel of `ui.AttachTo(text, …)` while the mouse has rested 400 ms on the key the name is in (`OnHover` with a `c.After` that leaving, a press and the cleanup cancel) or a finger long-presses that key (`OnLongPress`, the system's delay, 500 ms by default; MyGo then clicks nothing as the finger lifts). The handlers are on the key, never on the text: in beta.20 a text inside a key that hears the pointer (`OnHover`, `Tooltip`, `TooltipBase`) takes a finger's tap near its end from the key, and the card no longer opens there. A finger's lift is heard with `OnTouch`; a long press does not leave the key's hover.
- **The sandbox of a game** (`trial` in `view/page/sandbox.go`) is the game's own `component.GameBoard`: its data function returns the sandbox's board while the sandbox is on, and the tap goes to `Core.SandboxTap`. Going in changes no square, so nothing flies; coming back to a position that differs shows it at once. Only when the game is exactly one move ahead of the sandbox left at its start does that move fly, with its voice. What must outlast the sandbox stays mounted and is only hidden (`s.Opacity(0)` with `IgnoreInput` and `AccessHidden`): the wide chat panel keeps what is typed in it.
- In tests: `tt.MoveTo(point)` is the mouse, `tt.Cursor()` its shape; `tt.FingerDown`/`tt.FingerUp` a finger; `tt.SetWindowActive(false)` and `tt.SetPreferences(ui.Preferences{ReduceMotion: true})` the other two conditions; `tt.Compose(text, caret)` an input method composing. Compare pictures (after `prepared(t, tt)` on a page with a scene), or `tt.Stats().Painted` for "nothing is drawn again" (`BenchmarkBoardMouse`).

The names of the low-level parts without an appearance end in `Base` (`ui.ButtonBase`, `ui.TextInputBase`, `ui.CheckboxBase`, `ui.DialogBase`, `ui.ToastViewportBase`). Every appearance in this application is built from them; MyGo's finished parts that come with an appearance are not used.
