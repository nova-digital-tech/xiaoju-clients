package page

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The ways a game ends for the user, which index skin.Skin.Seals.
const (
	won = iota
	lost
	drawn
)

var sealText = [...]func() string{won: locales.SealWin, lost: locales.SealLoss, drawn: locales.SealDraw}

// How a result comes up, from the moment it may show: the board draws in, the
// seal comes down, the text and the keys fade in.
const (
	resultShrinkAt = 100 * time.Millisecond
	resultShrink   = 410 * time.Millisecond
	resultSealAt   = 460 * time.Millisecond
	resultSeal     = 245 * time.Millisecond
	resultInfoAt   = 540 * time.Millisecond
	resultInfo     = 320 * time.Millisecond
)

var resultEase = ui.CubicBezier(0.2, 0.75, 0.24, 1)

// ending is how a game page shows its game's end, in the page itself (P21):
// the board draws in, with the seal at its lower right edge, and the result
// with what to do next takes the place of the game's tools. A press on the
// board enlarges it again to look at the final position (看棋盘) until another
// press, 回到结算 or Back. The state is the page's, so that a window changing
// its layout keeps it.
type ending struct {
	showing, peeking *ui.Signal[bool]
	c                *ui.Context
	live             bool      // the page has shown the game going on
	still            bool      // the system asks for less motion, as last drawn
	at               time.Time // when the result came up; zero for one that shows at once
}

func newEnding() *ending {
	return &ending{showing: ui.NewSignal(false), peeking: ui.NewSignal(false), c: ui.Current()}
}

// ended is whether the end shows, enlarged board or not.
func (r *ending) ended() bool { return r.showing.Get() || r.peeking.Get() }

// over follows the game: the result shows when it ends and goes with it. That
// of a game found over does not move.
func (r *ending) over(now bool) {
	switch {
	case !now:
		r.live, r.at = true, time.Time{}
	case r.live:
		r.live = false
		if !r.still {
			r.at = r.c.Now()
		}
	}
	r.peeking.Set(false)
	r.showing.Set(now)
}

func (r *ending) peek() {
	r.peeking.Set(true)
	r.showing.Set(false)
}

func (r *ending) back() { r.over(true) }

// age is how long the result has been up; a long time for one that does not
// move.
func (r *ending) age(now time.Time) time.Duration { return now.Sub(r.at) }

// do is then, which does nothing until the keys begin to show: a press meant
// for the game must not hit a key not yet seen.
func (r *ending) do(then func()) func() {
	return func() {
		if r.age(r.c.Now()) >= resultInfoAt {
			then()
		}
	}
}

// orBack is what the system's Back does on the page: it brings the result back
// while the board is enlarged, and leaves otherwise.
func (r *ending) orBack(leave func()) func() {
	return func() {
		if r.peeking.Peek() {
			r.back()
			return
		}
		leave()
	}
}

// keys are the system's Back, the swipe on a phone and the router's own keys;
// on a result Escape does the same.
func (r *ending) keys(leave func()) {
	back := r.orBack(leave)
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)
	r.escape(back)
}

func (r *ending) escape(back func()) {
	ui.Shortcut(0, ui.KeyEscape, func() {
		if r.showing.Peek() || r.peeking.Peek() {
			back()
		}
	})
}

// resultKey is a key of a result.
type resultKey struct {
	label  func() string
	do     func()
	danger bool
	off    func() bool // cannot be used now; nil for never
	show   func() bool // is there at all; nil for always
}

// resultParts is what a result says and offers.
type resultParts struct {
	board   func() board.Snapshot
	outcome func() int // won, lost or drawn; nil for no seal
	result  func() string
	detail  func() // below the result; nil for none
	first   resultKey
	rest    []resultKey
	review  *resultKey // beside 回到结算; nil for none
}

// boardWidth is how wide the board of a portrait window is during a game, where
// the page's other parts take rows of the height.
func (r *ending) boardWidth(e Env, rows float32) float32 {
	v, in := r.c.Size().Get(), r.c.SafeArea().Get()
	return max(0, min(v.Width-in.Left-in.Right-2*theme.Space8, component.BoardAspect(e.Skin.Get())*(v.Height-in.Top-in.Bottom-rows)))
}

// boardArea is the board, which content makes, in the middle of its parent, with
// above, when not nil, over it while the game goes on. rows is how much of a
// portrait window's height the page's other parts take during a game: the
// result's board is a part of the size that leaves. In a wide window it is nil.
func (r *ending) boardArea(e Env, layout func() int, rows func() float32, p resultParts, above, content func()) {
	stacked := func() bool { return rows != nil && r.stacked(e) }
	ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
		if stacked() {
			return s.Height(s.Auto)
		}
		return s.Height(s.Fill)
	}), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		if above != nil {
			ui.Show(func() bool { return !r.ended() }, func() {
				ui.Box().Style(s.Width(s.Fill), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if stacked() {
						return s.MarginBottom(theme.StackAbove)
					}
					return s.MarginBottom(theme.Space8)
				})).Children(above)
			})
		}
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Dynamic(func() s.Attr {
			if stacked() {
				w := r.boardWidth(e, rows())
				return s.Of(s.Grow(0), s.NoShrink(true), s.Height(w/component.BoardAspect(e.Skin.Get())))
			}
			if !r.ended() {
				return s.Of()
			}
			a := ui.Animation{Duration: resultShrink, Ease: resultEase}
			if r.showing.Get() && r.age(r.c.Now()) < resultShrinkAt {
				a.Delay = resultShrinkAt
			}
			move := ui.Animate(&ui.Transition{Position: true, Size: true, Animation: a})
			if layout() == bandWide {
				part := float32(100)
				if r.showing.Get() {
					part *= theme.ResultBoardWide
				}
				return s.Of(s.Width(s.Percent(part)), s.MaxHeight(s.Percent(part)), move)
			}
			w := r.boardWidth(e, rows())
			if r.showing.Get() {
				w *= theme.ResultBoard
			}
			return s.Of(s.Width(w), s.MaxHeight(w/component.BoardAspect(e.Skin.Get())), move)
		})).Children(func() {
			content()
			ui.Show(r.ended, func() {
				if p.outcome != nil {
					r.seal(e, layout, p)
				}
				component.Pressable(r.do(func() {
					if r.peeking.Peek() {
						r.back()
					} else {
						r.peek()
					}
				})).Label(func() string {
					if r.peeking.Get() {
						return locales.BackToResult()
					}
					return locales.LookAtBoard()
				}).Style(s.Position(s.Absolute), s.Insets(0))
			})
		})
	})
}

// hold shows row, height high, while the game goes on, and keeps its place
// after.
func (r *ending) hold(height func() float32, row func()) {
	ui.Show(func() bool { return !r.ended() }, row, func() { ui.Box().Style(s.Dynamic(func() s.Attr { return s.Height(height()) }), s.NoShrink(true)) })
}

// seal is the seal of how the game ended for the user (seal.html), at the lower
// right edge of the board, over which it lies.
func (r *ending) seal(e Env, layout func() int, p resultParts) {
	window, safe := r.c.Size(), r.c.SafeArea()
	type look struct {
		sealLook
		skin        *skin.Skin
		size, right float32
		low         bool
		reach       float32 // how far beside the board it may go in a wide window, 0 elsewhere
	}
	el := ui.Box().Label(func() string { return sealText[p.outcome()]() }).Style(s.Position(s.Absolute), s.Insets(0))
	paint(el, func() look {
		k, o, b := e.Skin.Get(), p.outcome(), p.board()
		corner := board.FromView(8, 9, b.Flipped)
		reach := float32(0)
		if layout() == bandWide { // the chat is beside it, or the table's edge
			reach = theme.Space32
			if len(k.Table.Top.Stops) > 0 {
				reach = theme.Space16
			}
		}
		return look{sealLook{k.Seals[o], k.Seal, o}, k, theme.ResultSeals[layout()], window.Get().Width - safe.Get().Right,
			!b.Squares[corner].Empty() || b.HasLast && b.LastMove.From == corner, reach}
	}, func(p *ui.Painter, box ui.Rect, l look) {
		scale, turn, alpha := float32(1), float32(0), float32(1)
		if e := r.age(p.Now()) - resultSealAt; e < resultSeal && !p.ReduceMotion() {
			p.AnimationFrame()
			if e < 0 {
				return
			}
			// Down from larger and turned, a little too far, and up again.
			const down = 0.72
			if t := float32(e) / float32(resultSeal); t < down {
				t = resultEase(t / down)
				scale, turn, alpha = 1.65-(1.65-0.94)*t, -16*(1-t), t
			} else {
				scale = 0.94 + 0.06*resultEase((t-down)/(1-down))
			}
		}
		g, row := component.BoardGrid(l.skin, box), float32(theme.ResultSealRow)
		pitch := g.W / 8
		if l.low {
			row = theme.ResultSealRowLow
		}
		if l.reach > 0 {
			l.right = box.X + box.W + l.reach
		}
		x, y := min(g.X+theme.ResultSealCol*pitch, l.right-l.size/2), g.Y+row*pitch
		l.face, l.paper = l.face.Alpha(alpha), l.paper.Alpha(alpha)
		p.Transform(ui.Rotation(theme.ResultSealTilt+turn).Then(ui.Scaling(scale, scale)).Around(x, y), func() {
			drawSeal(p, ui.Rect{X: x - l.size/2, Y: y - l.size/2, W: l.size, H: l.size}, l.sealLook)
			t := ui.ShapeText(sealText[l.outcome](), s.Of(component.Font(theme.FamilyKai), s.FontSize(theme.ResultSealText*l.size), s.FontWeight(s.Medium)), 0)
			p.Text(t, x-t.Width/2, y-t.Height/2, l.paper)
		})
	})
}

// wash calms the scene under the result of a portrait window.
func (r *ending) wash(e Env, layout func() int) {
	ui.Show(func() bool { return r.ended() && layout() != bandWide }, func() {
		box := ui.Box().AccessHidden(true).Style(toScreenEdges(), r.fadeIn())
		paint(box, func() s.Color { return e.Skin.Get().Result.Wash }, func(p *ui.Painter, b ui.Rect, c s.Color) {
			top := b.H * theme.ResultWash
			p.FillGradient(ui.Rect{X: b.X, Y: b.Y + top, W: b.W, H: b.H - top}, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: c.Alpha(0)}, {Color: c.Alpha(0.86), At: theme.ResultWashFull}, {Color: c.Alpha(0.46), At: 1}}}, 0)
		})
	})
}

// fadeIn is how a part of the result comes in: with the others as it first
// comes up, at once when it only comes back. It goes on the outermost element
// shown: one whose parent is new too does not play Enter.
func (r *ending) fadeIn() s.Attr {
	if r.age(r.c.Now()) >= resultInfoAt {
		return s.Of()
	}
	return s.Of(ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: resultInfo, Delay: resultInfoAt, Ease: resultEase}}), s.Enter(s.Opacity(0)))
}

// panel is the result with what to do next, or while the board is enlarged
// 回到结算 and what review says: under the board, or in the left column of a
// wide window.
func (r *ending) panel(e Env, layout func() int, p resultParts) {
	wide := ui.Untrack(layout) == bandWide
	look := func() skin.Result { return e.Skin.Get().Result }
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(theme.ResultWidth), s.AlignSelf(s.Center), s.NoShrink(true), r.fadeIn()).Children(func() {
		ui.Show(r.peeking.Get, func() {
			ui.Row().Style(s.Justify(s.Center), s.Gap(theme.Space8), s.PaddingBottom(theme.Space16)).Children(func() {
				r.key(look, resultKey{label: locales.BackToResult, do: r.back}, true).Style(s.Width(theme.ResultBackWidth))
				if p.review != nil {
					ui.Show(p.review.show, func() { r.key(look, *p.review, false).Style(s.Width(theme.ResultReviewWidth)) })
				}
			})
		}, func() {
			in := ui.Column().Style(s.Gap(theme.Space12))
			if !wide {
				in.Style(s.Padding(0, theme.ResultMargin, theme.Space16))
			}
			in.Children(func() {
				ui.Row().Role(ui.RoleStatus).Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space12)).Children(func() {
					if !wide {
						ornament(look, false)
					}
					ui.Text(p.result).Style(s.TextAlign(s.Center), s.MinWidth(0), s.Dynamic(func() s.Attr {
						if layout() == bandNarrow {
							return component.TextStyle(theme.Title18)
						}
						return component.TextStyle(theme.Title22)
					}), s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
					if !wide {
						ornament(look, true)
					}
				})
				if p.detail != nil {
					p.detail()
				}
				ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
					r.key(look, p.first, true)
					ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
						for _, k := range p.rest {
							make := func() { r.key(look, k, false).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)) }
							if k.show == nil {
								make()
							} else {
								ui.Show(k.show, make)
							}
						}
					})
				})
			})
		})
	})
}

// ornament is the line beside the result, with a lozenge at its outer end.
func ornament(look func() skin.Result, right bool) {
	line := ui.Box().AccessHidden(true).Style(s.Height(theme.Space8), s.Grow(1), s.Basis(0), s.MinWidth(0), s.MaxWidth(theme.ResultOrnament))
	paint(line, func() s.Color { return look().Edge }, func(p *ui.Painter, r ui.Rect, c s.Color) {
		const half = theme.Space8/2 - 1
		if r.W < theme.Space8 {
			return
		}
		x, y := r.X+half, r.Y+r.H/2
		if right {
			x = r.X + r.W - half
		}
		p.Line(r.X, y, r.X+r.W, y, 1, c)
		var pa ui.Path
		pa.MoveTo(x-half, y)
		pa.LineTo(x, y-half)
		pa.LineTo(x+half, y)
		pa.LineTo(x, y+half)
		p.FillPath(pa.Close(), c)
	})
}

// key is a key of the result in the skin's look.
func (r *ending) key(look func() skin.Result, k resultKey, first bool) ui.Element {
	type face struct {
		skin.Button
		radius float32
	}
	of := func() face {
		l := look()
		switch {
		case first:
			return face{l.Primary, l.Radius}
		case k.danger:
			return face{l.Danger, l.Radius}
		}
		return face{l.Secondary, l.Radius}
	}
	height, size := float32(theme.ResultKey2Height), theme.Text14
	if first {
		height, size = theme.ResultKeyHeight, theme.Text16
	}
	el := component.Pressable(r.do(k.do)).Label(k.label).Style(s.Height(height), s.NoShrink(true))
	if k.off != nil {
		el.Disabled(k.off)
	}
	return el.Children(func() {
		box := ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.PaddingX(theme.Space4), s.Align(s.Center), s.Justify(s.Center), s.Disabled(s.Opacity(theme.ResultKeyOff)))
		paint(box, of, func(p *ui.Painter, r ui.Rect, f face) {
			p.FillGradient(r, f.Face, f.radius)
			p.Border(r, f.Edge, 1, f.radius)
		})
		box.Children(func() {
			ui.Text(k.label).Style(component.TextStyle(size), s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0), s.Dynamic(func() s.Attr { return s.TextColor(of().Ink) }))
		})
	})
}
