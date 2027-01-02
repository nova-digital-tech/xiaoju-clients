package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

var levelNames = map[local.Level]func() string{
	local.LevelNovice:   locales.LevelNovice,
	local.LevelBeginner: locales.LevelBeginner,
	local.LevelMedium:   locales.LevelMedium,
	local.LevelAdvanced: locales.LevelAdvanced,
}

func levelName(l local.Level) string {
	if name := levelNames[l]; name != nil {
		return name()
	}
	return ""
}

// side is the user's choice of side before a game against the computer.
type side int

const (
	sideRed side = iota
	sideRandom
	sideBlack
)

var sides = []side{sideRed, sideRandom, sideBlack}

func (c side) String() string {
	return [...]func() string{locales.SideRed, locales.SideRandom, locales.SideBlack}[c]()
}

// computerConfig is the game the settings ask for. The computer gives the
// handicap; its squares are named on Red's half (local.Config.Handicap).
func computerConfig(level local.Level, c side, base, step int64, given component.Handicap) local.Config {
	cfg := local.Config{Engine: [2]bool{rules.Black: true}, Level: level, RandomSide: c == sideRandom, Handicap: given.Squares()}
	if c == sideBlack {
		cfg.Engine = [2]bool{rules.Red: true}
	}
	if base > 0 {
		cfg.Time = clock.Control{Main: base, MoveLimit: step}
	}
	return cfg
}

func minutes(ms int64) string {
	if ms == 0 {
		return locales.NoTimeLimit()
	}
	return locales.Minutes(int(ms / 60000))
}

func seconds(ms int64) string {
	if ms == 0 {
		return locales.NoMoveLimit()
	}
	return locales.SecondsLimit(int(ms / 1000))
}

// computerSheet is the settings of a game against the computer (P10): the
// level, the side, the time, and the pieces
// the computer gives, tapped on its half of the start.
func computerSheet(e Env, open *ui.Signal[bool]) {
	c := ui.Current()
	level := ui.NewSignal(local.Levels[0])
	chosen := ui.NewSignal(sideRed)
	base, step := ui.NewSignal(int64(0)), ui.NewSignal(local.MoveLimitMs[0])
	given := ui.NewSignal(component.Handicap{})
	// The computer's pieces in its colour; Red's, as the squares are named,
	// while the side is left to chance.
	computer := func() rules.Color {
		if chosen.Get() == sideRed {
			return rules.Black
		}
		return rules.Red
	}
	// Where the board has no room in the panel a line opens it in a panel of
	// its own, which takes this one's place while it is open.
	size := pageRoom()
	compact := ui.NewMemo(func() bool {
		v, rows := size(), 3
		if base.Get() > 0 {
			rows++
		}
		return computerCompact(v.Width, v.Height, rows)
	}).Get
	other, _ := aside(open)
	hand := ui.NewSignal(false)
	openHand := other(hand)
	handSheet(e, hand, locales.HandicapTitle, locales.HandicapHint, given, computer)
	start := func() {
		if !open.Peek() {
			return // pressed already; the sheet is sliding out
		}
		if e.Core.StartLocalGame(computerConfig(level.Peek(), chosen.Peek(), base.Peek(), step.Peek(), given.Peek())) != nil {
			component.ShowToast(c, locales.CodeInternal())
			return
		}
		open.Set(false)
		e.Open(core.PageGame, ComputerArg)
	}
	component.Sheet(open, locales.ComputerGame, func() {
		ui.Column().Style(s.PaddingTop(theme.Space8)).Children(func() {
			setupLine(locales.ComputerLevel, func() { component.Segmented(locales.ComputerLevel, level, local.Levels[:], levelName) })
			setupLine(locales.ComputerSide, func() { component.Segmented(locales.ComputerSide, chosen, sides, side.String) })
			setupLine(locales.GameTime, func() {
				component.Segmented(locales.GameTime, base, append([]int64{0}, local.BaseMs[:]...), minutes)
			})
			ui.Show(func() bool { return base.Get() > 0 }, func() {
				setupLine(locales.MoveTime, func() { component.Segmented(locales.MoveTime, step, local.MoveLimitMs[:], seconds) })
			})
			ui.Show(compact, func() { handRow(given.Get, openHand) }, func() {
				ui.Column().Children(func() { handicapField(given, locales.HandicapHint, computer, e.Skin.Get) })
			})
		})
	}, func() {
		component.PrimaryButton(component.Normal, locales.StartGame, start).Style(s.MarginTop(theme.Space16))
	})
}

// computerCompact says whether the panel of a game against the computer, with
// rows lines of settings, has no room for the handicap board in a page w wide
// and u high: narrower than the 360 the panel is designed at, or too low for
// the lines, the board and the key (Design System, HubPage).
func computerCompact(w, u float32, rows int) bool {
	board := min(component.HandicapWidth, w-2*theme.SheetEdge-2*theme.SheetInset) * theme.HandicapHigh / theme.HandicapWide
	need := 2*theme.SheetEdge + theme.SheetTop + theme.RuleWidth + theme.Space8 + float32(rows)*theme.RowHeight +
		theme.HandicapOver + board + theme.Space16 + theme.FootKey + theme.SheetInset
	return w < theme.HubWide || u < need
}

// setupLine is a line of the settings of a game: what it sets, and its control.
func setupLine(label func() string, control func()) {
	ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Gap(theme.Space16), s.NoShrink(true)).Children(func() {
		text(label, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true)).AccessHidden(true)
		ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(control)
	})
}

// handicapField chooses the pieces given, on a four-row board of side's.
func handicapField(given *ui.Signal[component.Handicap], hint func() string, side func() rules.Color, look func() *skin.Skin) {
	ui.Row().Style(s.MarginTop(theme.Space12), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		text(locales.HandicapTitle, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold))
		text(func() string {
			if n := given.Get().Count(); n > 0 {
				return locales.HandicapCount(n)
			}
			return locales.HandicapNone()
		}, theme.Text12, theme.InkMuted).Style(s.Grow(1))
		ui.Show(func() bool { return given.Get().Count() > 0 }, func() {
			component.Key(func() { given.Set(component.Handicap{}) }).Label(locales.ClearHandicap).Children(func() {
				component.PlainWash(s.Insets(-theme.Space4, -theme.Space8))
				text(locales.ClearHandicap, theme.Text14, theme.Ink).Style(component.Dip(), s.FontWeight(s.Semibold))
			})
		})
	})
	text(hint, theme.Text12, theme.InkMuted).Style(s.MarginBottom(theme.Space12))
	component.HandicapBoard(side, given.Get, look, func(sq rules.Square) {
		given.Update(func(h component.Handicap) component.Handicap { h[sq] = !h[sq]; return h })
	})
}
