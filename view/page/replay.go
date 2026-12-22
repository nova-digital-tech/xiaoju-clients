package page

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// replayPace is how long a move stays at speed 1 when the replay plays.
const replayPace = 1500 * time.Millisecond

// replaySpeeds are the speeds in the order the key goes through them.
var replaySpeeds = [...]float64{1, 2, 0.5}

// noTarget is a replay that plays to the end of the game.
const noTarget = -1

// The icons of the replay, as the visual draft draws them.
var (
	firstIcon    = replayIcon(`fill="none"`, "M19 5L9 12l10 7zM5 5v14")
	stepBackIcon = replayIcon(`fill="none"`, "M17 5L7 12l10 7z")
	stepIcon     = replayIcon(`fill="none"`, "M7 5l10 7L7 19z")
	lastIcon     = replayIcon(`fill="none"`, "M5 5l10 7L5 19zM19 5v14")
	playIcon     = replayIcon(`fill="currentColor"`, "M7 4.5v15l12-7.5z")
	pauseIcon    = replayIcon(`fill="currentColor"`, "M7.5 5v14M16.5 5v14")
	saveIcon     = replayIcon(`fill="none"`, "M12 6Q7 3 2 5v14q5-2 10 1 5-3 10-1V5q-5-2-10 1v14")
	branchIcon   = replayIcon(`fill="none"`, "M7 20V7m0 7c0-5 10-1 10-8M4 8l3-4 3 4m4-1 3-4 3 4")
	chooseIcon   = replayIcon(`fill="none"`, "M6 9l6 6 6-6")
)

func replayIcon(fill, path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" ` + fill + ` stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

// replay is the replay of a local record (P27) or of a saved game (P29): the
// board, the keys that play the game and step through it, its moves, 录入棋谱 or
// 棋谱管理, and 从这里下, which tries moves from the position shown. Its state is the page's, whatever the layout
// and the skin. The one timer is wait's.
type replay struct {
	e    Env
	c    *ui.Context
	game func() record.Game // the record of P27
	book *savedBook         // the saved game of P29, nil on P27
	wide func() bool
	low  func() bool // a window too low for the draft's spacing

	speed   *ui.Signal[int] // of replaySpeeds
	playing *ui.Signal[bool]
	until   *ui.Signal[int] // the move to stop at, or noTarget
	cancel  func()          // of the move that waits, nil for none

	trial   *ui.Signal[bool] // 从这里下 was pressed
	listing *ui.Signal[bool] // the moves lie over an upright page
	asking  *ui.Signal[bool] // the dialog that picks a move is open
	bar     *ui.Signal[float64]
	left    *ui.Signal[bool]   // another page is in front
	save    *saveGame          // P27's
	over    []*ui.Signal[bool] // the dialogs and sheets over the page
}

func newReplay(e Env) *replay {
	layout, window := band(), ui.Current().Size()
	p := &replay{
		e: e, c: ui.Current(),
		wide:  func() bool { return layout() == bandWide },
		low:   ui.NewMemo(func() bool { return window.Get().Height < theme.ReplayLow }).Get,
		speed: ui.NewSignal(0), playing: ui.NewSignal(false), until: ui.NewSignal(noTarget),
		trial: ui.NewSignal(false), listing: ui.NewSignal(false), asking: ui.NewSignal(false),
		bar: ui.NewSignal(0.0), left: ui.NewSignal(false),
	}
	p.over = []*ui.Signal[bool]{p.asking}
	return p
}

// Replay is the replay of the local record id (P27). The row or the result that
// opens the page opens the core's replay; package view closes it once the page
// has left the stack.
func Replay(e Env, id int) {
	last := record.Game{} // stays while another page of the records is shown
	p := newReplay(e)
	p.game = ui.NewMemoFunc(func() record.Game {
		for _, g := range e.Record.Get().Games {
			if g.ID == id {
				last = g
			}
		}
		return last
	}, nil).Get
	p.save = newSaveGame(e, func() string {
		g := p.game()
		return savedName(opponent(g), sourceTitle(g.Source), g.PlayedAt)
	}, func() string {
		g := p.game()
		return locales.SavedSummary(recordTitle(g), len(g.Moves))
	}, func(name string) { e.Core.SaveRecord(id, name) }, func() { e.LogIn(core.PageRecords) })
	p.over = append(p.over, p.save.open, p.save.guest)
	p.page()
}

// page makes the page of the replay.
func (p *replay) page() {
	e, layout := p.e, band()
	p.lifecycle()
	p.keys()
	p.targetDialog()

	paint(ui.Box().AccessHidden(true).Style(toScreenEdges()), func() sceneView { return sceneView{e.Skin.Get().Scene, layout()} }, func(pt *ui.Painter, r ui.Rect, look sceneView) {
		pt.FillGradient(r, look.Back, 0)
		pt.Image(look.picture(), r, ui.Cover)
		pt.Fill(r, e.Skin.Peek().Replay.Veil, 0)
	})
	listed := func() bool { return p.listing.Get() && !p.wide() }
	ui.Show(p.ready, func() {
		p.stage(listed)
		ui.Show(listed, p.movesSheet)
		ui.Show(func() bool { return !p.wide() && !p.empty() }, p.movesKey)
	}, p.waiting)
}

// lifecycle stops the replay whenever the page is out of sight, and gives up a
// trial once the page is left.
func (p *replay) lifecycle() {
	stop := func(now, was bool) {
		if now {
			p.stop()
		}
	}
	ui.Watch(p.c.WindowHidden().Get, stop)
	ui.Watch(p.e.Suspends.Get, func(_, _ int) { p.stop() })
	ui.Watch(func() bool { return !p.e.Replay.Get().Active }, stop)
	ui.Watch(p.wide, func(_, _ bool) { p.listing.Set(false) })
	leave := func() {
		p.stop()
		p.listing.Set(false)
		for _, o := range p.over {
			o.Set(false)
		}
		p.endTrial()
	}
	// The router keeps a page it left.
	path := ui.Untrack(p.e.Router.Path)
	ui.Watch(func() bool { return p.e.Router.Path() != path }, func(gone, _ bool) {
		p.left.Set(gone)
		if gone {
			leave()
		}
	})
	ui.OnCleanup(leave)

	// The bar follows the move shown, and a drag of it goes to a move.
	ui.Watch(func() int { return p.e.Replay.Get().Ply }, func(n, _ int) { p.bar.Set(float64(n)) })
	ui.Watch(func() int { return int(math.Round(p.bar.Get())) }, func(n, _ int) {
		if n != p.e.Replay.Peek().Ply {
			p.seek(n)
		}
	})
}

// keys are the keyboard's: Back and Escape close what is on top before they
// leave the page; Space plays and the arrows step.
func (p *replay) keys() {
	back := func() {
		for _, o := range p.over {
			if o.Peek() {
				o.Set(false)
				return
			}
		}
		switch {
		case p.listing.Peek():
			p.listing.Set(false)
		case p.trial.Peek():
			p.endTrial()
		default:
			p.e.Router.Back()
		}
	}
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(0, ui.KeyEscape, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)
	free := func(do func()) func() {
		return func() {
			if !p.listing.Peek() && !p.trial.Peek() && !slices.ContainsFunc(p.over, func(o *ui.Signal[bool]) bool { return o.Peek() }) {
				do()
			}
		}
	}
	ui.Shortcut(0, ui.KeySpace, free(p.play))
	ui.Shortcut(0, ui.KeyLeft, free(p.prev))
	ui.Shortcut(0, ui.KeyRight, free(p.next))
}

// play is a press on the main key: 自动播放, 暂停, or 重播 at the end.
func (p *replay) play() {
	r := p.e.Replay.Peek()
	switch {
	case p.playing.Peek():
		p.stop()
		return
	case r.Total == 0:
		return
	case r.Ply == r.Total:
		p.e.Core.ReplayFirst()
	}
	p.run(noTarget)
}

// run plays from the move shown to the move until.
func (p *replay) run(until int) {
	p.until.Set(until)
	p.playing.Set(true)
	p.wait()
}

// wait has the next move come at the speed chosen, in place of one that waits.
func (p *replay) wait() {
	p.drop()
	p.cancel = p.c.After(time.Duration(float64(replayPace)/replaySpeeds[p.speed.Peek()]), func() {
		p.cancel = nil
		r := p.e.Replay.Peek()
		end := r.Total
		if t := p.until.Peek(); t != noTarget {
			end = min(end, t)
		}
		if r.Ply < end {
			p.e.Core.ReplayJump(r.Ply + 1)
		}
		if r.Ply+1 >= end {
			p.stop()
			return
		}
		p.wait()
	})
}

func (p *replay) drop() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

// stop pauses the replay at the move shown and forgets where it was to stop.
func (p *replay) stop() {
	p.drop()
	p.playing.Set(false)
	p.until.Set(noTarget)
}

func (p *replay) seek(n int) {
	p.stop()
	p.e.Core.ReplayJump(n)
}

func (p *replay) prev() {
	p.stop()
	p.e.Core.ReplayPrev()
}

func (p *replay) next() {
	p.stop()
	p.e.Core.ReplayNext()
}

// faster goes to the next speed; a replay that plays goes on.
func (p *replay) faster() {
	p.speed.Set((p.speed.Peek() + 1) % len(replaySpeeds))
	if p.playing.Peek() {
		p.wait()
	}
}

// tryFrom is 从这里下: the core's sandbox opens on the position shown.
func (p *replay) tryFrom() {
	p.stop()
	p.e.Core.ReplayToSandbox()
	p.trial.Set(true)
}

// endTrial drops the moves tried; the replay is as it was left.
func (p *replay) endTrial() {
	if p.trial.Peek() {
		p.trial.Set(false)
		p.listing.Set(false)
		p.e.Core.CloseSandbox()
	}
}

// ready is whether the game to show has arrived.
func (p *replay) ready() bool { return p.book == nil || p.left.Get() || p.book.arrived() }

// empty is whether the game is a position without moves, which has nothing to
// play; a trial from it is as any other.
func (p *replay) empty() bool {
	r := p.e.Replay.Get()
	return r.Active && r.Total == 0 && !p.trying()
}

// trying is whether the board shows the trial.
func (p *replay) trying() bool { return p.trial.Get() && p.e.Sandbox.Get().Active }

func (p *replay) board() board.Snapshot {
	if p.trying() {
		return p.e.Sandbox.Get().Board
	}
	return p.e.Replay.Get().Board
}

// moves are the moves of the list as the current language writes them, and who
// made the first. English shows them in simplified characters.
func (p *replay) moves() ([]string, rules.Color) {
	names, first := p.e.Replay.Get().Moves, p.e.Replay.Get().First
	if p.trying() {
		sb := p.e.Sandbox.Get()
		names, first = sb.Moves, sb.First
	}
	script := rules.Simplified
	if strings.HasPrefix(i18n.Locale(), "zh-Hant") {
		script = rules.Traditional
	}
	return names[script], first
}

// at is the number of the move shown, 0 for none.
func (p *replay) at() int {
	if p.trying() {
		return len(p.e.Sandbox.Get().Moves[0])
	}
	return p.e.Replay.Get().Ply
}

// mover is who made the move n.
func mover(first rules.Color, n int) rules.Color {
	if n%2 == 1 {
		return first
	}
	return first.Opponent()
}

// moveName is the move shown, or what the position is before the first.
func (p *replay) moveName() string {
	moves, _ := p.moves()
	switch n := p.at(); {
	case n > 0 && n <= len(moves):
		return moves[n-1]
	case p.trying():
		return locales.TrialStart()
	}
	return locales.StartPosition()
}

// turn is who moves next, or that nobody does.
func (p *replay) turn() string {
	r := p.e.Replay.Get()
	switch b := p.board(); {
	case p.empty():
		return locales.SideFirst(sideName(b.Turn))
	case p.trying() && b.Status.Over:
		return locales.TrialOver()
	case !p.trying() && r.Ply == r.Total && r.Total > 0:
		return locales.ReplayOver()
	default:
		return locales.SideToPlay(sideName(b.Turn))
	}
}

func (p *replay) look() skin.Replay { return p.e.Skin.Get().Replay }

// ink colours an element with one of the skin's colours of the replay.
func (p *replay) ink(c func(skin.Replay) s.Color) s.Attr {
	return s.Dynamic(func() s.Attr { return s.TextColor(c(p.look())) })
}

func inkText(k skin.Replay) s.Color   { return k.Text }
func inkSub(k skin.Replay) s.Color    { return k.Sub }
func inkAccent(k skin.Replay) s.Color { return k.Accent }

func (p *replay) text(t func() string, step theme.TextStyle, c func(skin.Replay) s.Color) ui.Element {
	return ui.Text(t).Style(component.TextStyle(step), p.ink(c), s.SingleLine(true))
}

// panel gives el the face of a panel.
func (p *replay) panel(el ui.Element) ui.Element {
	return el.Style(s.NoShrink(true), s.BorderWidth(1), s.Dynamic(func() s.Attr {
		k := p.look()
		return s.Of(s.Background(k.Panel), s.BorderColor(k.Edge), s.Radius(k.Radius))
	}))
}

func (p *replay) line() {
	ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(p.look().Edge) }))
}

// key is a key with a face and, when glyph is not nil, an icon before its label.
func (p *replay) key(label func() string, glyph func() *ui.SVG, icon, radius float32, main bool, onClick func()) ui.Element {
	return component.Pressable(onClick).Label(label).Style(s.Height(theme.ReplayKey)).Children(func() {
		ui.Row().Style(component.Sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space8), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.Radius(radius),
			s.Disabled(s.Opacity(theme.ReplayOff)), s.Dynamic(func() s.Attr {
				k := p.look()
				if main {
					return s.Of(s.Background(k.Primary), s.TextColor(k.OnMain))
				}
				return s.Of(s.Background(k.Wash), s.TextColor(k.Text), s.BorderWidth(1), s.BorderColor(k.Edge))
			})).Children(func() {
			if glyph != nil {
				ui.Icon(glyph).Style(s.Size(s.Px(icon), s.Px(icon)), s.NoShrink(true))
			}
			ui.Text(label).AccessHidden(true).Style(component.TextStyle(theme.ReplayLabel), s.NoWrap(true), s.Dynamic(func() s.Attr {
				if p.wide() {
					return s.Of()
				}
				return s.FontSize(theme.ReplayNote.Size)
			}))
		})
	})
}

// plainKey is a key without a face, of what content makes.
func (p *replay) plainKey(label func() string, width float32, onClick func(), content func()) ui.Element {
	return component.Pressable(onClick).Label(label).Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.MinWidth(width)).Children(func() {
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4), s.Disabled(s.Opacity(theme.ReplayOff))).Children(content)
	})
}

func (p *replay) backKey() {
	p.plainKey(func() string {
		if p.trying() {
			return locales.BackToRecord()
		}
		return locales.Back()
	}, theme.ReplayKey, func() {
		if p.trial.Peek() {
			p.endTrial()
			return
		}
		p.e.Router.Back()
	}, func() {
		ui.Icon(exitIcon).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), p.ink(inkText))
	})
}

func (p *replay) title() string {
	if p.trying() {
		return locales.TrialTitle()
	}
	if p.book != nil {
		return locales.SavedGameTitle()
	}
	return locales.ReplayTitle()
}

// stage is the page: the board with the panel under it, and either a panel over
// it or, in a wide window, one at each side. The board stays the same element
// whatever the layout, in a trial too. While covered it takes no input.
func (p *replay) stage(covered func() bool) {
	size := p.c.Size()
	pick := func(wide, upright float32) float32 {
		if p.wide() {
			return wide
		}
		return upright
	}
	stage := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center)).IgnoreInput(covered).AccessHidden(covered)
	stage.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Justify(s.SpaceBetween), s.Align(s.Stretch), s.Dynamic(func() s.Attr {
			if !p.wide() {
				return s.MaxWidth(theme.BoardColumn)
			}
			gap := float32(theme.ReplaySideGap)
			if p.empty() {
				gap = 0
			}
			return s.Of(s.MaxWidth(theme.WideWidth), s.MaxHeight(theme.WideHeight), s.PaddingX(theme.ReplaySideEdge), s.Gap(gap))
		})).Children(func() {
			// A window smaller than the draft's takes from the side panels and
			// from the room over and under them.
			side := s.Dynamic(func() s.Attr {
				v := size.Get()
				edge := max(theme.ReplaySideEdge, theme.ReplaySideTop-max(0, theme.WideHeight-v.Height)/2)
				return s.Of(s.Width(max(theme.SideColumn, theme.ReplaySide-max(0, theme.WideWidth-v.Width)/2)), s.MarginY(edge))
			})
			ui.Show(p.wide, func() { p.infoPanel(side) })
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Dynamic(func() s.Attr {
				switch {
				case p.wide() && p.empty():
					return s.PaddingY(theme.ReplayWideEmpty)
				case p.wide():
					return s.Of(s.MaxWidth(theme.ReplayMiddle), s.Padding(theme.ReplayEdge, 0, theme.ReplayWideFoot))
				case p.low():
					return s.Padding(theme.Space8)
				case p.empty():
					return s.Padding(theme.ReplayEdge, theme.ReplayEdge, theme.ReplayUnderEmpty)
				}
				return s.Padding(theme.ReplayEdge)
			})).Children(func() {
				ui.Show(func() bool { return !p.wide() }, p.topPanel)
				ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
					switch {
					case p.wide() && p.empty():
						return s.Of()
					case p.wide():
						return s.MarginBottom(5)
					case p.low():
						return s.Margin(theme.Space4, -theme.Space4)
					}
					return s.Margin(theme.Space4, -7, 14)
				})).Children(func() {
					ui.Show(func() bool { return p.e.Replay.Get().Active }, func() {
						component.Board(p.board, p.e.Skin.Get, func() bool { return p.e.Settings.Get().Coordinates }, func(sq rules.Square) {
							if p.trial.Peek() {
								p.e.Core.SandboxTap(sq)
							}
						}, p.e.Lifted, p.e.Landed, p.e.Refused)
					})
				})
				ui.Show(func() bool { return !p.wide() || !p.empty() }, func() {
					p.panel(ui.Column()).Style(s.Dynamic(func() s.Attr {
						switch {
						case p.empty():
							return s.Of(s.Height(theme.ReplayBottomEmpty), s.Padding(15, 11, 14))
						case p.wide():
							return s.Of(s.Height(theme.ReplayWideBottom), s.MarginX(theme.ReplayWideInset), s.Padding(3, 13, 15))
						case p.low():
							return s.Of(s.Height(theme.ReplayBottomLow), s.Padding(3, 11, 5))
						}
						return s.Of(s.Height(theme.ReplayBottom), s.Padding(11, 11, 13))
					})).Children(func() {
						ui.Show(p.trying, p.trialControls, func() {
							ui.Show(p.empty, p.emptyControls, func() { p.controls(pick) })
						})
					})
				})
			})
			ui.Show(p.wide, func() {
				p.panel(ui.Column()).Style(side).Children(func() { p.moveList(true) })
			})
		})
	})
}

// topPanel is the panel over the board of an upright page. The key 着法 lies
// over its right end (movesKey).
func (p *replay) topPanel() {
	p.panel(ui.Column()).Style(s.Dynamic(func() s.Attr {
		if p.low() {
			return s.Height(theme.ReplayTopLow)
		}
		return s.Height(theme.ReplayTop)
	})).Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.PaddingX(6), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Width(theme.ReplayMovesKey)).Children(p.backKey)
			p.text(p.title, theme.ReplayLabel, inkText).Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center))
			ui.Box().Style(s.NoShrink(true), s.Width(theme.ReplayMovesKey))
		})
		ui.Show(func() bool { return p.book != nil && !p.trying() }, func() {
			// A long name gives way to the day and the length.
			ui.Row().Style(s.Justify(s.Center), s.PaddingX(theme.Space12)).Children(func() {
				p.text(func() string { return p.book.game().Name }, theme.Text12, inkSub).Style(s.MinWidth(0))
				p.text(func() string { return " · " + p.length() }, theme.Text12, inkSub).Style(s.NoShrink(true))
			})
		}, func() {
			p.text(func() string {
				if p.trying() || p.book != nil {
					return locales.TrialFrom(p.e.Replay.Get().Ply)
				}
				g := p.game()
				return locales.ReplayInfo(recordTitle(g), playedAt(g.PlayedAt), p.e.Replay.Get().Total)
			}, theme.Text12, inkSub).Style(s.TextAlign(s.Center), s.PaddingX(theme.Space12))
		})
	})
}

// movesKey is 着法, at the right end of the panel over the board and over the
// list it opens, so that it closes it too.
func (p *replay) movesKey() {
	ui.Row().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		if p.low() {
			return s.Top(theme.Space8 + 1)
		}
		return s.Top(theme.ReplayEdge + 1)
	})).Children(func() {
		ui.Row().PassThrough(true).Style(s.Grow(1), s.MaxWidth(theme.BoardColumn), s.PaddingX(theme.ReplayEdge+7), s.Justify(s.End)).Children(func() {
			component.Pressable(func() {
				p.stop()
				p.listing.Set(!p.listing.Peek())
			}).Label(locales.MovesKey).Expanded(p.listing.Get).Style(s.Size(s.Px(theme.ReplayMovesKey), s.Px(theme.ReplayKey))).Children(func() {
				ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ReplayKeyRadius), s.Dynamic(func() s.Attr {
					if p.listing.Get() {
						return s.Background(p.look().Pick)
					}
					return s.Of()
				})).Children(func() {
					p.text(locales.MovesKey, theme.ReplayNote, inkAccent).AccessHidden(true).Style(s.FontWeight(s.Semibold))
				})
			})
		})
	})
}

// movesSheet is the list of moves over the lower part of an upright page,
// floating as a sheet does under the panel with 着法. A press outside it closes it.
func (p *replay) movesSheet() {
	safe := p.c.SafeArea()
	ui.Column().Style(toScreenEdges(), s.Justify(s.End), s.Align(s.Center), s.Dynamic(func() s.Attr {
		const edge = theme.SheetEdge
		v, top := safe.Get(), float32(theme.ReplayEdge+theme.ReplayTop+edge)
		if p.low() {
			top = theme.Space8 + theme.ReplayTopLow + edge
		}
		return s.Padding(v.Top+top, v.Right+edge, v.Bottom+edge, v.Left+edge)
	})).Children(func() {
		ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0), s.Dynamic(func() s.Attr { return s.Background(p.look().ListScrim) })).
			OnClick(func() { p.listing.Set(false) })
		p.panel(ui.Column()).Label(p.listTitle).Style(s.Width(s.Fill), s.MaxWidth(theme.BoardColumn), s.Height(theme.ReplayList), s.Shrink(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
			return s.Of(s.Background(p.look().List), s.Radius(p.look().ListRadius))
		})).Children(func() { p.moveList(false) })
	})
}

func (p *replay) listTitle() string {
	if p.trying() {
		return locales.TrialMoves()
	}
	return locales.MovesTitle()
}

// round is a row of the list: the numbers of Red's move and of Black's, 0 for
// none.
type round struct{ n, red, black int }

// rounds puts count moves in rows, the first by first: when that is Black,
// Red has none in the first row.
func rounds(count int, first rules.Color) []round {
	skip := 0
	if first == rules.Black && count > 0 {
		skip = 1
	}
	rows := make([]round, (count+skip+1)/2)
	for i := range rows {
		rows[i].n = i + 1
		if n := 2*i + 1 - skip; n > 0 {
			rows[i].red = n
		}
		if n := 2*i + 2 - skip; n <= count {
			rows[i].black = n
		}
	}
	return rows
}

// moveList is the game's moves, or those tried, in a wide window's column or in
// the sheet of an upright page. The row of the move shown comes into view with
// each new move; between them the user scrolls as they like.
func (p *replay) moveList(wide bool) {
	type size struct {
		count int
		first rules.Color
		trial bool
	}
	const border = 1
	title, note, move := theme.ReplayLabel, theme.Text12, theme.Text14
	before := 3 // the rows over the one of the move shown
	inset, top, height, foot := float32(theme.ReplayListInset-border), float32(theme.ReplayListTop), float32(theme.ReplayRow), float32(theme.ReplayListFoot-border)
	if wide {
		title, note, move, before = theme.ReplayHeading, theme.ReplayNote, theme.Text16, 5
		inset, top, height, foot = theme.ReplayListInsetWide-border, theme.ReplayListTopWide, theme.ReplayRowWide, theme.ReplayListFootWide-border
	}
	now := ui.NewMemo(func() size { m, first := p.moves(); return size{len(m), first, p.trying()} })
	rows := ui.NewMemoFunc(func() []round { return rounds(now.Get().count, now.Get().first) }, nil)
	// row is the row of the move shown, from 0; -1 before the first.
	row := func() int {
		n := p.at()
		if n > 0 && now.Get().first == rules.Black {
			n++
		}
		return (n+1)/2 - 1
	}
	red := func(k skin.Replay) s.Color { return k.Red }
	head := float32(69)
	if wide {
		head = 61
	}
	ui.Row().Style(s.NoShrink(true), s.Height(head), s.PaddingX(inset), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		p.text(p.listTitle, title, inkText).Style(s.Grow(1), s.Basis(0))
		ui.Text(func() string {
			switch {
			case p.trying():
				return locales.TrialDone(p.at())
			case p.empty():
				return ""
			case wide:
				return locales.RoundsTotal(len(rows.Get()))
			}
			return locales.RoundOf(row()+1, len(rows.Get()))
		}).Style(component.TextStyle(note), p.ink(inkSub), s.NoWrap(true))
	})
	if wide {
		ui.Column().Style(s.NoShrink(true), s.PaddingX(inset)).Children(p.line)
		head++
	}
	columns := func(height float32, number, red, black func()) {
		ui.Row().Style(s.NoShrink(true), s.Height(height), s.PaddingX(inset), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Width(theme.ReplayRound), s.Justify(s.Center)).Children(number)
			for _, cell := range []func(){red, black} {
				ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(cell)
			}
		})
	}
	ui.Show(func() bool { return now.Get().count == 0 }, func() { p.noMoves(wide) }, func() {
		columns(top-border-head, func() { p.text(locales.Round, theme.Text12, inkSub) },
			func() { p.text(locales.SideRed, theme.Text12, red) }, func() { p.text(locales.SideBlack, theme.Text12, inkSub) })
		list := ui.List(rows.Get, func(r round) round { return r }, func(r round, _ ui.ListRow) {
			ui.Column().Children(func() {
				ui.Box().AccessHidden(true).Style(s.Height(1), s.MarginX(inset), s.Dynamic(func() s.Attr { return s.Background(p.look().Wash) }))
				columns(height-1, func() {
					p.text(func() string { return fmt.Sprintf("%02d", r.n) }, theme.ReplayNote, inkSub)
				}, func() { p.cell(r.red, move, red) }, func() { p.cell(r.black, move, inkText) })
			})
		}).RowHeight(height)
		list.Style(s.Grow(1), s.MinHeight(0), s.MarginBottom(foot))
		ui.Watch(row, func(row, _ int) {
			if row < len(rows.Peek()) {
				list.ScrollTo(max(0, row-before), s.Start) // whole rows from the top
			}
		})
	})
}

// noMoves is what the list shows without a move: a small board and what can be done.
func (p *replay) noMoves(wide bool) {
	over := float32(98)
	if wide {
		over = 189
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.PaddingX(theme.Space16)).Children(func() {
		ui.Box().Style(s.Height(over), s.MinHeight(0), s.Shrink(1))
		icon := ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Size(s.Px(theme.ReplayEmpty), s.Px(theme.ReplayEmpty)))
		paint(icon, p.look, func(pt *ui.Painter, r ui.Rect, k skin.Replay) {
			const step, disc = theme.ReplayEmpty / 4, 14
			for i := range 5 {
				d := float32(i) * step
				pt.Line(r.X+d, r.Y, r.X+d, r.Y+r.H, 1, k.Edge)
				pt.Line(r.X, r.Y+d, r.X+r.W, r.Y+d, 1, k.Edge)
			}
			piece := ui.Rect{X: r.X + 3*step - disc, Y: r.Y + 2*step - disc, W: 2 * disc, H: 2 * disc}
			pt.Fill(piece, k.List.Alpha(1), disc)
			pt.Border(piece, k.Accent, 1, disc)
		})
		icon.Children(func() {
			ui.Row().Style(s.Position(s.Absolute), s.Left(34), s.Top(18), s.Size(s.Px(28), s.Px(28)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				p.text(func() string { return "兵" }, theme.Text16, inkAccent)
			})
		})
		p.text(func() string {
			if p.trying() {
				return locales.TrialNone()
			}
			return locales.NoMoves()
		}, theme.ReplayLong, inkText).Style(s.MarginTop(21), s.LetterSpacing(1))
		ui.Text(func() string {
			if p.trying() {
				return locales.TrialNoneNote()
			}
			return locales.NoMovesNote()
		}).Style(component.TextStyle(theme.Text14), p.ink(inkSub), s.TextAlign(s.Center), s.MarginTop(10))
	})
}

// cell is the move n in the list; a press on it goes there. The moves of a
// trial only show.
func (p *replay) cell(n int, step theme.TextStyle, c func(skin.Replay) s.Color) {
	if n == 0 {
		return
	}
	name := func() string {
		if m, _ := p.moves(); n <= len(m) {
			return m[n-1]
		}
		return ""
	}
	shown := func() bool { return p.at() == n }
	label := func() string {
		_, first := p.moves()
		return locales.StepBy(n, sideName(mover(first, n))) + " · " + name()
	}
	component.Pressable(func() {
		p.listing.Set(false)
		p.seek(n)
	}).Label(label).AccessSelected(shown).Disabled(p.trying).Style(s.Size(s.Fill, s.Fill), s.PaddingX(theme.ReplayCell), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(theme.ReplayPick), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ReplayCell), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			k := p.look()
			if shown() {
				return s.Of(s.Background(k.Pick), s.BorderColor(k.Edge), s.TextColor(k.Accent), s.FontWeight(s.Semibold))
			}
			return s.Of(s.BorderColor(k.Edge.Alpha(0)), s.TextColor(c(k)), s.FontWeight(s.Medium))
		})).Children(func() {
			ui.Text(name).AccessHidden(true).Style(s.FontSize(step.Size), s.FixedLineHeight(step.LineHeight), s.SingleLine(true))
		})
	})
}

// infoPanel is the left panel of a wide window: the game, the players, the move
// shown and what can be done from it.
func (p *replay) infoPanel(side s.Attr) {
	// Where the panel is lower than the draft's, the room between gives way.
	room := func(height float32) { ui.Box().Style(s.Height(height), s.MinHeight(0), s.Shrink(1)) }
	mine := func() rules.Color {
		if p.game().Side == "black" {
			return rules.Black
		}
		return rules.Red
	}
	p.panel(ui.Column()).Style(side, s.Padding(10, 19, 21)).Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.MarginX(-11), s.Align(s.Center)).Children(func() {
			p.backKey()
			p.text(p.title, theme.ReplayTitle, inkText).Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.LetterSpacing(1))
			ui.Box().Style(s.NoShrink(true), s.Width(theme.ReplayKey))
		})
		room(12)
		p.line()
		if p.book != nil {
			p.bookCover(room)
		} else {
			room(28)
			p.text(func() string { return sourceTitle(p.game().Source) }, theme.Text14, inkText).Style(s.TextAlign(s.Center), s.NoShrink(true), s.FontWeight(s.Medium))
			room(23)
			ui.Row().Style(s.NoShrink(true), s.Align(s.Start), s.Justify(s.Center)).Children(func() {
				p.player(func() (string, *string) {
					g := p.game()
					return playerOf(g, mine()), p.e.me().Avatar
				})
				p.text(func() string { return "VS" }, theme.Title18, inkSub).AccessHidden(true).Style(s.NoShrink(true), s.MarginTop((theme.ReplayAvatar-theme.Title18.LineHeight)/2))
				p.player(func() (string, *string) {
					g := p.game()
					guests := map[rules.Color]bool{rules.Red: g.Guests.Red, rules.Black: g.Guests.Black}
					avatar := component.AvatarMale // the records keep no pictures
					switch {
					case g.Source == protocol.SourceComputer:
						avatar = component.AvatarComputer
					case guests[mine().Opponent()]:
						return playerOf(g, mine().Opponent()), nil
					}
					return playerOf(g, mine().Opponent()), &avatar
				})
			})
			room(16)
			p.text(p.length, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center), s.NoShrink(true))
			room(28)
		}
		ui.Column().Style(s.NoShrink(true), s.Height(theme.ReplayNow), s.PaddingX(theme.Space8), s.Align(s.Stretch), s.Justify(s.Center), s.Gap(10), s.Radius(theme.ReplayNowR), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			return s.Of(s.Background(p.look().Wash), s.BorderColor(p.look().Edge))
		})).Children(func() {
			p.text(func() string {
				switch n, first := p.at(), p.e.Replay.Get().First; {
				case p.trying():
					return locales.TrialOrigin(p.e.Replay.Get().Ply, n)
				case n > 0:
					return locales.StepBy(n, sideName(mover(first, n)))
				case p.empty():
					return locales.EndgamePractice()
				}
				return locales.Opening()
			}, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center))
			p.text(p.moveName, theme.ReplayMove, inkAccent).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
			p.text(p.turn, theme.Text14, inkText).Style(s.TextAlign(s.Center), s.FontWeight(s.Medium))
		})
		ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space8))
		ui.Show(func() bool { return !p.trying() }, func() {
			ui.Column().Style(s.NoShrink(true), s.Gap(13)).Children(func() { p.actions() })
		})
	})
}

// length is the day the game was played and how many moves it has.
func (p *replay) length() string {
	var ms int64
	if p.book != nil {
		ms = p.book.game().PlayedAt
	} else {
		ms = p.game().PlayedAt
	}
	r := p.e.Replay.Get()
	switch endgame := r.Active && r.Total == 0; {
	case ms == 0 && endgame: // an imported game can have no date
		return locales.Endgame()
	case ms == 0:
		return locales.GameLength(r.Total)
	case endgame:
		return locales.EndgameDate(playedAt(ms))
	}
	return locales.ReplayDate(playedAt(ms), r.Total)
}

func playerOf(g record.Game, c rules.Color) string {
	name := shownName(g.Players.Red, g.Guests.Red)
	if c == rules.Black {
		name = shownName(g.Players.Black, g.Guests.Black)
	}
	if name == "" && g.Source == protocol.SourceComputer {
		return locales.Computer()
	}
	return name
}

func (p *replay) player(of func() (name string, avatar *string)) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(9)).Children(func() {
		ui.Box().AccessHidden(true).Style(s.Radius(theme.RadiusFull), s.Padding(1), s.Dynamic(func() s.Attr { return s.Background(p.look().Edge) })).Children(func() {
			component.Avatar(theme.ReplayAvatar-2, func() *string { _, a := of(); return a })
		})
		p.text(func() string { name, _ := of(); return name }, theme.ReplayLabel, inkText).Style(s.MaxWidth(s.Fill))
	})
}

// actions are 录入棋谱, which keeps the whole game, or a saved game's 棋谱管理,
// and 从这里下.
func (p *replay) actions() [2]ui.Element {
	label, press, off := locales.ManageSaved, func() { p.book.managing.Set(true) }, func() bool { return p.e.Record.Get().Busy }
	if p.book == nil {
		label, press, off = p.save.label, p.save.press, p.save.done.Get
	}
	save := p.key(label, func() *ui.SVG { return saveIcon }, theme.ReplayIcon, theme.ReplayKeyRadius, false, func() {
		p.stop()
		press()
	}).Disabled(off)
	from := p.key(locales.PlayFromHere, func() *ui.SVG { return branchIcon }, theme.ReplayIcon, theme.ReplayKeyRadius, true, p.tryFrom).
		Disabled(func() bool { return !p.e.Replay.Get().Active })
	return [2]ui.Element{save, from}
}

// controls are the progress and the keys of the replay, under the board; an
// upright page has the move shown over them and the actions below.
func (p *replay) controls(pick func(wide, upright float32) float32) {
	r := p.e.Replay
	none := func() bool { return r.Get().Total == 0 }
	upright := func() bool { return !p.wide() }
	ui.Show(upright, func() {
		ui.Row().Style(s.NoShrink(true), s.Height(theme.Text14.LineHeight), s.PaddingX(2), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			p.text(p.moveName, theme.ReplayNote, inkAccent).Style(s.Grow(1), s.Basis(0), s.FontWeight(s.Semibold))
			p.text(p.turn, theme.Text12, inkSub).Style(s.NoShrink(true))
		})
	})
	ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.Align(s.Center), s.Gap(2)).Children(func() {
		step := func() string {
			if t := p.until.Get(); t != noTarget {
				return locales.ReplayUntil(t)
			}
			return locales.ReplayStep(r.Get().Ply, r.Get().Total)
		}
		p.plainKey(func() string { return locales.PickStep() + " · " + step() }, theme.ReplayStepKey, func() {
			p.stop()
			p.asking.Set(true)
		}, func() {
			p.text(step, theme.ReplayNote, inkText).AccessHidden(true).Style(s.NoShrink(true))
			ui.Icon(chooseIcon).Style(s.Size(s.Px(12), s.Px(12)), p.ink(inkText))
		}).Disabled(none)
		bar := ui.SliderBase(p.bar, 0, func() float64 { return float64(max(1, r.Get().Total)) }, ui.SliderOptions{Step: 1}).
			Label(locales.ReplayProgress).Value(step).Disabled(none).DimDisabled(false)
		bar.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				p.stop()
			}
		})
		bar.Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ReplayKey), s.MarginX(theme.ReplayKnob))
		type progress struct {
			skin.Replay
			done float32
		}
		paint(bar, func() progress {
			return progress{p.look(), float32(p.bar.Get()) / float32(max(1, r.Get().Total))}
		}, func(pt *ui.Painter, b ui.Rect, k progress) {
			const thick, knob = theme.ReplayTrack, theme.ReplayKnob
			track := ui.Rect{X: b.X, Y: b.Y + (b.H-thick)/2, W: b.W, H: thick}
			pt.Fill(track, k.Edge, thick/2)
			track.W *= k.done
			pt.Fill(track, k.Accent, thick/2)
			ball := ui.Rect{X: track.X + track.W - knob, Y: b.Y + b.H/2 - knob, W: 2 * knob, H: 2 * knob}
			pt.Fill(ball, k.OnMain, knob)
			pt.Fill(grow(ball, -theme.ReplayRim/2), k.Accent, knob)
		})
		speed := func() string { return strconv.FormatFloat(replaySpeeds[p.speed.Get()], 'g', -1, 64) + "×" }
		p.plainKey(func() string { return locales.ReplaySpeed() + " · " + speed() }, theme.ReplaySpeedKey, p.faster, func() {
			p.text(speed, theme.Text14, inkAccent).AccessHidden(true).Style(s.FontWeight(s.Semibold))
		})
	})
	ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Dynamic(func() s.Attr { return s.PaddingX(pick(33, 0)) })).Children(func() {
		step := func(label func() string, glyph *ui.SVG, onClick func(), off func() bool) {
			p.plainKey(label, theme.ReplayKey, onClick, func() {
				ui.Icon(glyph).Style(s.Size(s.Px(theme.ReplayIcon), s.Px(theme.ReplayIcon)), p.ink(inkText))
			}).Disabled(off)
		}
		atStart := func() bool { return r.Get().Ply == 0 }
		atEnd := func() bool { return r.Get().Ply == r.Get().Total }
		step(locales.ReplayFirst, firstIcon, func() { p.seek(0) }, atStart)
		step(locales.ReviewPrev, stepBackIcon, p.prev, atStart)
		p.key(func() string {
			switch {
			case p.playing.Get():
				return locales.PausePlay()
			case atEnd() && !none():
				return locales.ReplayAgain()
			}
			return locales.AutoPlay()
		}, func() *ui.SVG {
			if p.playing.Get() {
				return pauseIcon
			}
			return playIcon
		}, theme.ReplayPlayIcon, theme.RadiusFull, true, p.play).Disabled(none).
			Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.MinWidth(pick(theme.ReplayPlayWide, theme.ReplayPlay)) }))
		step(locales.ReviewNext, stepIcon, p.next, atEnd)
		step(locales.ReplayLast, lastIcon, func() { p.seek(r.Peek().Total) }, atEnd)
	})
	ui.Show(upright, func() {
		ui.Box().Style(s.Grow(1))
		pair(p.actions)
	})
}

// emptyControls take the place of controls for a game without moves.
func (p *replay) emptyControls() {
	ui.Row().Style(s.NoShrink(true), s.PaddingX(2), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		p.text(p.moveName, theme.ReplayLabel, inkAccent).Style(s.Grow(1), s.Basis(0))
		p.text(p.turn, theme.Text12, inkSub).Style(s.NoShrink(true))
	})
	ui.Box().Style(s.Grow(1))
	pair(p.actions)
}

// pair puts the two keys side by side, of one width unless a label needs more.
func pair(keys func() [2]ui.Element) {
	ui.Row().Style(s.NoShrink(true), s.Gap(theme.ReplayEdge)).Children(func() {
		for _, k := range keys() {
			k.Style(s.Grow(1))
		}
	})
}

// trialControls take the place of controls during a trial.
func (p *replay) trialControls() {
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
		if p.wide() {
			return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(theme.Space16), s.PaddingTop(theme.Space12), s.PaddingX(theme.Space8))
		}
		return s.Of(s.Justify(s.SpaceEvenly), s.Align(s.Stretch))
	})).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Dynamic(func() s.Attr {
			if p.wide() {
				return s.Of(s.Grow(2), s.Basis(0))
			}
			return s.Of()
		})).Children(func() {
			p.text(func() string { return p.turn() + " · " + locales.TrialCount(p.at()) }, theme.ReplayLabel, inkText).Style(s.TextAlign(s.Center))
			p.text(locales.TrialHint, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center))
		})
		ui.Column().Style(s.Dynamic(func() s.Attr {
			if p.wide() {
				return s.Of(s.Grow(3), s.Basis(0))
			}
			return s.Of()
		})).Children(func() {
			pair(func() [2]ui.Element {
				undo := p.key(locales.TrialUndo, nil, 0, theme.ReplayKeyRadius, false, p.e.Core.SandboxUndo).Disabled(func() bool { return !p.e.Sandbox.Get().CanUndo })
				return [2]ui.Element{undo, p.key(locales.BackToRecord, nil, 0, theme.ReplayKeyRadius, true, p.endTrial)}
			})
		})
	})
}

// dialog is a panel in the middle of what the keyboard leaves of the window.
func (p *replay) dialog(open *ui.Signal[bool], label func() string, width float32, scrim func(skin.Replay) s.Color, body func(panel ui.Element)) {
	safe := p.c.SafeArea()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			v := safe.Get()
			return s.Of(s.Padding(v.Top, theme.Space16, v.Bottom), s.Background(scrim(p.look())))
		}))
		p.panel(panel).Label(label).Style(s.Width(s.Fill), s.MaxWidth(width))
		body(panel)
	})
}

// targetDialog asks for a move by its number, to jump to or to play to.
func (p *replay) targetDialog() {
	p.dialog(p.asking, locales.PickStep, theme.ReplayDialog, func(k skin.Replay) s.Color { return k.Scrim }, func(panel ui.Element) {
		r := p.e.Replay.Peek()
		value, problem := ui.NewSignal(strconv.Itoa(min(r.Total, r.Ply+4))), ui.NewSignal("")
		// number reads the input, false when it is no move of the game.
		number := func() (int, bool) {
			n, err := strconv.Atoi(strings.TrimSpace(value.Peek()))
			if err != nil || n < 0 || n > r.Total {
				problem.Set(locales.StepInvalid(r.Total))
				return 0, false
			}
			return n, true
		}
		jump := func() {
			if n, ok := number(); ok {
				p.asking.Set(false)
				p.seek(n)
			}
		}
		playTo := func() {
			n, ok := number()
			switch {
			case !ok:
			case n <= p.e.Replay.Peek().Ply:
				problem.Set(locales.StepBehind())
			default:
				p.asking.Set(false)
				p.run(n)
			}
		}
		panel.Style(s.Padding(theme.Space20, theme.Space16, theme.Space16))
		p.text(locales.PickStep, theme.Title18, inkText).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
		p.text(func() string { return locales.PickStepNote(r.Ply, r.Total) }, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center), s.MarginBottom(theme.Space12))
		in := component.TextInput(value, locales.TargetStep, nil, jump)
		in.Label(locales.TargetStep).Error(problem.Get)
		in.Keyboard(ui.KeyboardNumber).MaxLength(5).ReturnKey(ui.ReturnGo).OnChange(func() { problem.Set("") })
		in.SetTextSelection(0, len(value.Peek()))
		in.AutoFocus()
		ui.Text(problem.Get).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.MinHeight(theme.Space24), s.PaddingY(3), s.TextAlign(s.Center), s.FontWeight(s.Semibold),
			p.ink(func(k skin.Replay) s.Color { return k.Red }))
		ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
			p.key(locales.Cancel, nil, 0, theme.ReplayKeyRadius, false, func() { p.asking.Set(false) }).Style(s.Grow(2))
			p.key(locales.JumpToStep, nil, 0, theme.ReplayKeyRadius, false, jump).Style(s.Grow(3))
			p.key(locales.PlayToStep, nil, 0, theme.ReplayKeyRadius, true, playTo).Style(s.Grow(3))
		})
	})
}
