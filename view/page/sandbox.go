package page

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// sandboxIcon is the draft's icon of 沙盘 among the board's tools.
var sandboxIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="3" cy="10" r="1.7"/><path d="M5 9l3-3 2 1 3-5m-3 1 3-1 1 3"/></svg>`))

// trial is the sandbox of a game, on the game's own board (P24, visual spec
// 3.6.2): while it is on, the board shows the core's sandbox in place of the
// game and moves it, and the page around the board says so. Nothing else of
// the page moves, and the game under it goes on.
type trial struct {
	on     func() bool // the board shows the sandbox
	notice func() bool // the game had a move since it opened
	key    func()      // 沙盘, which opens it
	// shut closes it and reports whether it was open: what Escape and Back
	// do first.
	shut func() bool
}

// sandbox makes the sandbox of a xiangqi game. Its key has toSandbox open the
// core's sandbox on the position the game shows; both sides are moved there by
// the rules, with 撤回, 重置 and 返回实战 (product doc §8.3, §11.3). Once the
// game is over it closes, so that the result shows. Closing it, or leaving the
// page, discards the copy. plies is how many moves the game has: one more while
// the sandbox is on is said until it closes.
func sandbox(e Env, toSandbox func(), over func() bool, plies func() int) *trial {
	open, notice := ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(open.Get, func(now, was bool) {
		if was && !now {
			notice.Set(false)
			e.Core.CloseSandbox()
		}
	})
	ui.Watch(over, func(now, _ bool) {
		if now {
			open.Set(false)
		}
	})
	ui.Watch(plies, func(now, was int) {
		if now > was && open.Peek() {
			notice.Set(true)
		}
	})
	ui.OnCleanup(func() {
		if open.Peek() {
			e.Core.CloseSandbox()
		}
	})
	on := ui.NewMemo(func() bool { return open.Get() && e.Sandbox.Get().Active })
	return &trial{on: on.Get, notice: notice.Get, key: func() {
		boardTool(e, sandboxIcon, locales.Sandbox, open.Get, func() {
			toSandbox()
			open.Set(true)
		})
	}, shut: func() bool {
		was := open.Peek()
		open.Set(false)
		return was
	}}
}

// board is what the game's board shows and does: the game's own, or the
// sandbox while it is on. The last seconds are the game's, and not counted
// over a trial.
func (t *trial) board(e Env, game func() board.Snapshot, tap func(rules.Square), urgent func() int) (shown func() board.Snapshot, press func(rules.Square), left func() int) {
	return func() board.Snapshot {
			if t.on() {
				return e.Sandbox.Get().Board
			}
			return game()
		}, func(sq rules.Square) {
			if ui.Untrack(t.on) {
				e.Core.SandboxTap(sq)
				return
			}
			tap(sq)
		}, func() int {
			if t.on() {
				return 0
			}
			return urgent()
		}
}

// said is what a card says of the player's turn: while the sandbox is on, that
// it is the game's.
func (t *trial) said(turn func() bool, mine bool) func() string {
	return func() string {
		line := locales.WaitingTurn()
		switch {
		case turn() && mine:
			line = locales.YourTurn()
		case turn():
			line = locales.OpponentThinking()
		}
		if t.on() {
			return locales.InGame(line)
		}
		return line
	}
}

// info is whose move it is in the sandbox, and which.
func trialInfo(e Env) string {
	sb := e.Sandbox.Get()
	return locales.SandboxTurn(sideName(sb.Board.Turn), sb.Ply)
}

// trialStrip is the line under the board of an upright window, where 沙盘 was.
func trialStrip(e Env, size func() float32) {
	look := func() skin.Sandbox { return e.Skin.Get().Sandbox }
	line := func() string { return locales.SandboxTrial() + " · " + trialInfo(e) }
	box := ui.Row().Role(ui.RoleStatus).Label(line).Style(s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center))
	paint(box, look, func(p *ui.Painter, r ui.Rect, k skin.Sandbox) {
		p.Fill(r, k.Accent, theme.TrialRadius)
		p.Border(r, k.StripEdge, 1, theme.TrialRadius)
	})
	box.Children(func() {
		ui.Text(line).AccessHidden(true).Style(s.NoWrap(true), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr {
			t := theme.Text12
			t.Size = size()
			return s.Of(component.TextStyle(t), s.TextColor(look().AccentText))
		}))
	})
}

// trialNotice is the bar that the opponent moved, where the mode's name was.
func trialNotice(e Env) {
	box := ui.Row().Role(ui.RoleStatus).Style(s.Size(s.Px(theme.TrialNoticeWidth), s.Px(theme.TrialNoticeHeight)), s.Align(s.Center), s.Justify(s.Center))
	paint(box, func() s.Color { return e.Skin.Get().Sandbox.Notice }, func(p *ui.Painter, r ui.Rect, c s.Color) { p.Fill(r, c, theme.TrialRadius) })
	box.Children(func() {
		ui.Text(locales.SandboxOpponentMoved).Style(component.TextStyle(theme.Text12), s.FontSize(13), s.FontWeight(s.Semibold), s.NoWrap(true),
			s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Sandbox.AccentText) }))
	})
}

// trialKeys are 撤回, 重置 and 返回实战, in a row of the width it is given.
func trialKeys(e Env, t *trial) {
	face := func() skin.Overlay {
		k := e.Skin.Get().Sandbox
		return skin.Overlay{Own: true, Keys: e.keys(),
			Secondary: skin.Button{Face: ui.LinearGradient{From: k.Key, To: k.Key}, Edge: k.KeyEdge, Ink: k.Text, Radius: k.Radius},
			Primary:   skin.Button{Face: ui.LinearGradient{From: k.Accent, To: k.Accent}, Edge: k.KeyEdge, Ink: k.AccentText, Radius: k.Radius}}
	}
	key := func(kind component.ButtonKind, share float32, label func() string, do func()) ui.Element {
		return component.SkinButton(face, kind, component.Step, label, do).Style(s.Height(theme.SideKey), s.Grow(share), s.Basis(0), s.MinWidth(0))
	}
	// 重置 also drops a piece picked up before the first trial move.
	noUndo := func() bool { return !e.Sandbox.Get().CanUndo }
	noReset := func() bool { sb := e.Sandbox.Get(); return !sb.CanUndo && sb.Board.Selected == board.NoSquare }
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space8)).Children(func() {
		key(component.Secondary, 28, locales.SandboxUndo, e.Core.SandboxUndo).Disabled(noUndo)
		key(component.Secondary, 28, locales.SandboxReset, e.Core.SandboxReset).Disabled(noReset)
		key(component.Primary, 44, locales.SandboxBack, func() { t.shut() })
	})
}

// trialSide is the middle of the left column of a wide window: the plaque
// 沙盘推演, whose move it is there, and that the game goes on, or that the
// opponent moved.
func trialSide(e Env, t *trial) {
	look := func() skin.Sandbox { return e.Skin.Get().Sandbox }
	ink := func(of func(skin.Sandbox) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
	}
	note := func() string {
		if t.notice() {
			return locales.SandboxOpponentMoved()
		}
		return locales.SandboxNote()
	}
	ui.Column().Role(ui.RoleStatus).Label(func() string { return locales.SandboxTrial() + " · " + trialInfo(e) + " · " + note() }).
		Style(s.Size(s.Fill, s.Fill), s.Align(s.Center)).Children(func() {
		plaque := ui.Row().AccessHidden(true).Style(s.Size(s.Px(theme.TrialPlaqueWidth), s.Px(theme.TrialPlaqueHeight)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		paint(plaque, look, func(p *ui.Painter, r ui.Rect, k skin.Sandbox) {
			p.Fill(r, k.Accent, theme.TrialRadius+1)
			p.Border(r, k.AccentEdge, 1, theme.TrialRadius+1)
		})
		plaque.Children(func() {
			ui.Text(locales.SandboxTrial).Style(component.TextStyle(theme.Title18), s.FontSize(19), s.FontWeight(s.Semibold), s.NoWrap(true), ink(func(k skin.Sandbox) s.Color { return k.AccentText }))
		})
		ui.Text(func() string { return trialInfo(e) }).AccessHidden(true).Style(s.MarginTop(theme.Space16), component.TextStyle(theme.Text16), s.FontWeight(s.Semibold), s.NoWrap(true),
			ink(func(k skin.Sandbox) s.Color { return k.Text }))
		ui.Text(note).AccessHidden(true).Style(s.MarginTop(theme.Space12), component.TextStyle(theme.Text12), s.FontSize(13), s.FontWeight(s.Medium), s.TextAlign(s.Center), ink(func(k skin.Sandbox) s.Color {
			if t.notice() {
				return k.NoticeText
			}
			return k.Sub
		}))
	})
}

// trialLog is the right column of a wide window while the sandbox is on: the
// trial moves, one to a row, the one shown on the accent and kept in sight.
func trialLog(e Env) {
	look := func() skin.Sandbox { return e.Skin.Get().Sandbox }
	ink := func(of func(skin.Sandbox) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
	}
	text, sub := func(k skin.Sandbox) s.Color { return k.Text }, func(k skin.Sandbox) s.Color { return k.Sub }
	total := ui.NewMemo(func() int { return e.Sandbox.Get().Total })
	shown := ui.NewMemo(func() int { return e.Sandbox.Get().Ply })
	box := ui.Column().Label(locales.SandboxMoves).Style(s.Size(s.Fill, s.Fill), s.Padding(theme.Space16, theme.Space12+2, theme.Space16))
	paint(box, func() skin.Side { return e.Skin.Get().Side }, func(p *ui.Painter, r ui.Rect, k skin.Side) {
		p.Fill(r, k.Face, k.Radius)
		p.Border(r, k.Edge, 1, k.Radius)
	})
	box.Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Height(theme.ToolHeight), s.Align(s.Center), s.PaddingX(theme.Space4+2)).Children(func() {
			ui.Text(locales.SandboxMoves).AccessHidden(true).Style(component.TextStyle(theme.Text16), s.FontSize(17), s.FontWeight(s.Semibold), s.Grow(1), ink(text))
			ui.Text(func() string { return locales.GameLength(total.Get()) }).Style(component.TextStyle(theme.Text12), s.FontSize(13), s.FontWeight(s.Medium), ink(sub))
		})
		ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Height(1), s.MarginX(theme.Space4), s.Dynamic(func() s.Attr { return s.Background(look().Sub) }))
		ui.Show(func() bool { return total.Get() == 0 }, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8)).Children(func() {
				ui.Text(locales.SandboxEmpty).Style(component.TextStyle(theme.Text16), s.FontWeight(s.Semibold), ink(text))
				ui.Text(locales.SandboxEmptyNote).Style(component.TextStyle(theme.Text12), s.FontSize(13), ink(sub))
			})
		}, func() {
			rows := ui.NewMemoFunc(func() []int {
				out := make([]int, total.Get())
				for i := range out {
					out[i] = i + 1
				}
				return out
			}, nil)
			list := ui.List(rows.Get, func(n int) int { return n }, func(n int, _ ui.ListRow) {
				now := func() bool { return shown.Get() == n }
				tint := s.Dynamic(func() s.Attr {
					if now() {
						return s.TextColor(look().AccentText)
					}
					return s.TextColor(look().Text)
				})
				name := func() string {
					sb := e.Sandbox.Get()
					if names := sb.Moves[script()]; n <= len(names) {
						return names[n-1]
					}
					return ""
				}
				side := func() string { return sideName(mover(e.Sandbox.Get().First, n)) }
				ui.Row().Label(func() string { return locales.StepBy(n, side()) + " · " + name() }).AccessSelected(now).Style(s.Height(theme.TrialRow), s.PaddingY(theme.Space4-1)).Children(func() {
					ui.Row().AccessHidden(true).Style(s.Grow(1), s.Align(s.Center), s.PaddingX(theme.Space12+2), s.Radius(theme.TrialRadius), s.Dynamic(func() s.Attr {
						if now() {
							return s.Background(look().Accent)
						}
						return s.Background(s.Transparent)
					})).Children(func() {
						ui.Text(func() string { return strconv.Itoa(n) }).Style(component.TextStyle(theme.Text14), s.Width(theme.TrialNumber), tint)
						ui.Text(side).Style(component.TextStyle(theme.Text14), s.Width(theme.TrialSide), s.NoWrap(true), tint)
						ui.Text(name).Style(component.TextStyle(theme.Text16), s.FontWeight(s.Semibold), s.NoWrap(true), tint)
					})
				})
			}).RowHeight(theme.TrialRow)
			list.Style(s.Grow(1), s.MinHeight(0), s.MarginTop(theme.Space8))
			ui.Effect(func() {
				if n := shown.Get(); n > 0 && n <= len(rows.Get()) {
					list.ScrollTo(n-1, s.End)
				}
			})
		})
	})
}

// boardTool is a tool beside the board (棋盘小工具, visual spec 3): a key with
// its icon above its label. on is whether what it opens is open. A ToolSmall
// skin draws it small, in the middle of what takes a press.
func boardTool(e Env, glyph *ui.SVG, label func() string, on func() bool, onClick func()) {
	look := func() skin.Button {
		if on() {
			return e.Skin.Get().ToolOn
		}
		return e.Skin.Get().Tool
	}
	small := func() bool { return e.Skin.Get().ToolSmall }
	component.Pressable(onClick).Label(label).Style(s.MinWidth(theme.ToolKey), s.MinHeight(theme.ToolKey), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		if small() {
			return s.PaddingX((theme.ToolKey - theme.ToolSmall) / 2)
		}
		return s.Of()
	})).Children(func() {
		face := ui.Column().Style(component.Sink, s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			if small() {
				return s.Of(s.MinWidth(theme.ToolSmall), s.Height(theme.ToolSmallHigh), s.PaddingX(theme.Space4))
			}
			return s.Of(s.Width(s.Fill), s.Height(theme.ToolKey), s.PaddingX(theme.ToolTrayPadding), s.Gap(theme.Space4))
		}))
		// It glows, still: a soft shadow and a warm light around it, stronger
		// under the mouse (visual spec 3.6.2). Nothing of it moves.
		type lit struct {
			skin.Button
			skin.Sandbox
		}
		paint(face, func() lit { return lit{look(), e.Skin.Get().Sandbox} }, func(p *ui.Painter, r ui.Rect, k lit) {
			radius := float32(theme.RadiusSm)
			if k.Button.Radius > 0 {
				radius = min(k.Button.Radius, r.H/2)
			}
			p.Shadow(r, radius, 0, 1, 1.4, 0, k.Shadow)
			p.Shadow(r, radius, 0, 0, 3.5, 0, k.Glow)
			drawKey(p, r, k.Button)
		})
		face.Children(func() {
			component.GlowEdge(s.Dynamic(func() s.Attr { return s.Shadow(s.BoxShadow{Blur: 5, Color: e.Skin.Get().Sandbox.GlowOver}) }), keyRound(look))
			ui.Icon(glyph).Style(s.Dynamic(func() s.Attr {
				size := s.Px(theme.ToolKeyIcon)
				if small() {
					size = s.Px(theme.ToolSmallIcon)
				}
				return s.Of(s.Size(size, size), s.TextColor(look().Ink))
			}))
			ui.Text(label).AccessHidden(true).Style(s.NoWrap(true), component.TextStyle(theme.Text10), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr {
				if k := look(); k.Label.A > 0 {
					return s.TextColor(k.Label)
				}
				return s.TextColor(look().Ink)
			}))
		})
	})
}
