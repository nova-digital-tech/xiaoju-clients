package view

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// phoneOf is an account with the log-in methods and the masked phone given.
func phoneOf(id, masked string, methods ...string) account.Snapshot {
	me := ratedMe("小橘", "f")
	me.ID, me.Bindings, me.MaskedPhone = id, methods, masked
	return account.Snapshot{State: account.SignedIn, Me: me, WeChat: true, QQ: true}
}

// phoneRow are the three words of "bound", "not bound" and the row's label in
// each language.
var phoneRow = map[string][3]string{
	"zh-Hans": {"已绑定", "未绑定", "手机号"},
	"zh-Hant": {"已綁定", "未綁定", "手機號"},
	"en":      {"Linked", "Not linked", "Phone number"},
}

// The phone's row shows the server's masked number of a bound phone and
// nothing else of it: without the binding it says so whatever number is left,
// and a missing or odd value, a whole number above all, shows only as bound.
func TestBindingsPhoneValue(t *testing.T) {
	const phone = protocol.MethodPhone
	for _, c := range []struct {
		masked  string
		methods []string
		want    int // an index of phoneRow, or -1 for the masked number itself
	}{
		{"138****5678", []string{phone}, -1},
		{"199****0001", []string{phone, "wechat"}, -1},
		{"+65 ****5678", []string{phone}, -1},
		// An older server sends none.
		{"", []string{phone}, 0},
		// Not bound, with a number left over.
		{"138****5678", nil, 1},
		{"+65 ****5678", []string{"wechat", "qq"}, 1},
		{"13812345678", []string{"qq"}, 1},
		// Whole numbers and other forms.
		{"13812345678", []string{phone}, 0},
		{"+8613812345678", []string{phone}, 0},
		{"+6591234567", []string{phone}, 0},
		{"+86 138****5678", []string{phone}, 0},
		{"138****567", []string{phone}, 0},
		{"138****56789", []string{phone}, 0},
		{"138***5678", []string{phone}, 0},
		{"138*****5678", []string{phone}, 0},
		{"238****5678", []string{phone}, 0},
		{"1381234****", []string{phone}, 0},
		{"+65****5678", []string{phone}, 0},
		{"+65  ****5678", []string{phone}, 0},
		{"+65 ****567", []string{phone}, 0},
		{"+60 ****5678", []string{phone}, 0},
		{" 138****5678", []string{phone}, 0},
		{"138****5678\n", []string{phone}, 0},
		{"138＊＊＊＊5678", []string{phone}, 0},
		{"１３８****5678", []string{phone}, 0},
		{"已绑定 138****5678", []string{phone}, 0},
	} {
		for lang, words := range phoneRow {
			s := phoneOf("u1", c.masked, c.methods...)
			s.WeChat, s.QQ = false, false // a device without them: the phone's row is the only one
			f, a, tt := openPage(t, core.PageBindings, s)
			tt.SetLocale(lang)
			tt.Advance(time.Second)
			tt.Frame()
			want := c.masked
			if c.want >= 0 {
				want = words[c.want]
			}
			label := boxOf(t, tt, lang, words[2])
			// The words of the other rows differ here, so the row's value is the one text of its kind.
			value := boxOf(t, tt, lang+" "+c.masked, want)
			if value.Y+value.H < label.Y || label.Y+label.H < value.Y {
				t.Errorf("%s, %q bound %v: %q at %v is not on the row of %v", lang, c.masked, c.methods, want, value, label)
			}
			if c.want >= 0 && c.masked != "" && strings.Contains(strings.Join(tt.Texts(), "\x00"), c.masked) {
				t.Errorf("%s: %q shows on the page: %q", lang, c.masked, tt.Texts())
			}
			// The row is read only: a press on it does nothing.
			for _, p := range []ui.Point{{X: value.X + value.W/2, Y: value.Y + value.H/2}, {X: label.X + label.W/2, Y: label.Y + label.H/2}, {X: (label.X + label.W + value.X) / 2, Y: label.Y + label.H/2}} {
				tt.ClickAt(p)
				tt.Frame()
			}
			wantPath(t, a, "/bindings")
			wantCalls(t, f)
			if _, ok := tt.Find(words[2]); !ok {
				t.Errorf("%s: the page changed after a press: %q", lang, tt.Texts())
			}
		}
	}
}

// The row follows the account shown: a binding, an unbinding, an answer
// without the number, another account, each at once.
func TestBindingsPhoneFollowsAccount(t *testing.T) {
	f, _, tt := openPage(t, core.PageBindings, phoneOf("u1", "138****5678", protocol.MethodPhone))
	wantText(t, tt, "138****5678")
	for _, step := range []struct {
		s          account.Snapshot
		want, gone string
	}{
		{phoneOf("u1", "", "wechat"), "未绑定", "138****5678"},                                  // unbound
		{phoneOf("u1", "+65 ****4567", protocol.MethodPhone), "+65 ****4567", "138****5678"}, // bound again
		{phoneOf("u1", "", protocol.MethodPhone), "已绑定", "+65 ****4567"},                     // an answer without it
		{phoneOf("u1", "139****0001", protocol.MethodPhone), "139****0001", "+65 ****4567"},
		{phoneOf("u2", "", "qq"), "未绑定", "139****0001"}, // another account
		{phoneOf("u2", "137****2222", protocol.MethodPhone, "qq"), "137****2222", "139****0001"},
	} {
		publish(f, tt, step.s)
		wantText(t, tt, step.want)
		wantNoText(t, tt, step.gone)
	}
	// Logged out, the page gives way; the number is in no page after it.
	publish(f, tt, account.Snapshot{State: account.SignedOut})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantNoText(t, tt, "137****2222", "139****0001")
	checkReads(t, tt)
}

// At the draft's sizes and those between, in the three languages, the row's
// label and value show whole on one line, the value at the right edge of the
// page's column, and the other rows are as they were.
func TestBindingsPhoneLayout(t *testing.T) {
	for _, z := range windowsOf() {
		for lang, words := range phoneRow {
			if only := os.Getenv("PAVILION_LANG"); os.Getenv("PAVILION_SHOTS") != "" && only != "" && only != lang {
				continue // sized shows the pictures' language
			}
			for name, s := range map[string]account.Snapshot{
				"security":         phoneOf("u1", "138****5678", protocol.MethodPhone, "wechat"),
				"securitySG":       phoneOf("u1", "+65 ****5678", protocol.MethodPhone, "wechat"),
				"securityFallback": phoneOf("u1", "", protocol.MethodPhone),
				"securityUnbound":  phoneOf("u1", "", "wechat", "qq"),
			} {
				where := name + " " + lang
				_, _, tt := openPage(t, core.PageBindings, s)
				tt.SetReduceMotion(true)
				tt.SetLocale(lang)
				sized(tt, z)
				want := s.Me.MaskedPhone
				switch name {
				case "securityFallback":
					want = words[0]
				case "securityUnbound":
					want = words[1]
				}
				label, value := boxOf(t, tt, where, words[2]), boxOf(t, tt, where, want)
				if need := natural(want, theme.Text14); value.W+0.5 < need {
					t.Errorf("%s %v: %q has %v of the %v it needs", where, z, want, value.W, need)
				}
				if need := natural(words[2], theme.Text16); label.W+0.5 < need {
					t.Errorf("%s %v: the label has %v of the %v it needs", where, z, label.W, need)
				}
				if meet(label, value) || value.Y+value.H < label.Y || label.Y+label.H < value.Y {
					t.Errorf("%s %v: label %v and value %v are not side by side", where, z, label, value)
				}
				// Right-aligned as the rows above it, whose values are words.
				other := boxOf(t, tt, where, words[map[bool]int{true: 1, false: 0}[name == "securityFallback"]])
				if d := (other.X + other.W) - (value.X + value.W); d > 0.5 || d < -0.5 {
					t.Errorf("%s %v: the value ends at %v, the row above at %v", where, z, value.X+value.W, other.X+other.W)
				}
				inWindow(t, tt, z, where)
				if slices.Contains(pavilionSizes, z) {
					shot(t, tt, name, z)
				}
			}
		}
	}
}
