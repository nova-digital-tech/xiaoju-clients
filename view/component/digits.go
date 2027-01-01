package component

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The cells of a DigitInput (Design System, DigitInput).
const (
	digitHeight = 48
	digitGap    = 5
	digitRadius = 6
	digitSize   = 25
	digitCaret  = 20 // the bar in the empty cell typed into next
	digitBusy   = 0.6
	digitMask   = "•"
)

// OnlyDigits keeps the digits of what was typed or pasted, n at most.
func OnlyDigits(v string, n int) string {
	v = strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, v)
	return v[:min(len(v), n)]
}

// Digits is a DigitInput as its page reaches it.
type Digits struct {
	// Input is the one real input: the focus, the keyboard and the name are its.
	Input *ui.TextInputElement
	// Set replaces what is typed, as a key of the page that pastes or clears
	// does, and leaves the input ready to type after it.
	Set func(string)
}

// DigitInput is the input of a number of n digits shown one to a cell (分格输入),
// as wide as its parent. One real text input edits value; the cells only show
// it, so the focus never moves between them. A press on a cell that has a digit
// selects that digit, which the next one typed replaces. masked shows a dot for
// each digit and keeps them from assistive technology. While wrong says so the
// cells are edged as an error; while busy nothing is typed. onSubmit, when not
// nil, runs on Enter: nothing is sent by the last digit alone.
func DigitInput(value *ui.Signal[string], n int, masked bool, label func() string, wrong, busy func() bool, onSubmit func()) Digits {
	var in *ui.TextInputElement
	at := ui.NewSignal(len(value.Peek())) // the cell typed into next
	focused := ui.NewSignal(false)
	c := ui.Current()
	// follow takes the place from the input, after it has handled what came.
	follow := func() {
		start, _ := in.TextSelection()
		at.Set(min(start, len(value.Peek())))
	}
	kept := value.Peek() // what stood before the input last changed
	set := func(v string) {
		v = OnlyDigits(v, n)
		kept = v
		value.Set(v)
		in.SetTextSelection(len(v), len(v))
		at.Set(len(v))
	}
	box := ui.Box().Style(s.Width(s.Fill), s.Height(digitHeight), s.NoShrink(true), s.Dynamic(func() s.Attr {
		if busy() {
			return s.Opacity(digitBusy)
		}
		return s.Opacity(1)
	}))
	width := box.Size()
	box.Children(func() {
		// Under the cells and never seen: it is typed into, not looked at.
		in = ui.TextInputBase(value).Keyboard(ui.KeyboardNumber).MaxLength(n).Autocorrect(false).Password(masked)
		in.Label(label)
		in.Style(s.Position(s.Absolute), s.Insets(0), s.Opacity(0)).FocusRing(false).ReadOnly(busy) // not disabled: the focus and the keyboard stay for the answer
		in.OnFocus(focused.Set)
		in.OnChange(func() {
			// Read-only stops the keys; whatever else came meanwhile is undone.
			if busy() {
				value.Set(kept)
				return
			}
			if v := OnlyDigits(value.Peek(), n); v != value.Peek() {
				value.Set(v)
			}
			kept = value.Peek()
			// A digit replaced in a full number: the next one is replaced next.
			if start, end := in.TextSelection(); start == end && start < n && len(value.Peek()) == n {
				in.SetTextSelection(start, start+1)
			}
			follow()
		})
		// A paste replaces the whole number, whatever stands between its digits.
		in.OnPaste(func(text string) bool {
			if !busy() {
				set(text)
			}
			return true
		})
		in.OnKey(func(k ui.KeyEvent) bool {
			if onSubmit != nil && k.Key == ui.KeyEnter {
				if !k.Repeat {
					onSubmit()
				}
				return true
			}
			c.Post(follow) // an arrow moved the caret
			return false
		})
		ui.Row().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0), s.Gap(digitGap)).Children(func() {
			for i := range n {
				digit := func() string {
					v := value.Get()
					switch {
					case i >= len(v):
						return ""
					case masked:
						return digitMask
					}
					return v[i : i+1]
				}
				on := func() bool { return focused.Get() && !busy() && i == min(at.Get(), n-1) }
				ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Radius(digitRadius), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
					switch {
					case wrong():
						return s.Of(s.Background(theme.DigitBg), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.Danger))
					case on():
						return s.Of(s.Background(theme.DigitBgOn), s.BorderWidth(2), s.BorderColor(theme.DigitBorderOn))
					}
					return s.Of(s.Background(theme.DigitBg), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.DigitBorder))
				})).Children(func() {
					ui.Show(func() bool { return digit() != "" }, func() {
						ui.Text(digit).Style(TextStyle(theme.Text16), s.FontSize(digitSize), s.FixedLineHeight(digitHeight-2*digitGap), s.TextColor(theme.Ink))
					}, func() {
						ui.Show(on, func() { ui.Box().Style(s.Width(1.5), s.Height(digitCaret), s.Background(theme.Ink)) })
					})
				})
			}
		})
		// Over the cells: a press gives the input the focus and the place.
		ui.Box().AccessHidden(true).KeepFocus().Style(s.Position(s.Absolute), s.Insets(0), s.Cursor(s.CursorText)).OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerRelease || busy() {
				return
			}
			in.Focus()
			v, w := value.Peek(), width.Peek().Width
			if i := int(ev.X * float32(n) / max(w, 1)); i >= 0 && i < len(v) {
				in.SetTextSelection(i, i+1)
				at.Set(i)
			} else {
				in.SetTextSelection(len(v), len(v))
				at.Set(len(v))
			}
		})
	})
	return Digits{Input: in, Set: set}
}
