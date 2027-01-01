# MyGo usage summary

Read this file before writing UI code. It records the ways of writing MyGo that this repository already uses (`v1.0.0-beta.20`; `go.mod` decides the version), and each has an example in `view/`. When this file is enough, do not read MyGo's source.

For what this file does not have, look in this order:

1. The pages and components already in `view/`; write as they do.
2. MyGo's own documents, one file per topic; read only the one you need:
   `$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)/docs/ui/<topic>.md`
   (common ones: `layout` `styling` `text` `text-input` `image` `icon` `drawing` `scroll` `dialog` `overlays` `toast` `navigation` `transitions` `testing`; copy is in `docs/i18n.md`, one level up).
3. If that is still not enough, `grep` the source for the signature of that one function; do not read the whole file.

After using a way of writing that this file does not have and proving that it works, add a line or two to this file.

## 1. Basics

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

ui.Column().Style(s.Grow(1), s.Gap(theme.Space8)).Children(func() {
	ui.Text(locales.Slogan).Style(s.TextColor(theme.InkMuted))
	ui.Row().Style(s.Align(s.Center)).Children(func() { … })
})
```

- Elements are created inside the parent's `Children`, in the order of the calls; they are not assembled from return values. The containers are `ui.Column`, `ui.Row`, `ui.Box` and `ui.ScrollView`.
- A style is an `s.Attr`. `s.Of(…)` combines several into one variable for reuse (such as `rowLook`, `inputLook`). A later one overrides an earlier one, and `.Style` can be called more than once.
- A view function runs only once. Later changes come from signals, not from running it again.

## 2. Signals

| Form | Use |
|---|---|
| `ui.NewSignal(v)` | State of a comparable type. `Get()` reads and registers a dependency, `Peek()` only reads, `Set(v)`, `Update(func(T) T)` |
| `ui.NewSignalFunc(v, equal)` | Types that are not comparable (the core's snapshots). When `equal` is `nil`, every `Set` notifies |
| `ui.NewMemo(func() T)` | A value computed from signals; a page uses it to take the part it shows out of a snapshot |
| `ui.Effect(func())` | Runs again when a dependency changes; inside it, `ui.OnCleanup(f)` registers a cleanup |
| `ui.WatchFunc(compute, apply, nil)` | Use it, not `ui.Effect`, to set one signal from another: a `Set` inside an `Effect` reports "writes a signal" at run time. `compute` reads, and `apply` may set. For comparable values use `ui.Watch` |
| `ui.Untrack(f)` | Reads without registering a dependency (such as `ui.Untrack(e.Router.CanGoBack)`) |

- Parameters of an element such as its text, whether it is disabled and whether it is hidden take either a value or a `func() string`, `func() bool`; given a function, it updates with the signals. Examples: `.Disabled(func() bool { return !ready() })`, `.Hidden(func() bool { … })`.
- Read a signal with `Peek()` in an event callback, and with `Get()` in a view and in the functions above.
- A style that changes with a signal: `s.Dynamic(func() s.Attr { … })`.
- A piece of UI that appears or disappears with a signal: `ui.Show(cond, func() { … })`.
- The window: `c := ui.Current()` (take it only in a view function; callbacks use the `c` already taken). `c.Now()`, `c.After(d, f)` (returns a cancel function), `c.Size()`, `c.SafeArea()`, `c.Post(f)` (back to the main thread from another goroutine). Always time things with `c.Now` and `c.After`, so that tests can advance the time.

## 3. Common styles

| Kind | Functions |
|---|---|
| Size | `s.Width` `s.Height` `s.Size(s.Px(w), s.Px(h))` `s.MinWidth` `s.MaxWidth` `s.MinHeight`; a value can be a number or `s.Fill` |
| Flex | `s.Grow(1)` `s.Basis(0)` `s.NoShrink(true)` `s.Wrap(true)` `s.Gap` `s.GapX` `s.GapY` |
| Alignment | `s.Align(s.Center)` (cross axis) `s.Justify(s.Center)` (main axis; also `s.End` `s.SpaceBetween`) `s.AlignSelf` |
| Spacing | `s.Padding(top, left and right, bottom)` `s.PaddingX` `s.PaddingY` `s.PaddingLeft`… `s.Margin` `s.MarginX` `s.MarginTop`… |
| Position | `s.Position(s.Absolute)` `s.Insets(0)` `s.Left` `s.Top` |
| Appearance | `s.Background` `s.Radius` `s.BorderWidth` `s.BorderColor` `s.Shadow` `s.Opacity` `s.Overflow(s.Clip)` |
| Text | `s.FontSize` `s.FontWeight(s.Semibold)` `s.FixedLineHeight` `s.LetterSpacing` `s.TextColor` `s.TextAlign(s.Center)` `s.SingleLine(true)` `s.NoWrap(true)` |
| State | `s.Disabled(…)` `s.Focused(…)` `s.Invalid(…)` `s.Pressed(…)`; after the parent calls `.Group()`, a child can use `s.GroupPressed(…)` |
| Entering and leaving | `ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: …}})` with `s.Enter(s.Opacity(0))`, `s.Exit(…)`; for a shift use `Pose: true` and `s.Y(…)`. `Enter` must be written on the outermost element that newly appears: if the parent is also created in the same frame, it does not play |
| An element that moves and changes size within the page | `Position: true, Size: true` of `ui.Transition`; example: the board shrinks at the result (`view/page/result.go`); changes caused by resizing the window do not play |

Points to note:

- Text that should shorten within a row gets `s.Grow(1), s.Basis(0), s.MinWidth(0)`; a scrollable column gets `s.Grow(1), s.MinHeight(0)`.
- The parameters of `s.Padding` and `s.Margin` are in the same order as in CSS: one value is all four sides; two are top and bottom, left and right; three are top, left and right, bottom; four are top, right, bottom, left.
- `s.LineHeight` is a multiple of the font size, not pixels; when pixels are given by mistake nothing shows in the picture, but the text's click area becomes very tall and covers the rows above and below.
- `s.FixedLineHeight` gives exactly the line height asked for, even one smaller than the font's own height, and the ink of the characters then reaches outside the line. Use the line heights of the text styles as designed; do not make them smaller to save room.
- A border takes room inside the box. When a border becomes thicker, take the same amount off the padding (see `inputBorder`).
- Colours, font sizes, spacing, radii and shadows all come from `view/theme`; no literal values are written; `runtime.GOOS` is not read either. `view/rules_test.go` checks both.

## 4. Use what this repository already has

| To make | Use |
|---|---|
| A button | `component.PrimaryButton(component.Normal, text, onClick)`, `SecondaryButton`; the size is `Normal` (44) or `Small` (36). Width and disabling are set on the returned element |
| A clickable area with its own appearance | `component.Key(onClick)`, which is `component.Pressable(onClick)`: a press with the hand cursor. Give it the mouse feedback of what it is ("Mouse feedback" below; on a game's page "Mouse feedback on the game pages"); add `component.Dip()` to the content inside (it sinks when pressed, and stays with less motion asked for). A list row takes neither. A backdrop that takes a press and shows nothing is a `ui.ButtonBase` of its own |
| A text input | `component.TextInput(value signal, placeholder text, error text function or nil, onSubmit or nil)`; on the returned element set `.Keyboard(ui.KeyboardPhone)`, `.Autofill(…)`, `.OnChange(f)` |
| A page header | `component.Header(title, onBack or nil, action on the right or nil)`; use `component.HeaderAction` for the right side. `component.HeaderWith(title, side, left, action)` puts something else where the back button is, with `side` kept free on both sides of the title: the friend room's host has `component.HeaderRisk` there (an icon and words as one key, asked about before it is done) |
| A confirm dialog | `component.ConfirmDialog(open signal, component.Confirm{…})` |
| A number typed into cells | `component.DigitInput(value signal, n, masked, label, wrong, busy, onSubmit)`: one real input under `n` cells that only show it, so the focus never moves between cells. A press on a cell with a digit selects that digit; a paste replaces the whole number; `masked` shows dots and keeps the digits from assistive technology. It returns `Digits`: `Input` (focus, `AutoFocus`, `Error`) and `Set(text)` for a key of the page that pastes or clears. While `busy` it is read-only, not disabled, so the focus and the keyboard stay. `component.OnlyDigits` filters text the same way |
| A choice in a card of settings | `component.FormSegmented`, the `Segmented` of the room form (dark green for the option chosen) |
| A bottom sheet | `component.Sheet(open signal, title, body, foot)`; `SkinSheet` for one that follows the skin. The panel is 10 from the left, right and bottom edges of the window, all four corners are rounded, and avoiding the safe area and the keyboard is already inside; when the content does not fit, `body` scrolls, and the main button goes in `foot`, where it is always visible. For content that scrolls in parts of its own (chat) use `FixedSheet` |
| A toast | `component.ShowToast(c, text)`; the status codes sent by the core are shown as toasts by the `view` package in one place, and pages need not care |
| Copying | `c.WriteClipboard(text)` (`c` is `ui.Current()`); in tests read it with `Tester.Clipboard()` |
| The board | `component.Board(board data, skin, whether to show coordinates, onTap)`; the first three are functions that read signals (such as `app.Skin.Get`). It fills the room its parent gives it, and the board is made as large as the smaller of width and height allows and centred. Taps and drags both report squares only through `onTap`; connect it to the core's `LocalTap`, `OnlineTap` and so on; when `onTap` is `nil` the board only shows, and a click falls to the element under it (such as the small board in a skin card of the system settings); the move animation comes from the difference between two successive sets of data, and pages need not care. After a drag is let go, the piece stays where it was let go until the core gives the result, and then lands or goes back. Sizes are in `view/theme/board.go`; what is outside the board (name plates, avatars, buttons, the segmented control) is in `view/theme/game.go`, and what differs between the two skins is given by `skin` |
| Setting up pieces freely | `component.NewEditor(setup data, skin, component.EditorActions{Place, Move, Remove})`; the page's own `component.Board` draws the board (the data goes through `Shown` first), and the editor gives the other three parts: `Cover` lies over the board and takes the pointer, `Tray(wide)` is the box of pieces, which turns into the removal area when a piece on the board (other than the kings) is picked up, and `Carried` goes on top of the whole page, draws only the piece being dragged and takes no input. The element pressed keeps receiving this drag until it is let go, so dragging from the box of pieces to the board needs no layer over the whole page; all positions are computed in window coordinates. In tests, take the coordinates by label (such as 「红方車，还可放 2 枚」 (red rook, 2 more can be placed), 「点这里移除」 (tap here to remove)) and then use `tt.ClickAt`, `tt.Drag` |
| A page with floating panels over a scene picture (replay, saved game detail, simulation) | Embed `panels` of the `page` package (`view/page/panels.go`): `ground` the scene, `side` the position of the side column, `panel`, `key`/`keyWhen`, `plainKey`, `text`, `dialog` |
| A single piece outside the board | `component.Piece(diameter, skin, piece)`, drawn the same way as on the board; `Dark: true` is a hidden piece, face down. The cards of the home page use it, with the default skin `skin.Of("")`; when the size follows the window, pass 0 as the diameter and give `s.Size` with `s.Dynamic` |
| A column of tool keys that rises from the key that opens it (the game menu) | `gameMenu` of the `page` package: `ui.DialogBase` with `ui.AttachTo(the opening key, Placement{Side: ui.SideTop, Offset: -key height})`; the lowest part of the panel is a 「关闭」 (close) key that covers the opening key, so while it is open the opening key shows as close; the colours of the tray, the key faces and the grey tags are in the skin's `Menu` |
| The pieces one side has captured | `component.Captured(name, list of pieces, skin)`; all three are functions that read signals; a row of small pieces, each overlapping the one before it a little, redrawn at once when the skin changes. The element's label is the name plus the character of each piece (such as 「黑方吃子 兵」 (captured by black: pawn)), and tests find it by that |
| A short choice of one among several | `component.Segmented(name, value signal, options, text of an option)`; the width follows the parent |
| A setting with two choices (on / off, show / hide) | `component.Switch(name, current value function, on text, off text, onChange)`, 180 wide. Visual spec 3.12 has no toggle, so it is a segmented control of two segments; a click on the segment already selected does not call `onChange`. Use it when the current value comes from a snapshot of the core, with no extra signal |
| A list row | `component.ListRow(component.Row{Icon, Label, Value, Arrow, Danger}, onClick)`; everything but `Label` can be left out, and it comes with the thin line under it. When `onClick` is `nil` it only shows and cannot be clicked (as on the bindings page). The rows of the log-in methods use `Round: true` to sit on a light round ground; the official marks of WeChat and QQ use `Picture`, shown as they are, not tinted. A list that chooses one among several (such as the UI language) gives `Checked`, and the selected row shows a check mark on the right. Disabling is set on the returned element |
| A choice card with a picture | `component.ChoiceCard(component.Choice{Picture, Title, Text, Note, Selected}, onClick)`, 85 high, the picture at most 65 high. A click only calls `onClick`; whether it is selected is up to `Selected` |
| A menu that opens under the element clicked | `component.Menu(the opening element, open signal, name, body)`; put `ListRow`s in `body`; a row's `onClick` sets `open` to `false` itself. When there is no room below, it opens above; a click outside or the back key closes it, and that click does not reach the page |
| A list a field opens under itself, with its own look and nothing dimmed (the remembered numbers and the country codes of the phone page) | `component.Dropdown(the field, open signal, name, ui.Placement{Side: ui.SideBottom, MatchWidth: true}, look, body)`; it closes as a `Menu` does. The keyboard does not reach an attached panel from the dialog by itself: give the current row `.AutoFocus()` when it is built, and put the rows in a `FocusGroup(ui.Vertical)` so the arrows, Home and End walk them |
| An avatar | `component.Avatar(diameter, func() *string)`; when the diameter changes with the skin use `component.AvatarSized` |
| A text style | `component.TextStyle(theme.Text14)`; in pages use `text(text, text style, colour)` |
| Content that scrolls as a whole page | `scroll(func() { … })` of the `page` package |
| A vertical page centred as one column in a wide window | `column(func() { … })` of the `page` package, placed inside `scroll`; its maximum width is the same as the home page's |
| The ink-wash far hills at the foot of a page | `hills.go` of the `page` package. A page whose content runs from the top down: wrap the content in `hillsAfter(whether one step fainter)(that column)`, and the height of the hills is computed from where this column ends; when the content ends with a part that takes all the remaining height (the saying): `rest := hillsOver(false, bottom margin)`, then wrap that part with `rest(…)`; a page that computes its own positions (home, matching, room) calls `hills(func(width, height) hillsLook)` on the page root. The hills fill the element they are in and sit at its bottom, so they must go on the page root or in a column that reaches all the way to the bottom of the page |
| The pavilion, the saying, the avatars under the pavilion | `pavilion(place, whether two players, whether it moves)`, `verse(text, place)`, `seated(place, avatar, side to play)` of the `page` package (`pavilion.go`) |
| The look of a main button that cannot be clicked (countdown) | `component.PrimaryPlate(text)`; for 「开始对局」 (start game) in a room where the game cannot start yet, use `component.UnreadyButton(text)` |
| The two scene pictures of playing with a friend | `landscape(sceneWifi)`, `landscape(sceneOnline)` of the `page` package, stretched to the size of the element; the start page uses `.Mask` to fade out the top and bottom edges |
| The whole-page state of no content or no permission | `state(icon, colour, whether it has the red exclamation mark, title, description, the rest)` of the `page` package (`wifi.go`) |
| A line icon | `icon("path")` of the `page` package (22 grid, line width 1.55); for another grid or line width use `component.LineIcon(grid, line width, "path")`, and for a filled one `component.FilledIcon`; show it with `ui.Icon(icon).Style(s.Size(…), s.TextColor(…))`, and the colour follows `TextColor` |
| A picture | The assets are embedded in the `assets` package; decode once in a package-level variable with `ui.DecodeBitmap(bytes)` or `ui.MustParseSVG(bytes)`, and show with `ui.Image(picture)`. The scene pictures of a skin are the exception: they are decoded on demand, see "The scene pictures of a skin" in section 8 |

### Mouse feedback (visual spec 3.6.1)

This is for the pages without a board; those with one have their own, below. All of it is in `view/component/hover.go`, and its numbers in `view/theme/hover.go`; the colours are the tokens `hover-*`. A page never writes its own hover style.

| What the key is | Inside `component.Key(onClick).Children(func() { … })` |
|---|---|
| A list row (功能行) | `component.RowWash(danger)` first; the arrow at the end takes `component.NextShift()`. `component.ListRow` has both. What the row holds does not sink: the ink alone says it is pressed |
| An option, a text key, a segment | `component.PlainWash(…)` first, or `component.OptionWash(colour function, …)` for the wash on ink or of danger; pass `s.Insets(…)` when the wash is smaller or larger than the key |
| A key that is an icon alone | `component.IconWash(side)` first (inside the round face, when the icon has one) |
| A card | `component.CardLift(the shadows it has)` on the face, and `component.CardEdge(border width, radius, cut or nil)` inside the face; `ticketCard` and `component.ChoiceCard` have both |
| An avatar | `component.AvatarFace(func() { the avatar and its badge })`. A name beside it that takes the same press goes inside the same `Key`, after the face (the home page's account zone): the whole key shows the hand and only the face answers |
| A key that looks like a button | `component.FaceLit(ground colour, theme.LitSecondary)` on the face; `PrimaryButton` and `SecondaryButton` have it |
| Anything else that changes | `component.Feedback(moves, style under the mouse, style while pressed)` |

- The shared components answer the mouse everywhere, on a game's panel too: there is no still form. On a game's panel give them the skin's look (`component.SkinButton(look, …)`, `component.SkinSheet`/`FixedSheet` with a look, `component.Confirm{Look: …}`); a `SkinButton` of the danger kind then takes the skin's risk colours by itself. A nil look (`component.Sheet`, a `Confirm` without `Look`, `SkinButton(nil, …)`) is the app's own.
- `Feedback` is `s.GroupHover` and `s.GroupPressed` with a transition each way (120 ms in, 150 ms out, 70 ms pressed): `s.GroupHover(attrs, ui.Animate(in))` over a base `ui.Animate(out)` gives the two times. It reads `c.WindowActive()` and `c.Preferences().ReduceMotion` in one `s.Dynamic`: no hover in a window that is not the active one, no fade and no movement with less motion.
- An element's own `s.Hover` does not know the window: `TextInput` adds its gold edge in an `s.Dynamic` on `c.WindowActive()`. The order of the states is MyGo's (`Hover`, `Focused`, `Disabled`, `Invalid`), whatever the order of the attributes.
- A tip shown under the mouse (the rank's name over a badge on the profile page) is made inside the `Key`, absolute, with opacity 0, `Feedback(false, shown, shown)` and `AccessHidden(true)`; a press keeps it with an `s.Dynamic` before the `Feedback`. `.IgnoreInput(true)` lets the pointer through it and through its text (`HitTest` and `PassThrough` leave what is inside it in the pointer's way), so the mouse on the tip is not on the key.
- MyGo already does the rest: a finger hovers nothing once lifted, the hover ends as the mouse leaves the window, a disabled element has no `GroupHover`, and nothing under a `DialogBase` is hovered or shows its cursor. Nothing here listens to the mouse or draws per frame.
- `Children` may be called more than once and adds to what is there: a constructor puts its wash in first and the caller's content comes over it. A layer that must lie over later content takes `s.ZIndex(1)`.
- MyGo has no brightness filter: a face lighter or darker by k is `theme.Lit(colour, k)` as its background.
- After a page opens, the key under a mouse that has not moved is hovered at once. A test that looks at pixels after `tt.Click` moves the mouse off first (`tt.MoveTo`); `tt.SetWindowActive(false)` and `tt.SetPreferences(ui.Preferences{ReduceMotion: true})` set the other two conditions.

### Mouse feedback on the game pages (visual spec 3.6.2)

The pages with a board (game, simulation, sandbox, replay, saved game detail) and their panels. The parts are in `view/component/gamehover.go` and, for the board itself, `view/component/board_hover.go`; the numbers are in `view/theme/hover.go`, the colours the tokens `game-risk*`, `game-action-*`, `game-hover-*`, `mark-move-bed`, `mark-place*`, `game-chat-*`, which a page reads as `e.keys()` (`skin.Keys`). A page never writes its own hover style. What shows only, is disabled, or lies under a dialog answers nothing: no hand, no light, no sinking.

| What the key is | Inside `component.Key(onClick).Children(func() { … })` |
|---|---|
| A key with a face of its own (a drawn key, a button of a panel) | `component.KeyLit(radius)` as the last thing inside the face: lighter under the mouse, darker while pressed. `SkinButton`, `panels.choice` and the work keys have it |
| A key that is an icon alone (menu, chat, settings, close, back) | `component.IconLit(radius)` inside the face |
| A row (a menu's line, a move of the list, a line of 棋谱管理) | `component.RowLit()` first inside the key |
| 沙盘 and the like beside the board | `component.GoldEdge(radius)` inside the face: a gold edge, no growing |
| A quick phrase of the wide chat panel | `component.ActionLit(e.keys, radius)` inside the face: the skin's `game-action-hover` and `game-action-pressed`, with the light edge. 求和, 悔棋 and 重新开始 are keys with a face of their own (`KeyLit`) |
| What ends or destroys (认输, 退出, 举报, 结束模拟, 删除, a danger confirm) | `component.RiskLit(e.keys, radius)` inside the face, with `component.RiskOff()` on the face for when it is disabled and `theme.GameRiskText` for its ink: the skin's `game-risk*`, whatever the button's own colours. 返回原局 and 退出推演 destroy nothing and are plain keys |
| A player's avatar that opens the card | `component.AvatarFace(func() { the avatar })`, the one of the other pages: the warm light around it, smaller while pressed. The clocks stay outside the key |

- What is inside a key sinks with `component.Dip()`; colours change in 100 ms (`GameFeedback`, which is `Feedback` with the game pages' time). As off the game pages: no hover in a window that is not the active one, none from a finger, and with less motion nothing moves while the colours still change.
- **The board** (`component.Board`) answers the mouse by itself where it takes taps (a nil `onTap` shows only): a piece that can be picked rises (`theme.HoverPieceUp`, its shadow lower and darker) and the mouse is a hand; with a piece picked, a point it can go to grows over a jade bed and a piece it can take has its corners closer, darker and thicker. Which squares answer comes from the board data alone (`CanMove`, `Turn`, `Selected`, `Targets`): nothing is asked of the rules as the mouse moves, a move within one square draws nothing, and only the pieces' layer is drawn again. The selected piece, a flight and a drag come first. A drag lights only the points the picked piece can go to, and the mouse is the grabbing hand. New board data, a finger, the mouse leaving, and the window losing the keyboard clear what no longer holds.
- The editor (`component.NewEditor`) lights a piece of the box that is left, a piece that can be moved, and, with one picked, the empty points (what the core then places or refuses is unchanged); the half board of the handicap lights the pieces that can be given.
- The player card (`view/page/playercard.go`) opens from the plate: in a wide window it is as wide as the plate and goes on from its edge (B), in an upright one a card of its own points at the avatar (C). It is a `ui.DialogBase` without a scrim, placed by a `Placer` from the plate's `Bounds()`, so a press outside closes it and reaches nothing, and the plates with their clocks stay where they are. A key of the panel laid over the other player's plate (its `Bounds()`, from the same `Placer`) shows that player's card in its place. MyGo plays `s.Enter`/`s.Exit` on the dialog's panel only, with constants: what moves inside the panel follows a signal set in `ui.AfterFrame` (coming) and when `open` turns false (going), with a plain `ui.Animate` transition, and the panel's own `s.Exit` keeps it until that is over. B is uncovered so: a clipping box moves one way and the card inside it as far the other way.
- In tests: `tt.MoveTo(point)` is the mouse, `tt.Cursor()` its shape; `tt.FingerDown`/`tt.FingerUp` a finger; `tt.SetWindowActive(false)` and `tt.SetPreferences(ui.Preferences{ReduceMotion: true})` the other two conditions; `tt.Compose(text, caret)` an input method composing. Compare pictures (after `prepared(t, tt)` on a page with a scene), or `tt.Stats().Painted` for "nothing is drawn again" (`BenchmarkBoardMouse`).

The names of the low-level parts without an appearance end in `Base` (`ui.ButtonBase`, `ui.TextInputBase`, `ui.CheckboxBase`, `ui.DialogBase`, `ui.ToastViewportBase`). Every appearance in this application is built from them; MyGo's finished parts that come with an appearance are not used.

## 5. Adding a page

1. Write `func Xxx(e Env)` in `view/page/`. When the page needs to call a new method of the core, add it to the `page.Core` interface, and add it to `fakeCore` in `view/view_test.go`.
2. The snapshots the page reads are passed in from the signals of `view.App` through `page.Env` (only `Account` is passed so far).
3. In the `pages` table in `view/pages.go`, change that page's `view` from `nil` to the function that calls it. The path, level and title are already in the table. The path of a page with a parameter is `/room/<parameter>`; take it with `r.Param("arg")`.
4. Changing pages: when the user clicks into the next page use `e.Open(core.PageXxx, parameter)`; to go back use `e.Router.Back`; page changes decided by the core are handled by `App.navigate`, and pages do not do them themselves.
5. The router is `ui.Router`: `Push` `Replace` `Back` `CanGoBack` `Path`. `Path` and `CanGoBack` register dependencies. There is also `ReplaceForward(target)`: it replaces the current page, but the transition goes in the forward direction; it is for pages that back should not return to (the start page, the first page after the log-in page).
6. The transition is decided by `Router.Transition`; this application does not set it and uses the default `ui.PageAuto`: slide in when the path gets deeper, fade in otherwise. Our paths are not nested level by level (`/home`, `/mode`, `/game`), so for now every change between pages is a fade. `ui.PageSlide` slides by the direction of forward and back, whatever the path. Whether to change this is a design decision; do not change it before it is decided.
7. To intercept the system's back (the game page): call `backKeys(f)` in the page; it intercepts the system's back (`ui.KeyBack`; the side swipe on a phone goes through it too) and the router's own two back keys on the desktop (Cmd+[, Alt+Left). On the desktop, closing the window quits the application; that is another path and cannot be treated as back: the page registers with `e.BeforeClose(f)`, and when `f` returns `false` the window does not close yet (the page shows its own confirm dialog and calls `e.Quit` after confirmation); do not register `nil` back when leaving the page: the old page is destroyed only after the new page is built, which would clear what the new page has just registered, and `MayClose` only accepts the page that was current at registration; `Window.OnClose` in `main.go` asks it through `App.MayClose`. The game page uses `newExits` to handle the three confirm dialogs together: leaving, resigning and closing the application. In an overlay use `panel.OverlayShortcut(0, ui.KeyEscape, f)`; Escape is also Android's back key.

The core sends snapshots and notifications on its own goroutine, and `view.listener` moves them to the main thread with `App.post`. Do not start a goroutine of your own in a page to change signals.

## 6. Copy

- Three files, `locales/zh-Hans.json` (the source language), `en.json` and `zh-Hant.json`; keys are in lower camel case (`pageLogin`). After a change run `go tool mygo generate`, then `go tool mygo i18n check`.
- What is generated is functions: `locales.PageLogin` (a `func() string`; it can be passed directly as a text parameter and updates by itself when the language is switched); with parameters, such as `locales.ResendIn(n)`.
- Dates and numbers are left to the copy to write in the current language, not to `time.Format`: write the placeholder type as `DateTime`, and in the copy write `{date, date, ::MMMd}` (简体 「12月5日」, English "Dec 5"); for English words that change with the count use `{n, plural, one {# move} other {# moves}}`.
- `make check` runs `go tool mygo i18n check -generated`, and its warnings (such as a language missing one message) also count as failures; `locales/catalog_test.go` checks that the three files have the same keys.
- The copy key of the status code `room-full` is `code_room_full`, taken by `codeText` in `view/codes.go`. A new status code must be added to all three files.

## 7. Drawing your own

```go
ui.Box().Style(…).Draw(func(p *ui.Painter, r ui.Rect) {
	p.Fill(r, theme.Paper, theme.RadiusSm)        // fill; the last parameter is the corner radius
	p.Border(r, theme.LineCard, 1, theme.RadiusSm) // stroke the border
	p.Line(x1, y1, x2, y2, 1, theme.Gold)
	p.StrokePolyline([][2]float32{{x, y}, …}, 1, theme.Gold)
	p.StrokePath((&ui.Path{}).MoveTo(x, y).LineTo(x2, y).Dash(0, 4, 4), 1, colour)
	p.FillRadialGradient(r, ui.RadialGradient{Stops: []ui.GradientStop{{Color: a}, {Color: b, At: 1}}}, radius)
	p.Clip(r, radius, func() { … })
})
```

- `r` is the element's own rectangle. `p.Disabled()` and `p.Pressed()` read the element's state. Opacity of a colour: `theme.Gold.Alpha(0.5)`.
- `p.Line` only draws horizontal and vertical lines; a slanted line does not come out (tried with the palace diagonals of the simulation on the home page); for slanted lines use `p.StrokePolyline`.
- A `Box` with `OnPointer` and `Draw` takes no keyboard focus and has no pressed or hover look of its own: MyGo rings an element only when it is `Focusable()` and the focus came from the keyboard. A drawn surface that must never be ringed says so with `.FocusRing(false)` (the board).
- A drawn animation that plays once asks for `p.AnimationFrame()` only while it runs and drops its state when it ends (the piece picked: `boardView.held`), so a still picture is not painted again.
- For straight lines and polylines use `p.Line` and `p.StrokePolyline`, not `p.StrokePath`. Every `StrokePath` and `FillPath` takes a piece of mask; when there are many and they change every frame, the mask runs out and drawing falls back to the CPU. Lines such as the board's grid and the move marks all use polylines; for a line with a break, put a NaN point between the points. Use paths only for curves and dashed lines.

- To scale or rotate a piece of content in the drawing: `p.Transform(ui.Rotation(degrees).Then(ui.Scaling(k, k)).Around(x, y), func() { … })`, and the centre point stays still (the seals on the board are stamped down this way, see `view/component/stamp.go`). MyGo has no noise or blur filter; the rough edges and halos that the visual draft makes with filters can only be approximated with shapes and opacity.
- Things that appear only for a while (a seal, a shake, text on the board): record the start time in the state, work out in `Draw` from `p.Now()` which step it has reached, and clear the state at the end; for the part where it stays still use `p.RepaintAfter(remaining time)`, and do not repaint every frame; when the remaining time is 0 do not call it (the clock would not move forward and it would repaint forever); use `p.AnimationFrame()` instead.

## 8. Fonts, the board and dragging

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

## 9. Tests

```go
tt := ui.NewTester(view, 360, 740) // opens no window
t.Cleanup(tt.Close)
tt.SetLocale("zh-Hans")
```

| To do | Use |
|---|---|
| Find an element | `tt.Find("text or label")` returns a rectangle; `tt.HasText(s)`; `tt.Texts()` lists all the text in the window; include it in failure messages |
| Click | `tt.Click("text")`, or `tt.ClickAt(point)`; for a finger use `tt.FingerDown` `tt.FingerUp` |
| Type | `tt.Focus("label")` then `tt.Type("…")`; a key press is `tt.Key(0, ui.KeyEnter)` |
| Time | `tt.Frame()` runs one frame; `tt.Advance(d)` advances the time, and page transitions and `c.After` follow it |
| Look at pixels | `tt.Image().RGBAAt(x, y)` |
| Find mistakes in how things are written | `tt.Untracked()` lists the places where a signal was read directly in a view function and will not update afterwards; `tt.DisposedMemos()` lists the memos still in use after the UI they belong to has been destroyed. In the tests of a new page, assert that both are empty |
| Other | `tt.Resize(w, h)`, `tt.SetInsets(top, right, bottom, left)`, `tt.Checked("label")`, `tt.Focused("label")` |

- The tests of pages are in the `view/` package and use `start(t)` to get a fake core, the `App` and the test window; the core sends a notification with `notify`. The tests of components are in `view/component/component_test.go` and use the `start`, `find` and `pressEach` there.
- After the core sends a notification or changes the page, call `tt.Frame()` and then `tt.Advance(time.Second)`, and assert after the transition has ended.
- The clock of the test window is not real time (it starts at some moment in 1970 and moves only with `tt.Advance`); only on a real device's window is `c.Now()` the same as `time.Now()`. When comparing a device time in a core snapshot (such as `Since` of matching) with `c.Now()`, make that time in tests with `App.window.Now()`, not `time.Now()`.
- Checks of the desktop window on a real machine can use MyGo's `plugins/automation` (imported only in a temporary build, not committed): it can click and take screenshots even with the screen locked, but with nothing on screen the entering animations do not run, and buttons in an overlay must be clicked by name, not by coordinates.
- For an element to be found it must have text or `.Label(…)`. Add `.AccessHidden(true)` to decorative elements.
- `tt.Advance(d)` comes with one frame at its end, and each click, key press and `tt.Frame()` also runs 16 ms: count these in when asserting within a hundred or two hundred milliseconds before or after a timer.

## 10. Pitfalls already met

- Do not write a signal directly in a view function (`sig.Set(…)`). Give the initial value when creating the signal, use `ui.NewMemo` for what can be computed, and put the rest in event callbacks. `go tool mygo vet` reports this, and `make check` runs it.
- Reading a value in `ui.Effect` and then setting it reruns forever. Read with `ui.Untrack`, and set only when the value has really changed (see `view.scale`).
- A scroll view reaches under the safe areas at the top and bottom of the screen. For the content to fill at least one screen, take the height of the outer box as `MinHeight` (see `page.scroll`).
- A clickable area itself must not move when pressed; let only the content inside sink; otherwise a press at the edge is released outside the area and the click does not count.
- Holding Enter down fires repeatedly; buttons and text inputs use `.OnKey(onePress)` to count it once.
- An Escape that nobody handles no longer makes a text input lose focus (since beta.13). To put the keyboard away or drop focus on Escape, handle it yourself in the text input's `OnKey`.
- Saving to a file the user chooses: write to `mygo.App.Path(mygo.PathCache)` first, then call `mygo.Dialog.SaveCopy(path, file name)`, which works on all five platforms; it waits until the user has chosen, so put it in a goroutine, and it returns an empty path on cancel (`view/savefile.go`).
- When `ui.Popover`, `ui.PopoverBase` and `ui.MenuBase` are closed by a click outside, that click goes on to the page below. To stop it, attach the panel beside the opening element with `ui.AttachTo` inside a `ui.DialogBase` (see `component.Menu`); a click on the opening element itself does not count as "outside" and must be handled separately on the backdrop.
- When a dialog must be put at the position of some element in the page, place `panel` yourself with `backdrop.Placer(…)`: read that element's `LayoutBounds()` in `Place`, and call `backdrop.Relayout()` in a `ui.Effect` when the window, the skin and so on change. This is how the player card covers the middle of the left column in a three-column window, while clicks outside, Esc and the return of focus are still handled by `ui.DialogBase` (`view/page/playercard.go`).
- Scanning a code with the camera uses `plugins/camera`: it is a web view, asks for the permission itself, and adds the CAMERA permission and the androidx dependency to Android; when the user refuses, it only shows this in its own picture and does not notify the application. The recognised result arrives on another goroutine; go back to the UI with `c.Post`; call `Destroy` when the element is removed (see `view/wifi.go`, `view/page/wifi.go`).
- A dialog can still receive clicks during its closing animation; check `open.Peek()` first in the callback.
- After going back, the router still keeps that page (ten pages at most), and `ui.OnCleanup` does not run then. For something that must stop on leaving the page, remember your own path and use `ui.Watch` to see whether `e.Router.Path()` is still it (`view/page/library.go`, `replay.go`).
- `component.Pressable` is a row: `s.Justify` governs left and right, `s.Align` governs up and down.
- For an SVG that must keep its original colours use `ui.Image(func() ui.ImageSource { … })`; `ui.Icon` tints the whole picture in one colour.
- The rows of `ui.List` are reused by key; a row whose key is unchanged but whose content changed is rebuilt. Use small structs that can be compared directly as list items, and put state that changes at any time, such as being checked, in the row and read it through a signal (`ui.Set`); the rows are then not replaced when a long press enters multiple selection.
- When `component.ShowToast` is called in the `apply` of `ui.WatchFunc` and no toast has appeared in the window yet, this toast does not show. Put toasts that follow changes of the core's snapshot into `c.Post` (`say` in `view/page/simulation.go`).
- The `ev.Pointer` of events sent by `tt.FingerDown` and the like is not `ui.PointerTouch` (on a real device it is), so drawing that differs by finger is not reached in tests.
- The UI is not scaled as a whole: pages are laid out by the actual width of the window (DIP), cards and list rows stretch with the width, and pages that do not fit scroll; `Context.SetZoom` is not used.
- A page with a board first computes the position of each part with a pure function (`gameLayoutOf`, `studyLayoutOf` in `view/page/layout.go`), and the elements are absolutely positioned with `at(func() ui.Rect)`; the function that gives the position reads `pageRoom()`, so everything is laid out again by itself when the window changes, and the elements are not rebuilt. When adding a part, add it in the function that computes positions; do not compute it ad hoc in the page.
- Sizes that change with the height on a page without a board: `by := byHeight()`, then write `by(func(f float32) s.Attr { return s.Height(76 + 34*f) })`; `f` goes from 0 at a height of 548 to 1 at a height of 840 (`grownAt` in `view/page/layout.go`), and each page sets its own values at the two ends. Pages whose positions are decided entirely by the window size (friend room, matching) do not measure the content and compute directly with a pure function (`roomLayoutOf` in `room.go`, `matchLayoutOf` in `mode.go`), and the elements are positioned with `at`. When measuring is needed, what is measured must not in turn depend on the spacing computed from it, or it jumps back and forth.
- A panel to be opened right after logging in: in the callback of `e.LogIn` call `e.goOn(panel name, 0)` first and then `e.Open(page)`; when the page is built, `if e.goesOn(panel name, 0) { open it }`. It takes effect only once; do not submit directly in the callback.
- For a panel that is enlarged or reduced as a whole use `s.Scale` with `s.Origin`: the layout is done at the original size, and both the drawing and the click areas follow the scale. When reduced, buttons fall below 44, so make them taller (`panels.high`) or make up for it with `s.HitSlop`.
- The position and size of the shared overlays and confirm dialogs (`SkinSheet`, `FixedSheet`, `ConfirmDialog`) are given by `skin.Overlay.Spot`, whose zero value is the default position; the study and replay pages set it in `Env.spot`.
- In a row with `s.Justify(s.End)`, content wider than the row does not overflow to the left; leave the row enough width (`study.sandboxKey`).
- Each call of `el.Size()` gives a new reader, and a new one is empty until the next layout. To read an element's size in a memo or an effect, take it once after building the element, store it and read that (`hills.go`, `verse` in `pavilion.go`). A measured size arrives only in the next frame, so what depends on it is drawn with 0 in the first frame; in tests run one more frame before a screenshot.
- An absolutely positioned child is relative to its parent, not to the page. Put what must sit at the bottom edge of the page on the page root.
- When several half-transparent layers are stacked, the ones behind show through the ones in front. To match "one opacity for the whole group" in the design draft, draw the front layer with an opaque colour mixed with the ground colour beforehand (`washed` in `pavilion.go`), or use `s.Opacity` on the whole layer.
- A drawing in which only one part moves: make the moving layer a separate element and ask for frames with `p.AnimationFrameRate(30)`; the other layers are not redrawn with it (the mist in `pavilion.go`).
- Whether a text has been truncated with an ellipsis cannot be found out in tests. Text that must show in full uses `s.NoWrap(true)` and no width; measure the width yourself with `ui.ShapeText(text, style, 0).Width` and then decide the font size or the position (`wide`, `fitted` in `pavilion.go`); measure once the same way in tests and compare with the box that `tt.Find` gives. `tt.Find(the text on a button)` gives the box of the text, not of the button.
- Spaces at the end of a text are not drawn. To leave a space between pieces of text joined together use a no-break space (`\u00a0`).
- English does not use the Kai font: the packaged Kai subset has no Latin letters and would fall to the system font. `latinText()` tells whether the current text is Latin.
- Fading an element out at the top and bottom: `el.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: …}})`; only the opacity at each point of the gradient counts (the scene picture of the start page).
- `tt.Focus` and `tt.Click` do not recognise the placeholder text of a text input. When there is a title of the same name above the text input, give the text input another `Label` (the address input on the page for joining a Wi-Fi room uses the placeholder text as its name).
- The children of a `Row` do not stretch to the full height by default; add `s.Align(s.Stretch)` for columns that must be full height. Do not write `s.Basis(0)` on an element in a `Column`: that is the height, and it squeezes a fixed height to 0.
- `tt.Find` and `tt.Click` take the first element of that name in screen-reader order, and text marked `AccessHidden` counts too. When a title and a key have the same name, the test clicks the wrong one and the screen reader cannot tell them apart either; give them different names.
- On macOS `DisableMaximize` has no effect when the window is opened (the full-screen capability set afterwards turns the green button on again); call `SetMaximizable(false)` once more after the window is opened, and only then is the button grey. After the window is open MyGo cannot turn "full-screen capable" off any more, and the menu or a shortcut may still enter full screen: `main.go` calls `SetFullScreen(false)` one second later in `OnEnterFullScreen`; calling it directly in the event has no effect.
- Pressing a button below a text input makes the text input lose focus, the keyboard closes, the page slides down, and that press misses. Add `.KeepFocus()` to buttons that act on the text of a text input in the same page or the same overlay (join, send, log in, save and so on); do not add it to buttons such as close, back and cancel, and the keyboard closes with them.
- An element with `s.Grow` grows from a width of 0, whatever its content; to let a button with long text take a little more, do not give it `s.MinWidth(0)`, use `s.NoWrap(true)` for the text (`s.SingleLine(true)` would shrink it to an ellipsis), and use `s.Grow(1)` on the layer inside, not `s.Width(s.Fill)`.
