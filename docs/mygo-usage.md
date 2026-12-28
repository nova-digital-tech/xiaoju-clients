# MyGo 用法摘要

写界面代码前先读本文件。它记的是本仓库已经在用的 MyGo 写法（`v1.0.0-beta.14`，版本以 `go.mod` 为准），都能在 `view/` 里找到例子。本文件够用时，不要去读 MyGo 的源码。

本文件没有的，按这个顺序查：

1. `view/` 里已有的页面和组件，照着写。
2. MyGo 自带的文档，一个主题一个文件，只读需要的那一个：
   `$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)/docs/ui/<主题>.md`
   （常用：`layout` `styling` `text` `text-input` `image` `icon` `drawing` `scroll` `dialog` `overlays` `toast` `navigation` `transitions` `testing`；文案在上一级的 `docs/i18n.md`）。
3. 还不够，再到源码里 `grep` 那一个函数的签名，不要整个文件读。

用到一个本文件没有的写法并且验证可行后，在本文件加一两行。

## 1. 基本写法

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

- 元素在父元素的 `Children` 里按调用顺序创建，不用返回值拼装。容器是 `ui.Column`、`ui.Row`、`ui.Box`、`ui.ScrollView`。
- 样式是 `s.Attr`，可以用 `s.Of(…)` 合成一个变量复用（如 `rowLook`、`inputLook`）。后写的覆盖先写的，`.Style` 可以多次调用。
- 视图函数只运行一次。之后的变化靠信号，不靠重新运行。

## 2. 信号

| 写法 | 用途 |
|---|---|
| `ui.NewSignal(v)` | 可比较类型的状态。`Get()` 读并登记依赖，`Peek()` 只读，`Set(v)`，`Update(func(T) T)` |
| `ui.NewSignalFunc(v, equal)` | 不可比较的类型（核心的快照）。`equal` 为 `nil` 时每次 `Set` 都通知 |
| `ui.NewMemo(func() T)` | 从信号算出的值；页面从快照里取自己显示的那一部分时用它 |
| `ui.Effect(func())` | 依赖变了就重新运行；里面用 `ui.OnCleanup(f)` 登记清理 |
| `ui.WatchFunc(compute, apply, nil)` | 用一个信号去设另一个信号时用它，不用 `ui.Effect`：在 `Effect` 里 `Set` 会在运行时报「writes a signal」。`compute` 读，`apply` 里可以设。可比较的值用 `ui.Watch` |
| `ui.Untrack(f)` | 读而不登记依赖（如 `ui.Untrack(e.Router.CanGoBack)`） |

- 元素的文字、是否禁用、是否隐藏等参数既可以给值，也可以给 `func() string`、`func() bool`；给函数时它会随信号更新。例：`.Disabled(func() bool { return !ready() })`、`.Hidden(func() bool { … })`。
- 在事件回调里读信号用 `Peek()`，在视图和上面这些函数里用 `Get()`。
- 随信号变的样式：`s.Dynamic(func() s.Attr { … })`。
- 随信号出现或消失的一段界面：`ui.Show(cond, func() { … })`。
- 窗口：`c := ui.Current()`（只在视图函数里取，回调里用取好的 `c`）。`c.Now()`、`c.After(d, f)`（返回取消函数）、`c.Size()`、`c.SafeArea()`、`c.Post(f)`（从别的 goroutine 回到主线程）。计时一律用 `c.Now` 和 `c.After`，测试才能推进时间。

## 3. 常用样式

| 类别 | 函数 |
|---|---|
| 尺寸 | `s.Width` `s.Height` `s.Size(s.Px(w), s.Px(h))` `s.MinWidth` `s.MaxWidth` `s.MinHeight`；值可以是数字或 `s.Fill` |
| 弹性 | `s.Grow(1)` `s.Basis(0)` `s.NoShrink(true)` `s.Wrap(true)` `s.Gap` `s.GapX` `s.GapY` |
| 对齐 | `s.Align(s.Center)`（交叉轴）`s.Justify(s.Center)`（主轴，另有 `s.End` `s.SpaceBetween`）`s.AlignSelf` |
| 间距 | `s.Padding(上, 左右, 下)` `s.PaddingX` `s.PaddingY` `s.PaddingLeft`… `s.Margin` `s.MarginX` `s.MarginTop`… |
| 定位 | `s.Position(s.Absolute)` `s.Insets(0)` `s.Left` `s.Top` |
| 外观 | `s.Background` `s.Radius` `s.BorderWidth` `s.BorderColor` `s.Shadow` `s.Opacity` `s.Overflow(s.Clip)` |
| 文字 | `s.FontSize` `s.FontWeight(s.Semibold)` `s.FixedLineHeight` `s.LetterSpacing` `s.TextColor` `s.TextAlign(s.Center)` `s.SingleLine(true)` `s.NoWrap(true)` |
| 状态 | `s.Disabled(…)` `s.Focused(…)` `s.Invalid(…)` `s.Pressed(…)`；父元素调用 `.Group()` 后，子元素可用 `s.GroupPressed(…)` |
| 进出场 | `ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: …}})` 加 `s.Enter(s.Opacity(0))`、`s.Exit(…)`；位移用 `Pose: true` 和 `s.Y(…)`。`Enter` 要写在新出现的最外层元素上：父元素也是同一帧新建的，就不播放 |
| 元素在页面里移动并改变大小 | `ui.Transition` 的 `Position: true, Size: true`，例：结算时棋盘缩小（`view/page/result.go`）；窗口缩放引起的变化不播放 |

要点：

- 一行里要缩短的文字，给它 `s.Grow(1), s.Basis(0), s.MinWidth(0)`；可滚动的列给 `s.Grow(1), s.MinHeight(0)`。
- `s.Padding`、`s.Margin` 的参数顺序和 CSS 一样：一个值是四边；两个是上下、左右；三个是上、左右、下；四个是上、右、下、左。
- `s.LineHeight` 是字号的倍数，不是像素；误填像素时画面看不出来，但文字的点击范围会变得很高，盖住上下的行。
- `s.FixedLineHeight` 给多少行高就是多少，即使比字体本身的高度小，字的墨迹会伸出行外。字阶里的行高照设计值用，不要为了省空间再调小。
- 边框占盒子内部的空间。边框变粗时把内边距减去相同的量（见 `inputBorder`）。
- 颜色、字号、间距、圆角、阴影全部取自 `view/theme`，不写字面值；也不读 `runtime.GOOS`。`view/rules_test.go` 会检查这两条。

## 4. 先用本仓库已有的

| 要做的 | 用 |
|---|---|
| 按钮 | `component.PrimaryButton(component.Normal, 文字, onClick)`、`SecondaryButton`；尺寸 `Normal`（44）或 `Small`（36）。宽度、禁用在返回的元素上设 |
| 自己外观的可点区域 | `component.Pressable(onClick)`，里面的内容加 `component.Sink`（按下时下沉） |
| 输入框 | `component.TextInput(值信号, 占位文字, 错误文字函数或 nil, onSubmit 或 nil)`；返回的元素上设 `.Keyboard(ui.KeyboardPhone)`、`.Autofill(…)`、`.OnChange(f)` |
| 页头 | `component.Header(标题, onBack 或 nil, 右侧动作或 nil)`，右侧用 `component.HeaderAction` |
| 确认框 | `component.ConfirmDialog(open 信号, component.Confirm{…})` |
| 底部弹层 | `component.Sheet(open 信号, 标题, body, foot)`，跟皮肤走的用 `SkinSheet`。面板离窗口左右和底边各 10，四角都是圆角，安全区和键盘的避让已在里面；内容放不下时 `body` 滚动，主按钮放 `foot`，一直看得到。内容自己分区滚动的（聊天）用 `FixedSheet` |
| 提示 | `component.ShowToast(c, 文字)`；核心发来的状态码由 `view` 包统一提示，页面不用管 |
| 复制 | `c.WriteClipboard(文字)`（`c` 为 `ui.Current()`）；测试里用 `Tester.Clipboard()` 读出 |
| 棋盘 | `component.Board(棋盘数据, 皮肤, 是否显示路标, onTap)`，前三个是读信号的函数（如 `app.Skin.Get`）。占满父元素给它的地方，棋盘按宽高中较小的一个放到最大并居中。点和拖都只通过 `onTap` 报告格子，把它接到核心的 `LocalTap`、`OnlineTap` 等；`onTap` 传 `nil` 时棋盘只显示，点击落到下面的元素上（如系统设置里皮肤卡片的小棋盘）；落子动画由前后两份数据的差别得出，页面不用管。拖动松手后棋子停在松手处，等核心给出结果再落下或回原位。尺寸在 `view/theme/board.go`；棋盘以外的（名牌、头像、按钮、分段选择）在 `view/theme/game.go`，两套皮肤不同的由 `skin` 给出 |
| 自由摆棋 | `component.NewEditor(摆棋数据, 皮肤, component.EditorActions{Place, Move, Remove})`，页面自己的 `component.Board` 画棋盘（数据过一遍 `Shown`），另外三部分由它给：`Cover` 盖在棋盘上接指针，`Tray(宽屏)` 是棋子盒，拿起盘上的棋子（将帅除外）时换成移除区，`Carried` 放在整页最上面，只画拖着的棋子、不接输入。按下的元素会一直收到这次拖动，直到松手，所以从棋子盒拖到棋盘不用整页盖一层；位置都按窗口坐标算。测试里按标签（如「红方車，还可放 2 枚」「点这里移除」）取坐标后用 `tt.ClickAt`、`tt.Drag` |
| 铺场景图的悬浮面板页（回放、棋谱详情、模拟棋局） | 嵌入 `page` 包的 `panels`（`view/page/panels.go`）：`ground` 场景、`side` 侧栏位置、`panel`、`key`/`keyWhen`、`plainKey`、`text`、`dialog` |
| 棋盘外的单个棋子 | `component.Piece(直径, 皮肤, 棋子)`，画法与棋盘上的相同；`Dark: true` 是背面朝上的暗子。首页的卡片用它，皮肤取默认的 `skin.Of("")`；大小随窗口变时直径传 0，再用 `s.Dynamic` 给 `s.Size` |
| 从触发键升起的一列工具键（对局菜单） | `page` 包的 `gameMenu`：`ui.DialogBase` 加 `ui.AttachTo(触发键, Placement{Side: ui.SideTop, Offset: -键高})`，面板最下面是盖在触发键上的「关闭」键，所以打开时触发键显示为关闭；底托、键面、灰签的颜色在皮肤的 `Menu` 里 |
| 一方吃掉的棋子 | `component.Captured(名称, 棋子列表, 皮肤)`，三个都是读信号的函数；一行小棋子，后一个压住前一个的一点，换肤即时重画。元素的标签是名称加上各子的字（如「黑方吃子 兵」），测试用它找 |
| 几选一的短选项 | `component.Segmented(名称, 值信号, 选项, 选项的文字)`，宽度随父元素 |
| 两选一的设置（开启 / 关闭、显示 / 隐藏） | `component.Switch(名称, 当前值函数, 开的文字, 关的文字, onChange)`，宽 180。视觉规范 3.12 不做开关，它就是两段的分段选择；点已选中的一段不会调用 `onChange`。当前值来自核心的快照时用它，不用另建信号 |
| 列表行 | `component.ListRow(component.Row{Icon, Label, Value, Arrow, Danger}, onClick)`，除 `Label` 外都可省，自带下边的细线。`onClick` 传 `nil` 时只显示、不能点（如账号绑定页）。登录方式的行用 `Round: true` 放在浅色圆底上；微信、QQ 的官方标志用 `Picture`，原样显示，不着色。几选一的列表（如界面语言）给 `Checked`，选中的一行右侧显示对勾。禁用在返回的元素上设 |
| 带图的选择卡 | `component.ChoiceCard(component.Choice{Picture, Title, Text, Note, Selected}, onClick)`，高 85，图最高 65。点击只调用 `onClick`，选没选中由 `Selected` 说了算 |
| 在被点的元素下面展开的菜单 | `component.Menu(触发的元素, open 信号, 名称, body)`，`body` 里放 `ListRow`；行的 `onClick` 自己把 `open` 设为 `false`。下面放不下时展开在上面；点外面或按返回键关闭，那一下不会点到页面上 |
| 头像 | `component.Avatar(直径, func() *string)`；直径随皮肤变时用 `component.AvatarSized` |
| 字阶 | `component.TextStyle(theme.Text14)`；页面里用 `text(文字, 字阶, 颜色)` |
| 整页可滚动的内容 | `page` 包的 `scroll(func() { … })` |
| 竖排页面在宽窗口里居中成一栏 | `page` 包的 `column(func() { … })`，放在 `scroll` 里，最宽与首页相同 |
| 页脚的水墨远山 | `page` 包的 `hills.go`。内容从上往下排的页面：把内容包进 `hillsAfter(是否淡一档)(那一栏)`，山按这一栏结束的位置算高度；内容末尾有一块占满剩余高度的（棋谚）：`rest := hillsOver(false, 下边距)`，再用 `rest(…)` 包住那一块；位置自己算的页面（首页、匹配、房间）在页面根上调 `hills(func(宽, 高) hillsLook)`。山铺满它所在的元素并贴底，所以要放在页面根上或一直伸到页底的那一栏里 |
| 山亭、棋谚、亭下的头像 | `page` 包的 `pavilion(位置, 是否两人, 是否在动)`、`verse(文字, 位置)`、`seated(位置, 头像, 执子方)`（`pavilion.go`） |
| 不能点的主按钮样子（倒计时） | `component.PrimaryPlate(文字)`；房间里还不能开局的「开始对局」用 `component.UnreadyButton(文字)` |
| 好友对战的两张场景图 | `page` 包的 `landscape(sceneWifi)`、`landscape(sceneOnline)`，拉伸到元素的大小；引导页用 `.Mask` 让上下两边淡出 |
| 没有内容或没有权限的整页状态 | `page` 包的 `state(图标, 颜色, 是否带红色叹号, 标题, 说明, 其余)`（`wifi.go`） |
| 线条图标 | `page` 包的 `icon("路径")`（22 格、线宽 1.55）；别的格数或线宽用 `component.LineIcon(格数, 线宽, "路径")`，填实的用 `component.FilledIcon`；用 `ui.Icon(图标).Style(s.Size(…), s.TextColor(…))` 显示，颜色跟 `TextColor` |
| 图片 | 素材嵌入在 `assets` 包；`ui.DecodeBitmap(字节)` 或 `ui.MustParseSVG(字节)` 在包级变量里解一次，`ui.Image(图)` 显示。皮肤的场景图例外，按需解码，见第 8 节「皮肤的场景图」 |

没有外观的底层部件名字以 `Base` 结尾（`ui.ButtonBase`、`ui.TextInputBase`、`ui.CheckboxBase`、`ui.DialogBase`、`ui.ToastViewportBase`）。本应用的外观都从它们做起，不用 MyGo 带外观的成品部件。

## 5. 加一个页面

1. 在 `view/page/` 写 `func Xxx(e Env)`。页面要调用核心的新方法时，把它加进 `page.Core` 接口，并在 `view/view_test.go` 的 `fakeCore` 里补上。
2. 页面要读的快照，从 `view.App` 的信号经 `page.Env` 传进来（现在只传了 `Account`）。
3. 在 `view/pages.go` 的 `pages` 表里把该页的 `view` 从 `nil` 换成调用它的函数。路径、层级、标题已经在表里。带参数的页面路径是 `/room/<参数>`，用 `r.Param("arg")` 取。
4. 换页：用户点进下一页用 `e.Open(core.PageXxx, 参数)`；返回用 `e.Router.Back`；核心决定的换页由 `App.navigate` 处理，页面不自己做。
5. 路由是 `ui.Router`：`Push` `Replace` `Back` `CanGoBack` `Path`。`Path` 和 `CanGoBack` 会登记依赖。另有 `ReplaceForward(target)`：替换当前页，但过场按前进的方向走，用于返回不该回去的页面（启动页、登录页之后的第一页）。
6. 过场由 `Router.Transition` 决定，本应用没有设，用的是默认的 `ui.PageAuto`：路径加深时滑入，其余淡入。我们的路径不是层层嵌套的（`/home`、`/mode`、`/game`），所以现在各页之间都是淡入。`ui.PageSlide` 按前进后退的方向滑动，不看路径。换不换是设计上的决定，没有定之前不要改。
7. 要拦截系统的返回（对局页）：在页面里 `backKeys(f)`，它拦下系统返回（`ui.KeyBack`，手机的侧滑也走它）和桌面上路由自己的两个返回键（Cmd+[、Alt+左）。桌面上关窗口就是退出应用，是另一条路，不能当作返回：页面用 `e.BeforeClose(f)` 登记，`f` 返回 `false` 就先不关（自己弹确认框，确认后调用 `e.Quit`）；离开页面时不要登记回 `nil`：旧页在新页建好之后才销毁，会清掉新页刚登记的，而 `MayClose` 只认登记时所在的页面；`main.go` 的 `Window.OnClose` 通过 `App.MayClose` 问它。对局页用 `newExits` 一起处理退出、认输和关闭应用三个确认框。弹层里用 `panel.OverlayShortcut(0, ui.KeyEscape, f)`；Escape 同时就是 Android 的返回键。

核心在自己的 goroutine 里发快照和通知，`view.listener` 用 `App.post` 把它们转到主线程。页面里不要自己开 goroutine 改信号。

## 6. 文案

- 三个文件 `locales/zh-Hans.json`（源语言）、`en.json`、`zh-Hant.json`，键用小驼峰（`pageLogin`）。改完运行 `go tool mygo generate`，再运行 `go tool mygo i18n check`。
- 生成的是函数：`locales.PageLogin`（`func() string`，可以直接当文字参数传，切换语言时自动更新）；带参数的如 `locales.ResendIn(n)`。
- 日期和数字交给文案按当前语言写，不用 `time.Format`：占位符类型写 `DateTime`，文案里写 `{date, date, ::MMMd}`（简体「12月5日」、English「Dec 5」）；英文里随数量变的词用 `{n, plural, one {# move} other {# moves}}`。
- `make check` 运行 `go tool mygo i18n check -generated`，它的警告（如某个语言缺一条文案）也算失败；`locales/catalog_test.go` 检查三个文件的键相同。
- 状态码 `room-full` 的文案键是 `code_room_full`，由 `view/codes.go` 的 `codeText` 取。新增状态码要在三个文件里都加。

## 7. 自己画

```go
ui.Box().Style(…).Draw(func(p *ui.Painter, r ui.Rect) {
	p.Fill(r, theme.Paper, theme.RadiusSm)        // 填充，最后一个参数是圆角
	p.Border(r, theme.LineCard, 1, theme.RadiusSm) // 描边
	p.Line(x1, y1, x2, y2, 1, theme.Gold)
	p.StrokePolyline([][2]float32{{x, y}, …}, 1, theme.Gold)
	p.StrokePath((&ui.Path{}).MoveTo(x, y).LineTo(x2, y).Dash(0, 4, 4), 1, 颜色)
	p.FillRadialGradient(r, ui.RadialGradient{Stops: []ui.GradientStop{{Color: a}, {Color: b, At: 1}}}, 圆角)
	p.Clip(r, 圆角, func() { … })
})
```

- `r` 是元素自己的矩形。`p.Disabled()`、`p.Pressed()` 可以读元素的状态。颜色的透明度：`theme.Gold.Alpha(0.5)`。
- `p.Line` 只画横线和竖线，斜线画不出来（首页模拟棋局的九宫斜线试过）；斜线用 `p.StrokePolyline`。
- 直线和折线用 `p.Line`、`p.StrokePolyline`，不要用 `p.StrokePath`。每个 `StrokePath`、`FillPath` 都要占一块遮罩，数量多、每帧都变时遮罩不够用，会退回到 CPU 上画。棋盘的格线、落子标记这类线条都用折线；要断开的线在点之间放一个 NaN 点。曲线和虚线才用路径。

- 画面里要缩放或旋转一块内容：`p.Transform(ui.Rotation(度).Then(ui.Scaling(k, k)).Around(x, y), func() { … })`，中心点不动（棋盘上的印章这样盖下去，见 `view/component/stamp.go`）。MyGo 没有噪声和模糊滤镜，视觉稿里靠滤镜做的毛边和晕，只能用形状和透明度近似。
- 只在一段时间里出现的东西（印章、晃动、棋盘上的文字）：状态里记开始时间，`Draw` 里按 `p.Now()` 算到哪一步，结束时把状态清掉；停着不动的那一段用 `p.RepaintAfter(剩余时间)`，不要每帧重画；剩余时间为 0 时不要调它（时钟不会前进，会一直重画），改用 `p.AnimationFrame()`。

## 8. 字体、棋盘和拖动

这一节的写法来自技术验证样例（工作区的 `spike/mygo-verify/main.go`），已在三个平台上验证过。样例只是验证用的，照它的写法，不要照搬它的结构，也不要照它写死颜色。

**字体**

- 楷体、宋体的子集在 `assets/fonts/`（TrueType），由 `view/component/font.go` 在程序启动时登记（`ui.RegisterFont`）。字体族和登记名的对应关系只写在那一处。
- 子集只收三份文案表里的字、界面代码（`view/`）字符串里的字（棋子、楚河漢界、路标数字）和英文、数字、标点，由 `go run scripts/font_subset.go` 从原始字体生成。改了文案表要重新生成：`scripts/fonts_test.go` 在文案里有子集外的字时不通过。用户输入的字（昵称、聊天、棋谱名）不收，由系统字体补上。
- 使用：字阶走 `component.TextStyle`，它已带字体族；不在字阶里的字（棋子、楚河漢界）用 `component.Font(theme.FamilyKai)`。字体里没有的字由系统字体补上，不会出现方块。
- 霞鹜文楷打包进应用不能沿用原名，生成脚本把文件名和字体内部的名字改成 XJ Kai，字形没有动。两份许可文本由 `mygo.json` 的 `resources` 带进每个平台的安装包。

**在画布上写字**

```go
l := ui.ShapeText("帥", s.Of(component.Font(theme.FamilyKai), s.FontSize(size)), 0) // 0 是不换行
p.Text(l, cx-l.Width/2, cy-l.Height/2, 颜色)                        // 居中
```

排好的文字可以反复画。同一个字、同一个字号只排一次，存起来复用，不要每帧每个棋子都排。

**皮肤**

- 当前皮肤是信号 `App.Skin`（`*skin.Skin`），对局页的颜色都从它取，不从 `view/theme` 取。皮肤里没有的部分是零值，透明，照画即可，不用判断是哪一套皮肤。`view/skin` 只负责组合，颜色值都在 `view/theme`，名字和 Design System 的 `tokens.json` 一致（`game-`、`board-`、`piece-`、`chunxiao-` 开头的条目；名字里带 `shanting`、`chunxiao` 的只属于那一套皮肤，不带的两套各有一个值，从 `theme.Skins[编号]` 取），`view/rules_test.go` 会检查。山亭夜弈的场景是背景图 `assets/bg-game-pavilion.jpg`，在皮肤里是 `Scene.Picture`；海棠春晓另有一张宽窗口用的横图 `Scene.Wide`，三栏时换用，铺满窗口。海棠春晓的棋盘是瓷面（`Board.Porcelain`），竖向布局里双方名牌在棋盘上下（`Skin.Stacked`），弹层有自己的样子（`Overlay.Own`：对局页里的按钮、面板、确认框用 `component.SkinButton`、`SkinSheet`、`Confirm.Look`，没有棋盘的页面仍用 `PrimaryButton`、`Sheet`）。棋盘的尺寸也由皮肤给，算棋盘位置时要把皮肤传进去（`component.BoardGrid`、`BoardAspect`）。
- 在样式里用：`s.Dynamic(func() s.Attr { return s.Background(sk.Get().Overlay.Face) })`。
- `Draw` 里读信号不登记依赖，换肤不会自己重画。里面用 `Peek()`，另写一个 `ui.Effect(func() { sk.Get(); board.Repaint() })`。例子见 `view/skin_test.go`。
- 背景要画到手机的状态栏和底部横条下面：绝对定位的盒子，四边取 `SafeArea` 的负值（见 `page.scene`）。

**皮肤的场景图**

- `skin.Picture` 只留着嵌入的 JPEG，要画时才调用 `Bitmap()` 解码，不在启动时解。它自己只有弱引用：谁显示谁持有，没人持有后由垃圾回收收走，再用时重新解码。
- 对局类页面共用 `page` 包里的 `scenes`，只留当前皮肤显示过的图（竖版、横版）。页面自己不要留：路由会缓存离开的页面。
- 设置页的皮肤预览不解码场景图，用单独的小图 `Scene.Preview`（`assets/bg-preview-*.jpg`，360×320，是竖图中间的一段，做法写在 `assets/assets.go`）。场景图改了要重新生成，`view/skin` 的 `TestPreviews` 会比对两者。设置页同时持有两套皮肤的小图，所以用 `r.KeepAlive(false)`，离开后整页丢掉。
- **画场景时不解码，也不等解码。** 一张场景图解码要 11 到 20 毫秒，一帧没有这么多时间。`sceneView.picture()` 立刻返回：图在缓存里就用图；不在就先画这张图的「粗图」（`Scene.Rough`、`Scene.WideRough`，`assets/bg-low-*.jpg`，整张场景缩到四分之一宽，解码不到 1 毫秒），同时让另一个 goroutine 去解码。解完用 `c.Post` 回主线程放进 `scenes`，再改信号 `sceneArrived`，页面重画成正图。棋盘、名牌的位置不变。主线程上只用 `Picture.Ready()`（不解码、不等待）；`Picture.Load()` 会阻塞，只在别的 goroutine 里调用。
- 一张图有四种状态：已在缓存；正在解码（`scenes.loading`，同一张图同时最多一个 goroutine，反复重画、反复改窗口大小都不会多开）；解码失败（`scenes.failed`，不会每帧重试，下次走近棋盘页时 `PrepareScene` 再试一次）；还没要过。
- 提前准备：首页停留 0.4 秒后（`homeRest`），准备当前皮肤、棋盘页将用的那一种布局的一张图，从首页直接进模拟棋局、人机对局、对局记录时图已经在了。走到玩法页、匹配页、房间页、棋谱和对局记录列表、对局页本身时也调用 `page.PrepareScene`。桌面上按用户存下的棋盘窗口尺寸选竖图或横图。不会同时准备两套皮肤或两种方向。
- 首页的那次准备是一个可取消的延时：离开首页就取消，再回来重新计 0.4 秒，同时最多一个在等。到点时如果期间收到过内存警告（`memoryWarnings` 变了）、应用在后台或窗口看不见，就不做：没有人要这张图，真进棋盘页时会按需加载。
- 后台解码回来时要核对：`scenes.gen` 变了（内存警告、换了皮肤）就丢掉结果，不放回缓存；还在显示的页面重画时会自己再要。回调只写缓存和信号，不碰页面，所以页面已经离开也没关系。
- 图缩到一半以下显示时，画面里只有缩小的那一份，不会替你留住原图，要自己存一个 `*ui.Bitmap`。
- 不对场景图用 `ReleasePixels`：MyGo 在窗口静止 2 秒后会放掉显卡里的纹理，像素也没有了的话，之后每次重画都要先重新解码，走子会卡一下。
- 手机内存不足时 `main.go` 的 `OnMemoryWarning` 调用 `view.ReleaseMemory`：放掉没有页面在显示的场景图（`page.ForgetScenes`）和解码好的棋子语音。正在显示的图由画面自己持有，不受影响。

**声音、定时器和启动时的资源**

- 棋子语音分两层。资源是整个应用的：`voiceBank` 在后台逐条解码，将军、绝杀、困毙、吃子在前，解码时不持锁；走子时只取已经解好的，没解好的这一步不报，也不补报；退出对局不丢资源。播放状态是一局棋的：`voicer` 记着刚抬起的那步棋、等着播的那一句（落子后 60 毫秒）和上一步的时间；`voices.clear()` 把这些全部清掉并停掉正在播的一句。
- 什么时候清：离开有棋盘的页面、同一页上换了一局（人机重新开始、关闭对局、联网对局编号变了）、关掉语音或落子音效。写在 `view/view.go` 的几个 `Watch` 里。对局结束本身不清，绝杀、将军照常播完；菜单、确认框这类弹层也不清。
- 模拟棋局从摆棋、开始、重新开始到结束都在同一页，路由不变，所以另看 `Study` 快照：`Active` 或 `Playing` 变了，或主线从有着法变成空（`Total` 归零，只有重新开始会这样；回到首步、前后翻看、改走另一着都不会）就清。沙盘看 `Sandbox` 快照：打开、关闭、重置（试走从有变空）时清。不要用 `Ply == 0` 判断重新开始。
- `voiceBank` 同时只有一个 goroutine 在解码。内存警告时 `forget()` 立刻让它失效，但它要解完手上这一条才退出；这期间再来的 `prepare()` 只记下「还要」，由它退出时接着启动新的一轮。`forget()` 之后没人再要，就不会自己重新加载。
- 读不出或解不了的语音跳过并计数：`settled()` 表示这一轮结束了（含失败数），`ready()` 只有全部成功才为真。等加载结束要等 `settled()`，等 `ready()` 在有坏文件时永远等不到。失败的不会每步重试，`forget()` 之后才重新加载。
- `audio.DecodeSound` 和 `ui.DecodeBitmap` 都只是对字节的计算，MyGo 的文档写明可以在任何 goroutine 调用；改信号、动页面仍然只在主线程。
- 落子声、倒计时声、拒绝声首次解码不到 0.3 毫秒，仍在第一次播放时解码。
- 棋钟的界面刷新用 `page.ticker`：要随时间变的地方在计算时调用 `tick.now()`，有人读才有定时器，没人读（不计时、已结束、棋钟没走）下一拍就停。它只管界面：真正的计时在核心和服务器，页面看不见时照常走。页面「看得见」由 `Env.seen()` 统一判断，三个条件都要满足：路由正显示这一页（`Env.Shown`，即 `Route.Active`，被别的页面盖住为假）、窗口没有整个隐藏（`c.WindowHidden()`）、应用在前台（`Env.Away`）。看不见时不设定时器，也不触发任何绑定；重新看见时按当时的时间立刻重算一次，不补跑漏掉的每一拍。菜单、确认框盖着棋盘不算看不见。不要再写一上来就循环的 `c.After`。
- 这三个状态是三回事：手机进后台由 `mygo.Power.OnSuspend` / `OnResume` 通知，窗口不一定同时报隐藏，所以 `view.New` 里注册一次，经 `a.post` 回主线程改 `Env.Away`；`Env.Suspends`（进后台的次数，复盘自动播放靠它暂停）照旧。不要轮询，也不要在页面里再注册一次。
- 最后十秒的滴答声和震动（`countdown`，`view/page/plate.go`）也看 `Env.seen()`：看不见时即使收到新的对局快照也不响、不震，对局状态照常更新；重新看见后不补响，之后的每一秒照常。
- 包级变量里不解码图片：头像、微信和 QQ 图标用 `sync.OnceValue`，第一次显示时解码。首屏要用的字体、标志和线条图标仍在初始化时准备。
- 桌面窗口的尺寸和位置（`view/window.go`）只在和上次存的不一样时才写；写失败不算存过，下次离开棋盘页再写。读到了数据、读到「没有」（`platform.ErrNotFound`）或读到的不是尺寸，才记住结果不再读；其他错误当作临时故障，下次再读。读失败时棋盘窗口按默认尺寸打开，用户没动过就不写回，免得默认尺寸盖掉原来存的；用户调过才写。

**性能的测法和标准**

- 解码成本看 `go test ./view -bench 'Decode|FirstMove' -benchmem`：场景图 11 到 20 毫秒、7 到 9 MB；预览图和粗图约 1 毫秒、不到 1 MB；走一步棋在主线程上的语音开销不到 1 微秒。
- `BenchmarkFirstMove` 分三种：`first-of-a-game`（全新的语音库和播放状态，看 `main-ns/op`，那是主线程的部分；`ns/op` 含等后台任务收尾）、`lines-not-ready`（后台正在解码）、`lines-ready`（已全部解好）；完整解码的成本看 `BenchmarkDecode/voices-all`。基准里会起后台任务的，每一轮都要用可控的解码器并等它结束（`settleBank`），不留到下一轮，也不靠屏蔽日志。
- 「不等待」不用计时来测，用卡住的解码器来测：解码不放行时页面照样出帧（`TestBoardPagesNeverWaitForTheScene`、`TestFirstMoveDoesNotWait`）。计时受机器影响，不写进断言。
- 定时器用 `tt.Timers()`，绑定用 `tt.Stats().Bindings`：首页静止、不计时对局、结束后、页面看不见时都应为 0（`view/clock_timer_test.go`）。
- 冷启动的测量要先放掉缓存并确认真的重新解码了：`ReleaseMemory()` 后两次 `runtime.GC()`，测试里再用 `Picture.Forget()`。分开记首帧时间和正图就绪时间，不要把画粗图的那一帧算成加载完成。
- 这些都是 MyGo Tester 里的结果，不是真机帧率。

**画图片和投影**

- `p.Image(图, 矩形, ui.Cover)` 画位图或 SVG。
- `p.Shadow(矩形, 圆角, x, y, 模糊, 扩散, 颜色)`，和 CSS 的 box-shadow 一样，只画在矩形外面。
- 径向渐变的圆心：`ui.RadialGradient{…, Center: ui.Point{X: 0.38, Y: 0.34}}`，是矩形内的比例。

**指针和拖动**

```go
ui.Box().Ref(&board).Label("棋盘").Draw(draw).OnPointer(func(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:   // 按下
	case ui.PointerMove:    // 移动
	case ui.PointerRelease: // 松开
	case ui.PointerCancel:  // 被系统打断，当作没有落子
	}
})
```

- `ev.X`、`ev.Y` 是相对元素自己左上角的坐标。`Draw` 收到的矩形 `r` 是窗口里的坐标，所以画的时候要加上 `r.X`、`r.Y`。两处用同一个算格距的函数，传进去的矩形原点不同。
- 不动的底（棋盘和棋线）和会动的棋子分成叠在一起的两个元素，拖动时只重画棋子那一个。
- `board.Bounds()` 取元素的大小；数据变了但没有信号通知时用 `board.Repaint()` 重画。
- 鼠标和手指都走这一套，不用分开写。

**动画**

在 `Draw` 里用 `p.Now()` 取这一帧的时间算位置，动画没结束就调用 `p.AnimationFrame()` 要下一帧。不要用 `time.Now()`：测试推进不了真实时间。

**测试**

- `tt.Drag(起点, 终点)` 按下、移动、松开；分开做用 `tt.Press(点, 0)`、`tt.MoveTo(点)`、`tt.Release(点)`。坐标是窗口里的，先用 `tt.Find("棋盘")` 取到棋盘的矩形再换算。
- 松在棋盘外：`tt.Drag` 的终点给一个棋盘外的点。
- `tt.FrameRequested()` 看 `Draw` 里的动画是否还在动；`tt.Animating()` 只看样式过渡和 `ui.OnFrame`，不算 `p.AnimationFrame()`。

## 9. 测试

```go
tt := ui.NewTester(view, 360, 740) // 不开窗口
t.Cleanup(tt.Close)
tt.SetLocale("zh-Hans")
```

| 做什么 | 用 |
|---|---|
| 找元素 | `tt.Find("文字或标签")` 返回矩形；`tt.HasText(s)`；`tt.Texts()` 列出窗口里的全部文字，失败信息里带上它 |
| 点 | `tt.Click("文字")`，或 `tt.ClickAt(点)`；手指用 `tt.FingerDown` `tt.FingerUp` |
| 输入 | `tt.Focus("标签")` 后 `tt.Type("…")`；按键 `tt.Key(0, ui.KeyEnter)` |
| 时间 | `tt.Frame()` 走一帧；`tt.Advance(d)` 推进时间，过场动画和 `c.After` 都跟着走 |
| 看像素 | `tt.Image().RGBAAt(x, y)` |
| 查写法上的错 | `tt.Untracked()` 列出在视图函数里直接读了信号、之后不会再更新的位置；`tt.DisposedMemos()` 列出所属界面已经销毁后还在用的 memo。新页面的测试里断言这两个都为空 |
| 其他 | `tt.Resize(w, h)`、`tt.SetInsets(上, 右, 下, 左)`、`tt.Checked("标签")`、`tt.Focused("标签")` |

- 页面的测试在 `view/` 包里，用 `start(t)` 得到假的核心、`App` 和测试窗口；核心发通知用 `notify`。组件的测试在 `view/component/component_test.go`，用那里的 `start`、`find`、`pressEach`。
- 核心发完通知或换页后，先 `tt.Frame()` 再 `tt.Advance(time.Second)`，等过场结束再断言。
- 测试窗口的时钟不是真实时间（从 1970 年的某一刻开始，只随 `tt.Advance` 走），真机窗口的 `c.Now()` 才是 `time.Now()`。拿核心快照里的设备时间（如匹配的 `Since`）和 `c.Now()` 比时，测试里用 `App.window.Now()` 造这个时间，不用 `time.Now()`。
- 桌面窗口的真机检查可以用 MyGo 的 `plugins/automation`（只在临时构建里引入，不提交）：屏幕锁着也能点和截图，但没有画面时进场动画不走，弹层里的按钮要按名字点，不按坐标。
- 元素要能被找到，得有文字或 `.Label(…)`。装饰性的元素加 `.AccessHidden(true)`。
- `tt.Advance(d)` 末尾自带一帧，每次点击、按键、`tt.Frame()` 也各走 16 ms：卡着定时器前后一两百毫秒断言时要把这些算进去。

## 10. 已经踩过的坑

- 不要在视图函数里直接写信号（`sig.Set(…)`）。初值在创建信号时给，能算出来的用 `ui.NewMemo`，其余放到事件回调里。`go tool mygo vet` 会报这种写法，`make check` 会运行它。
- 在 `ui.Effect` 里读一个值又去设它，会无限重跑。读的时候用 `ui.Untrack`，并且只在值确实变了时才设（见 `view.scale`）。
- 滚动视图会伸到屏幕上下的安全区下面。要内容至少铺满一屏，取外层盒子的高度做 `MinHeight`（见 `page.scroll`）。
- 可点区域本身不要随按下移动，只让里面的内容下沉；否则按在边缘时松手会落到区域外，点击不成立。
- 按住回车会连续触发，按钮和输入框用 `.OnKey(onePress)` 只算一次。
- 没有人处理的 Escape 不再让输入框失去焦点（beta.13 起）。要在 Escape 时收起键盘或失焦，在输入框的 `OnKey` 里自己处理。
- 存成用户选的文件：先写到 `mygo.App.Path(mygo.PathCache)`，再调 `mygo.Dialog.SaveCopy(路径, 文件名)`，五个平台通用；它会一直等到用户选完，要放在 goroutine 里，取消时返回空路径（`view/savefile.go`）。
- `ui.Popover`、`ui.PopoverBase` 和 `ui.MenuBase` 点外面关闭时，那一下会继续落到下面的页面上。要拦住它，在 `ui.DialogBase` 里用 `ui.AttachTo` 把面板挂到触发的元素旁（见 `component.Menu`）；点触发元素本身不算「外面」，要在背景上另外处理。
- 弹窗要放到页面里某个元素的位置上时，用 `backdrop.Placer(…)` 自己摆 `panel`：`Place` 里读那个元素的 `LayoutBounds()`，窗口、皮肤等变化时在 `ui.Effect` 里调 `backdrop.Relayout()`。棋手名片在三栏窗口里就这样盖在左栏中间，点外面、Esc、焦点归还仍由 `ui.DialogBase` 管（`view/page/playercard.go`）。
- 相机扫码用 `plugins/camera`：它是一个网页视图，自己申请权限，并给 Android 加 CAMERA 权限和 androidx 依赖；用户拒绝时只在画面里显示，不通知应用。识别结果在别的 goroutine 里到，用 `c.Post` 回到界面；元素移走时要调 `Destroy`（见 `view/wifi.go`、`view/page/wifi.go`）。
- 弹窗在关闭动画期间还能收到点击，回调里先看 `open.Peek()`。
- 返回之后路由还留着那一页（最多十页），`ui.OnCleanup` 这时不会运行。离开页面就要停的事，记下自己的路径，用 `ui.Watch` 看 `e.Router.Path()` 是否还是它（`view/page/library.go`、`replay.go`）。
- `component.Pressable` 是横排：`s.Justify` 管左右，`s.Align` 管上下。
- 要保留原色的 SVG 用 `ui.Image(func() ui.ImageSource { … })`；`ui.Icon` 会把整张图染成一种颜色。
- `ui.List` 的行按键复用，键不变而内容变了的行会重做。列表项用能直接比较的小结构体，勾选这类随时变的状态放在行里用信号读（`ui.Set`），长按进入多选时行不会被换掉。
- 在 `ui.WatchFunc` 的 `apply` 里调用 `component.ShowToast`，窗口里还没有出现过提示时这条提示不显示。随核心快照变化的提示放进 `c.Post`（`view/page/simulation.go` 的 `say`）。
- `tt.FingerDown` 等发出的事件 `ev.Pointer` 不是 `ui.PointerTouch`（真机上是），按手指区分的画法在测试里走不到。
- 界面不整体缩放：页面按窗口的实际宽度（DIP）排，卡片和列表行随宽度拉伸，放不下的页面滚动；不用 `Context.SetZoom`。
- 带棋盘的页面先用纯函数算出各部分的位置（`view/page/layout.go` 的 `gameLayoutOf`、`studyLayoutOf`），元素用 `at(func() ui.Rect)` 绝对定位，取位置的函数读 `pageRoom()`，窗口一变自动重排，元素不重建。新增部分时在算位置的函数里加，不在页面里临时算。
- 不带棋盘的页面随高度变化的尺寸：`by := byHeight()`，再写 `by(func(f float32) s.Attr { return s.Height(76 + 34*f) })`，`f` 从 548 高时的 0 到 840 高时的 1（`view/page/layout.go` 的 `grownAt`），两头的数值各页自己定。位置全由窗口大小决定的页面（好友房间、匹配）不量内容，用纯函数直接算（`room.go` 的 `roomLayoutOf`、`mode.go` 的 `matchLayoutOf`），元素用 `at` 定位。需要量的时候，量的东西不能反过来依赖算出的间距，否则会来回跳。
- 登录后要接着打开的面板：在 `e.LogIn` 的回调里先 `e.goOn(面板名, 0)` 再 `e.Open(页面)`，页面建的时候 `if e.goesOn(面板名, 0) { 打开 }`。只生效一次，不要在回调里直接提交。
- 要整块放大或缩小的面板用 `s.Scale` 加 `s.Origin`：排版按原尺寸，画出来和点击区域都跟着缩放。缩小时按钮会不足 44，要加高（`panels.high`）或用 `s.HitSlop` 补。
- 共用的弹层和确认框（`SkinSheet`、`FixedSheet`、`ConfirmDialog`）的位置和大小由 `skin.Overlay.Spot` 给，零值是默认位置；研究与复盘的页面在 `Env.spot` 里设。
- `s.Justify(s.End)` 的行，内容比行宽时不会向左溢出，要给行留够宽度（`study.sandboxKey`）。
- `el.Size()` 每调一次给一个新的读取器，新的在下一次排版前是空的。要在 memo 或 effect 里读元素的大小，建好元素后取一次存起来再读（`hills.go`、`pavilion.go` 的 `verse`）。量出来的大小要到下一帧才到，依赖它的东西第一帧先按 0 画，测试里截图前多走一帧。
- 绝对定位的子元素相对它的父元素，不是相对页面。要贴页面底边的东西放在页面根上。
- 几层半透明的东西叠在一起，后面的会从前面透出来。要和设计稿里「整组一个透明度」一样，前面那层用预先和底色调好的不透明颜色画（`pavilion.go` 的 `washed`），或者整层用 `s.Opacity`。
- 只有一部分在动的画：把动的那一层单独做成一个元素，用 `p.AnimationFrameRate(30)` 要帧，别的层不会跟着重画（`pavilion.go` 的雾）。
- 要知道一段文字被省略没有，测试里拿不到。必须完整显示的文字用 `s.NoWrap(true)`、不设宽度，自己用 `ui.ShapeText(文字, 样式, 0).Width` 量宽度再决定字号或位置（`pavilion.go` 的 `wide`、`fitted`）；测试里同样量一次，和 `tt.Find` 得到的框比较。`tt.Find(按钮上的字)` 得到的是文字的框，不是按钮的。
- 文字末尾的空格不画。拼接的几段文字之间要留空格时用不换行空格（`\u00a0`）。
- 英文不用楷体：打包的楷体子集没有拉丁字母，会落到系统字体。`latinText()` 判断当前是否拉丁文字。
- 元素上下淡出：`el.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: …}})`，只看渐变各点的透明度（引导页的场景图）。
- `tt.Focus`、`tt.Click` 不认输入框的占位文字。输入框上面有同名的标题时，给输入框另一个 `Label`（加入 Wi-Fi 房间页的地址输入框用占位文字作名字）。
- `Row` 的子元素默认不拉满高度，要整高的栏加 `s.Align(s.Stretch)`。`Column` 里的元素不要写 `s.Basis(0)`：那是高度，会把固定高度压成 0。
- `tt.Find`、`tt.Click` 按读屏顺序取第一个同名元素，标了 `AccessHidden` 的文字也算。标题和按键同名时测试会点错，读屏也分不清，给它们不同的名字。
- macOS 上 `DisableMaximize` 在开窗时不生效（之后设置的可全屏又把绿色按钮打开了），开窗后要再调一次 `SetMaximizable(false)`，按钮才是灰的。窗口打开后 MyGo 不能再关掉「可全屏」，菜单或快捷键仍可能进全屏：`main.go` 在 `OnEnterFullScreen` 里隔一秒再 `SetFullScreen(false)`；在事件里直接调用不生效。
- 按下输入框下面的按钮会让输入框失去焦点，键盘收起、页面下滑，这一下就落空了。对同一页或同一弹层里输入框的文字起作用的按钮（加入、发送、登录、保存等）加 `.KeepFocus()`；关闭、返回、取消这类按钮不加，键盘随它们收起。
- `s.Grow` 的元素从 0 宽开始长，不看内容；要让长文字的按钮多占一点，不要给它 `s.MinWidth(0)`，文字用 `s.NoWrap(true)`（`s.SingleLine(true)` 会缩成省略号），里面那层用 `s.Grow(1)` 而不是 `s.Width(s.Fill)`。
