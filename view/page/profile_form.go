package page

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// maxName is the greatest length of a nickname, in characters; the server
// checks it with the other rules (name-invalid).
const maxName = 12

// profileForm is the nickname and the avatar being changed, on the
// pages that confirm them and on the profile page: the account's, or without
// one those this device keeps.
type profileForm struct {
	e            Env
	name, avatar *ui.Signal[string]
	saving       *ui.Signal[bool]
	done         func()
}

// newProfileForm starts from the nickname and the avatar of me. done runs
// once the account or the device holds what the form shows; after a refused save, which the core has
// told with a toast, the form stays as it is.
func newProfileForm(e Env, me protocol.Me, done func()) *profileForm {
	name, avatar := me.Name, component.AvatarMale
	if me.Avatar != nil && *me.Avatar != "" {
		avatar = *me.Avatar
	}
	if name == "" {
		name = account.DefaultName()
	}
	f := &profileForm{e: e, name: ui.NewSignal(name), avatar: ui.NewSignal(avatar), saving: ui.NewSignal(false), done: done}
	ui.WatchFunc(e.Account.Get, func(a, _ account.Snapshot) {
		if f.saving.Peek() && !a.Busy {
			f.saving.Set(false)
			if f.saved() {
				done()
			}
		}
	}, nil)
	return f
}

func (f *profileForm) trimmed() string { return strings.TrimSpace(f.name.Get()) }

func (f *profileForm) valid() bool {
	n := utf8.RuneCountInString(f.trimmed())
	return n > 0 && n <= maxName && !strings.ContainsFunc(f.trimmed(), unicode.IsControl)
}

// changes are the nickname and the avatar where they differ from the
// account's, empty where they do not.
func (f *profileForm) changes() (name, avatar string) {
	me := f.e.me()
	if v := f.trimmed(); v != me.Name {
		name = v
	}
	if v := f.avatar.Get(); me.Avatar == nil || v != *me.Avatar {
		avatar = v
	}
	return name, avatar
}

func (f *profileForm) saved() bool {
	name, avatar := f.changes()
	return name == "" && avatar == ""
}

// save asks the core to save what changed. The core ignores a request while
// another is under way, so save does too.
func (f *profileForm) save() {
	switch {
	case !f.valid() || f.saving.Peek() || f.e.Account.Peek().Busy:
	case f.saved():
		f.done()
	default:
		f.saving.Set(true)
		if f.e.Account.Peek().Me == nil {
			f.e.Core.SetLocalProfile(f.trimmed(), f.avatar.Peek())
			return
		}
		f.e.Core.SetProfile(f.changes())
	}
}

// nameInput is the input of the nickname, with the button that clears it. Like
// the avatar, it takes no change while a save is on its way: the answer is
// compared with what the form shows.
// nameInput is the input of the nickname, with a key at its end: it clears the
// input, or with again puts another made-up nickname in it.
func (f *profileForm) nameInput(again bool) *ui.TextInputElement {
	in := component.TextInput(f.name, locales.Nickname, nil, f.save)
	in.Disabled(f.saving.Get)
	in.ReturnKey(ui.ReturnDone)
	in.MaxLength(maxName) // typing stops at the limit; a name the account came with may be longer
	in.Style(s.PaddingRight(44), s.Focused(s.PaddingRight(43)))
	key := s.Of(s.Position(s.Absolute), s.Right(0), s.Top(0), s.Size(s.Px(44), s.Px(44)), s.Align(s.Center), s.Justify(s.Center))
	if again {
		component.Key(func() { f.name.Set(account.DefaultName()) }).Label(locales.RandomName).Disabled(f.saving.Get).Style(key).Children(func() {
			component.IconWash(theme.HoverIconDisc)
			ui.Icon(shuffleIcon).Style(component.Dip(), s.Size(s.Px(22), s.Px(22)), s.TextColor(theme.Ink))
		})
		return in
	}
	component.Key(func() { f.name.Set(""); in.Focus() }).Label(locales.Clear).Disabled(f.saving.Get).Hidden(func() bool { return f.name.Get() == "" }).
		Style(key).Children(func() {
		component.IconWash(theme.HoverIconDisc)
		ui.Row().Style(s.Size(s.Px(16), s.Px(16)), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusFull), s.Background(theme.Line)).Children(func() {
			ui.Icon(crossIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Paper))
		})
	})
	return in
}

// nameCount is the length of the nickname beside the limit.
func (f *profileForm) nameCount() ui.Element {
	count := func() int { return utf8.RuneCountInString(f.trimmed()) }
	return text(func() string { return locales.NicknameCount(count(), maxName) }, theme.Text12, theme.InkMuted).
		Style(s.Dynamic(func() s.Attr {
			if count() > maxName {
				return s.TextColor(theme.Danger)
			}
			return s.Of()
		}))
}
