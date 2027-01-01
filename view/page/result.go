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
// press or Back; the keys stay as they are, and in the upright layouts the
// text gives its room to the board. The state is the page's, so that a window
// changing its layout keeps it.
type ending struct {
	showing, peeking *ui.Signal[bool]
	c                *ui.Context
	live             bool      // the page has shown the game going on
	still            bool      // the system asks for less motion, as last drawn
	at               time.Time // when the result came up; zero for one that shows at once
	moved            time.Time // when the board last began to change its size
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
	r.moved = r.c.Now()
	r.peeking.Set(false)
	r.showing.Set(now)
}

func (r *ending) peek() {
	r.moved = r.c.Now()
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
// on a result Escape does the same. In full screen Escape leaves that, and
// not the page. shut, which may be nil, closes what the page has open over
// the game and reports whether it did: both keys do that first.
func (r *ending) keys(e Env, leave func(), shut func() bool) {
	back := r.orBack(leave)
	backKeys(func() {
		if shut == nil || !shut() {
			back()
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if shut != nil && shut() {
			return
		}
		if r.peeking.Peek() || !e.LeaveFullScreen() && r.showing.Peek() {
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
}

// boardArea is the board, which content makes, in its place: during the game,
// once it ended, or enlarged again. The change from one to the next moves it;
// another size of the window does not.
func (r *ending) boardArea(e Env, layout func() gameLayout, p resultParts, content func()) {
	ui.Box().Style(at(func() ui.Rect {
		l, k := layout(), e.Skin.Get()
		if r.ended() {
			return l.result().board(k, r.peeking.Get())
		}
		return boardAt(k, l.w/2, l.top, l.k)
	}), s.Dynamic(func() s.Attr {
		layout() // a new size takes the movement away
		if !r.ended() || r.c.Now().Sub(r.moved) >= resultShrinkAt+resultShrink {
			return s.Of()
		}
		a := ui.Animation{Duration: resultShrink, Ease: resultEase}
		if r.showing.Get() && r.age(r.c.Now()) < resultShrinkAt {
			a.Delay = resultShrinkAt
		}
		return ui.Animate(&ui.Transition{Position: true, Size: true, Animation: a})
	})).Children(func() {
		ui.Show(func() bool { return r.ended() && len(e.Skin.Get().Table.Top.Stops) > 0 }, func() {
			paint(ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0)), e.Skin.Get, func(p *ui.Painter, b ui.Rect, k *skin.Skin) {
				drawTray(p, component.BoardGrid(k, b), k.Table)
			})
		})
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
}

// seal is the seal of how the game ended for the user (seal.html), at the lower
// right edge of the board, over which it lies.
func (r *ending) seal(e Env, layout func() gameLayout, p resultParts) {
	safe := r.c.SafeArea()
	type look struct {
		sealLook
		skin        *skin.Skin
		size, right float32 // its middle goes no further than right
		floor       float32 // nor lower than floor; 0 for no such bound
		low         bool
	}
	el := ui.Box().Label(func() string { return sealText[p.outcome()]() }).Style(s.Position(s.Absolute), s.Insets(0))
	paint(el, func() look {
		k, o, b := e.Skin.Get(), p.outcome(), p.board()
		corner := board.FromView(8, 9, b.Flipped)
		v := layout().result()
		size, floor := theme.ResultSeals[layout().band]*v.z, float32(0)
		if r.peeking.Get() && layout().band != bandWide { // the enlarged board reaches down to the keys
			floor = safe.Get().Top + v.y + v.keys*v.z - theme.ResultSealOverKeys*size
		}
		return look{sealLook{k.Seals[o], k.Seal, o}, k, size, safe.Get().Left + v.x + (v.w-theme.ResultSealEdge)*v.z, floor,
			!b.Squares[corner].Empty() || b.HasLast && b.LastMove.From == corner}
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
		x, y := min(g.X+theme.ResultSealCol*pitch, l.right), g.Y+row*pitch
		if l.floor > 0 && !l.low { // a piece on the corner is not covered: there the seal lies on the key's edge
			y = min(y, l.floor)
		}
		l.face, l.paper = l.face.Alpha(alpha), l.paper.Alpha(alpha)
		p.Transform(ui.Rotation(theme.ResultSealTilt+turn).Then(ui.Scaling(scale, scale)).Around(x, y), func() {
			drawSeal(p, ui.Rect{X: x - l.size/2, Y: y - l.size/2, W: l.size, H: l.size}, l.sealLook)
			t := ui.ShapeText(sealText[l.outcome](), s.Of(component.Font(theme.FamilyKai), s.FontSize(theme.ResultSealText*l.size), s.FontWeight(s.Medium)), 0)
			p.Text(t, x-t.Width/2, y-t.Height/2, l.paper)
		})
	})
}

// wash calms the scene under the result: the skin's shade over all of it, and
// in the upright layouts more under the text and the keys.
func (r *ending) wash(e Env, layout func() gameLayout) {
	safe := r.c.SafeArea()
	ui.Show(r.ended, func() {
		type look struct {
			skin.Result
			top float32 // of the wash, 0 for none
		}
		box := ui.Box().AccessHidden(true).Style(toScreenEdges(), r.fadeIn())
		paint(box, func() look {
			l, v := layout(), look{Result: e.Skin.Get().Result}
			if l.band != bandWide {
				p := l.result()
				v.top = safe.Get().Top + p.y + theme.ResultWash*p.h*p.z
			}
			return v
		}, func(p *ui.Painter, b ui.Rect, v look) {
			if len(v.Shade.Stops) > 0 {
				p.FillGradient(b, v.Shade, 0)
			}
			if c := v.Wash; v.top > 0 {
				p.FillGradient(ui.Rect{X: b.X, Y: b.Y + v.top, W: b.W, H: b.H - v.top}, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: c.Alpha(0)}, {Color: c.Alpha(0.86), At: theme.ResultWashFull}, {Color: c.Alpha(0.46), At: 1}}}, 0)
			}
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
func (r *ending) panel(e Env, layout func() gameLayout, p resultParts) {
	look := func() skin.Result { return e.Skin.Get().Result }
	upright := func() bool { return layout().band != bandWide }
	// part is a column across the result's own at the height of.
	part := func(of func(resultLayout) float32) ui.Element {
		return ui.Column().Style(scaled(func() (ui.Rect, float32) {
			v := layout().result()
			return ui.Rect{X: v.x + (v.mid-v.across/2)*v.z, Y: v.y + of(v)*v.z, W: v.across}, v.z
		}), s.Dynamic(func() s.Attr { return s.Height(s.Auto) }), r.fadeIn())
	}
	// The enlarged board changes no key. A wide window has the result beside
	// it; in the upright ones it takes the room of the text, which goes.
	told := func() bool { return !r.peeking.Get() || !upright() }
	{
		part(func(v resultLayout) float32 { return v.text }).Children(func() {
			// The keys have their place, lower only when the text needs the room.
			ui.Column().Style(s.PaddingBottom(theme.Space4), s.Dynamic(func() s.Attr {
				v := layout().result()
				return s.Of(s.MinHeight(v.keys-v.text), s.Gap(v.detail-v.text-theme.Title22.LineHeight))
			})).Children(func() {
				ui.Show(told, func() {
					ui.Row().Role(ui.RoleStatus).Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space12)).Children(func() {
						ui.Show(upright, func() { ornament(look, false) })
						ui.Text(p.result).Style(s.TextAlign(s.Center), s.MinWidth(0), s.Dynamic(func() s.Attr {
							if layout().band == bandNarrow {
								return component.TextStyle(theme.Title18)
							}
							return component.TextStyle(theme.Title22)
						}), s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
						ui.Show(upright, func() { ornament(look, true) })
					})
					if p.detail != nil {
						p.detail()
					}
				})
			})
			ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
				r.key(e.keys, look, p.first, true)
				ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
					for _, k := range p.rest {
						make := func() { r.key(e.keys, look, k, false).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)) }
						if k.show == nil {
							make()
						} else {
							ui.Show(k.show, make)
						}
					}
				})
			})
		})
	}
}

// invite tells a user without an account, once, what one is for (product doc
// §4.5), with the way to log in and a key that closes it for good.
func (r *ending) invite(e Env, logIn func()) {
	ink := func(of func(skin.Result) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(e.Skin.Get().Result)) })
	}
	main := func(l skin.Result) s.Color { return l.Text }
	ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space4)).Children(func() {
		component.Pressable(r.do(logIn)).Label(func() string { return locales.InviteTitle() + " " + locales.InviteText() }).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			component.RowLit(s.Insets(-theme.Space4), s.Radius(theme.RadiusSm))
			ui.Column().Style(component.Sink, s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(locales.InviteTitle).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), ink(main))
				ui.Text(locales.InviteText).Style(component.TextStyle(theme.Text12), ink(main))
			})
		})
		component.Pressable(r.do(e.Core.CloseInvite)).Label(locales.Close).Style(s.Size(s.Px(44), s.Px(44)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			component.IconLit(s.Insets(6))
			ui.Icon(crossIcon).Style(s.Size(s.Px(16), s.Px(16)), ink(main))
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
func (r *ending) key(keys func() skin.Keys, look func() skin.Result, k resultKey, first bool) ui.Element {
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
		radius := s.Dynamic(func() s.Attr { return s.Radius(of().radius) })
		risk := k.danger && !first
		if risk {
			box.Style(component.RiskOff)
		}
		box.Children(func() {
			if risk {
				component.RiskLit(keys, radius)
			} else {
				component.KeyLit(radius)
			}
			ui.Text(k.label).Style(component.TextStyle(size), s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0), s.Dynamic(func() s.Attr {
				if risk {
					return s.TextColor(theme.GameRiskText)
				}
				return s.TextColor(of().Ink)
			}))
		})
	})
}
