package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Profile is the profile page (P05), which 编辑 changes in place.
func Profile(e Env) {
	editing := ui.NewSignal(false)
	ui.Show(editing.Get, func() { editProfile(e, func() { editing.Set(false) }) }, func() {
		component.Header(locales.PageProfile, e.Router.Back, func() {
			component.HeaderAction(locales.Edit, func() { editing.Set(true) })
		})
		profileBody(e, false, func() {
			profileAvatar(func() *string { return e.me().Avatar })
			text(func() string { return e.me().Name }, theme.Title18, theme.Ink).Style(s.MarginTop(theme.Space12), s.TextAlign(s.Center))
			text(func() string { return locales.UserNumber(e.me().ID) }, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4))
		})
	})
}

// editProfile is the page while the nickname and the avatar are changed; done
// ends that.
func editProfile(e Env, done func()) {
	f := newProfileForm(e, done)
	// A save on its way cannot be taken back.
	cancel := func() {
		if !f.saving.Peek() {
			done()
		}
	}
	ui.Shortcut(0, ui.KeyBack, cancel)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, cancel)
	ui.Shortcut(ui.Alt, ui.KeyLeft, cancel)

	choose := ui.NewSignal(false)
	avatarSheet(choose, f.avatar)
	component.Header(locales.PageProfile, nil, func() {
		component.HeaderAction(locales.Cancel, cancel).Disabled(f.saving.Get).
			Style(s.Position(s.Absolute), s.Left(0), s.PaddingLeft(theme.Space20), s.PaddingRight(theme.Space8))
		component.HeaderAction(locales.Save, f.save).Disabled(func() bool { return !f.valid() || e.Account.Get().Busy })
	})
	profileBody(e, true, func() {
		component.Pressable(func() { choose.Set(true) }).Label(locales.ChangeAvatar).Disabled(f.saving.Get).Children(func() {
			ui.Box().Style(component.Sink).Children(func() {
				profileAvatar(func() *string { a := f.avatar.Get(); return &a })
				badge(swapIcon, theme.ProfileBadge).Style(s.Right(0), s.Bottom(0))
			})
		})
		ui.Box().Style(s.Width(theme.ProfileName), s.MarginTop(theme.Space12)).Children(func() {
			f.nameInput().Style(s.TextAlign(s.Center))
		})
		f.nameCount().Style(s.MarginTop(theme.Space4))
		text(func() string { return locales.UserNumber(e.me().ID) }, theme.Text12, theme.BtnSecondaryDisabledText).Style(s.MarginTop(theme.Space4))
	})
}

// profileBody is the page below its header: what top makes in the middle, then
// the strength in both games. off greys the strength, which cannot be changed.
func profileBody(e Env, off bool, top func()) {
	c := ui.Current()
	closed := func() { component.ShowToast(c, locales.NotOpen()) }
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space24, theme.Space20)).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.MarginBottom(theme.Space12)).Children(top)
			strength(locales.StrengthXiangqi, "xiangqi", func() protocol.Strength { return e.me().Ratings.Xiangqi }, off, closed)
			strength(locales.StrengthJieqi, "jieqi", func() protocol.Strength { return e.me().Ratings.Jieqi }, off, closed)
		})
	})
}

func profileAvatar(avatar func() *string) {
	framedAvatar(theme.ProfileAvatar, theme.ProfileFrame, avatar)
}

// strength is the rank, the rating and the record in one game; before
// placement, the progress stands for the rating.
func strength(title func() string, game string, of func() protocol.Strength, off bool, onClick func()) {
	ink, muted := theme.Ink, theme.InkMuted
	if off {
		ink, muted = theme.BtnSecondaryDisabledText, theme.BtnSecondaryDisabledText
	}
	placed := func(r protocol.Strength) bool { return r.Score != nil && r.Level != nil }
	component.Pressable(onClick).Disabled(off).Style(s.MinHeight(theme.StrengthHeight), s.PaddingY(theme.Space12),
		s.BorderWidth(0, 0, theme.RowLine), s.BorderColor(theme.Line), s.Align(s.Center)).Children(func() {
		ui.Column().Style(component.Sink, s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
				text(title, theme.Text14, ink).Style(s.NoWrap(true))
				text(func() string {
					if r := of(); placed(r) {
						return locales.RatingScore(*r.Score)
					} else {
						return locales.Placement(r.PlacementGames, r.PlacementTotal)
					}
				}, theme.Text14, ink).Style(s.FontWeight(s.Semibold), s.NoWrap(true))
				// The long English names take a second line.
				text(func() string {
					if r := of(); placed(r) {
						return rankName(game, *r.Level)
					}
					return locales.Unrated()
				}, theme.Text14, ink).Style(s.FontWeight(s.Semibold), s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(s.End))
			})
			text(func() string {
				r := of()
				if r.Games == 0 {
					return locales.NoRatedGames()
				}
				return locales.GameRecord(r.Games, r.Wins, r.Draws, r.Losses)
			}, theme.Text12, muted)
		})
	})
}
