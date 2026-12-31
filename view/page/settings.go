package page

import (
	"strings"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Settings is the settings page (P07): the move sound, the
// board coordinates and the skin, which the core keeps per account, and the
// interface language, which MyGo keeps for the device.
func Settings(e Env) {
	component.Header(locales.PageSettings, e.Router.Back, nil)
	choosing := ui.NewSignal(false)
	languageSheet(e, choosing)
	scroll(func() {
		hillsAfter(true)(ui.Column().Style(s.Padding(theme.Space24, theme.Space20)).Children(func() {
			boardPrefs(e, false)
			component.ListRow(component.Row{Label: locales.Language, Value: func() string { return languageName(languageShown()) }, Arrow: true},
				func() { choosing.Set(true) })
		}))
	})
}

// pref is a line of a setting with its switch at the right.
func pref(label func() string, control func() ui.Element) {
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.RowHeight), s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true)).Children(func() {
		text(label, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.MinWidth(0), s.SingleLine(true)).AccessHidden(true)
		control().Style(s.NoShrink(true))
		rowLine(0)
	})
}

// skins lists a card per skin of the core's catalogue; a tap chooses it.
func skins(e Env, game bool) {
	chosen := func() string {
		if id := e.Settings.Get().Skin; id != "" {
			return id
		}
		return settings.DefaultSkin
	}
	ui.Column().Style(s.Gap(theme.Space8), s.PaddingY(theme.Space16)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(theme.Space12)).Children(func() {
			text(locales.BoardSkin, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true))
			text(func() string {
				k := settings.Skin{ID: chosen(), Name: chosen()}
				for _, c := range e.Settings.Get().Skins {
					if c.ID == k.ID {
						k = c
					}
				}
				title, _ := skinText(k)
				return locales.SkinNow(title())
			}, theme.Text14, theme.InkMuted).Style(s.MinWidth(0), s.SingleLine(true))
		})
		ui.For(func() []settings.Skin { return e.Settings.Get().Skins }, func(k settings.Skin) string { return k.ID }, func(k settings.Skin) {
			title, note := skinText(k)
			on := func() bool { return chosen() == k.ID }
			component.ChoiceCard(component.Choice{
				Picture: func() { skinPreview(skin.Of(k.ID), func() bool { return e.Settings.Get().Coordinates }) },
				Title:   title, Text: note, Selected: on, Still: game,
				Note: func() string {
					if on() {
						return locales.SkinInUse()
					}
					return locales.SkinUse()
				},
			}, func() { e.Core.SetSkin(k.ID) })
		})
	})
	ui.Box().Style(s.Width(s.Fill), s.Height(theme.RowLine), s.Background(theme.Line), s.NoShrink(true))
}

// startBoard is the board at the start of a game of xiangqi, for the previews.
var startBoard = func() board.Snapshot {
	g, err := rules.NewGame(rules.StartFEN, rules.Options{})
	if err != nil {
		panic(err) // the standard start
	}
	return board.NewXiangqi(rules.StartFEN, g, false, false).Snapshot()
}()

// skinPreview is the top of a board at the start, on its scene, in look.
func skinPreview(look *skin.Skin, coordinates func() bool) {
	// Kept here: what a frame shows is a smaller copy, not the picture itself.
	var picture *ui.Bitmap
	ui.Box().Style(s.Size(s.Px(theme.SkinPreviewWidth), s.Px(theme.SkinPreviewHeight)), s.Radius(theme.RadiusSm), s.Overflow(s.Clip)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, look.Scene.Back, 0)
			// The small picture made for this, not the scene of a game.
			if look.Scene.Preview != nil {
				if picture == nil {
					picture = look.Scene.Preview.Bitmap()
				}
				p.Image(picture, r, ui.Cover)
			}
		}).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(-theme.SkinPreviewRise), s.Height(theme.SkinPreviewBoard)).Children(func() {
			// The board's effects need signals to read, though these never change.
			component.Board(ui.NewSignalFunc(startBoard, nil).Get, ui.NewSignal(look).Get, coordinates, nil, nil, nil, nil)
		})
	})
}

// skinText is the name and the note of a skin. A skin this version has no
// text for shows the core's name.
func skinText(k settings.Skin) (title, note func() string) {
	switch k.ID {
	case settings.SkinPavilion:
		return locales.SkinPavilion, locales.SkinPavilionNote
	case settings.SkinChunxiao:
		return locales.SkinChunxiao, locales.SkinChunxiaoNote
	}
	return func() string { return k.Name }, func() string { return "" }
}

// languages are the choices of the interface language. Following the system
// is not one of them: it is what the app does until one is chosen, and the
// page then shows the language in use (product doc §15.3).
var languages = []string{"zh-Hans", "en", "zh-Hant"}

// languageShown is the one of languages the app shows now, chosen or the
// system's.
func languageShown() string {
	for _, tag := range languages[1:] {
		if strings.HasPrefix(i18n.Locale(), tag) {
			return tag
		}
	}
	return languages[0]
}

// languageName names a language in its own writing.
func languageName(tag string) string {
	switch tag {
	case "en":
		return "English"
	case "zh-Hant":
		return "繁體中文"
	}
	return "简体中文"
}

// languageSheet lists the languages while open; a choice shows at once.
func languageSheet(e Env, open *ui.Signal[bool]) {
	component.Sheet(open, locales.Language, func() {
		ui.Column().Role(ui.RoleRadioGroup).Label(locales.Language).Children(func() {
			for _, tag := range languages {
				component.ListRow(component.Row{
					Label:   func() string { return languageName(tag) },
					Checked: func() bool { return languageShown() == tag },
				}, func() {
					open.Set(false)
					e.SetLanguage(tag)
				})
			}
		})
	})
}
