package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// ModeKind is a way to play that a card opens. It chooses the card's picture
// and the colour of its third line; what the card says and where it goes are
// the page's, which knows the game.
type ModeKind int

const (
	ModeRated    ModeKind = iota // 山亭
	ModeFree                     // 竹溪
	ModeComputer                 // 棋盘与棋子
)

// The pictures are parsed once; MyGo keeps each one's pixels by the size it
// is drawn at, so a frame draws a picture it already has.
var modeLooks = [...]struct {
	art       *ui.SVG
	ink, wash s.Color
}{
	ModeRated:    {ui.MustParseSVG(assets.ModePavilion), theme.HubModeRatingText, theme.HubModeRatingWash},
	ModeFree:     {ui.MustParseSVG(assets.ModeBamboo), theme.HubModeFreeText, theme.HubModeFreeWash},
	ModeComputer: {ui.MustParseSVG(assets.ModeBoard), theme.HubModeBotText, theme.HubModeBotWash},
}

// Mode is what a card says: its title, what the way to play is, and a line
// about the account (its rank, its record) or what there is to choose.
type Mode struct {
	Kind                 ModeKind
	Title, Note, Summary func() string
	// Short, when not nil, is said in Summary's place where Summary would
	// run into the picture's subject: a rank's short name, a range for a list.
	Short func() string
	// Tail, when not nil, follows on the same line and is never cut: a score.
	Tail func() string
}

// ModeCard is a card that opens a way to play (对战模式卡 D): three lines at
// the left, the kind's ink picture at the right running out into the paper,
// and an arrow. The whole card is one key, named by its three lines. title
// and small are the sizes of the title and of the two lines under it, which
// follow the page and not the card; its height is the caller's.
//
// The picture gives way to the words: where a line is longer than the
// design's, as in Latin letters, the picture starts further right, so that no
// line lies on more than the faint start of it.
func ModeCard(m Mode, title, small func() float32, onClick func()) ui.Element {
	look := modeLooks[m.Kind]
	label := func() string {
		last := m.Summary()
		if m.Tail != nil && m.Tail() != "" {
			last += " " + m.Tail()
		}
		return locales.LabelPair(locales.LabelPair(m.Title(), m.Note()), last)
	}
	return Key(onClick).Label(label).Style(s.NoShrink(true), s.Align(s.Stretch)).Children(func() {
		face := ui.Box().AccessHidden(true)
		face.Style(Dip(), s.Grow(1), s.Radius(theme.ModeRadius), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.HubModeBorder),
			ui.GradientFill(ui.LinearGradient{Angle: 90, From: theme.HubModeBg, To: look.wash, Start: theme.ModeFlat, End: 1}), CardLift()).Children(func() {
			CardEdge(theme.RuleWidth, theme.ModeRadius, nil)
			inside := func() float32 { return face.Size().Get().Width - 2*theme.RuleWidth }
			// letters is a line's type; place puts a line on its base line,
			// down under the card's middle, the foot of its box foot sizes
			// under that, and keeps it clear of the arrow.
			letters := func(c s.Color, size func() float32, weight s.Weight, family theme.Family) s.Attr {
				return s.Of(s.SingleLine(true), s.TextColor(c), Font(family), s.FontWeight(weight), s.Dynamic(func() s.Attr {
					return s.Of(s.FontSize(size()), s.FixedLineHeight(size()*theme.ModeLine))
				}))
			}
			place := func(el ui.Element, down float32, size func() float32, foot float32) func() float32 {
				el.Style(s.Position(s.Absolute), s.ZIndex(1), s.Dynamic(func() s.Attr {
					v := face.Size().Get()
					return s.Of(s.Left(v.Width*theme.ModeText), s.MaxWidth(max(0, v.Width*(1-theme.ModeText)-theme.ModeTextEnd)), s.Bottom(v.Height/2-down-size()*foot))
				}))
				return func() float32 { return el.Size().Get().Width }
			}
			wide := [...]func() float32{
				place(ui.Text(m.Title).Style(letters(theme.Ink, title, s.Semibold, theme.FamilySong)), -theme.ModeTitleUp, title, theme.ModeSongFoot),
				place(ui.Text(m.Note).Style(letters(theme.InkMuted, small, s.Regular, theme.FamilyHei)), theme.ModeNoteDown, small, theme.ModeHeiFoot),
				nil,
			}
			last := letters(look.ink, small, s.Medium, theme.FamilyHei)
			// A card with a Short form has Summary as long as it is, not shown,
			// to measure it: it is Short's turn where this and the tail end
			// past where the picture is at full strength. A card without one
			// says Summary, and has nothing to measure.
			var tail func() float32
			words := m.Summary
			if m.Short != nil {
				whole := ui.Text(m.Summary).Style(last, s.Position(s.Absolute), s.Opacity(0)).Size()
				words = ui.NewMemo(func() string {
					room := inside()*(1-theme.ModeArt*(1-theme.ModeArtFade)) - face.Size().Get().Width*theme.ModeText
					if tail != nil {
						room -= tail() + small()*theme.ModeTailGap
					}
					if whole.Get().Width > room {
						return m.Short()
					}
					return m.Summary()
				}).Get
			}
			row := ui.Row().Style(s.Dynamic(func() s.Attr { return s.Gap(small() * theme.ModeTailGap) }))
			row.Children(func() {
				ui.Text(words).Style(last, s.Shrink(1), s.MinWidth(0))
				if m.Tail != nil {
					el := ui.Text(m.Tail).Style(last, s.NoShrink(true))
					tail = func() float32 { return el.Size().Get().Width }
				}
			})
			wide[2] = place(row, theme.ModeSumDown, small, theme.ModeHeiFoot)
			// The picture's width: the design's, or what the longest line
			// leaves, which may lie on the first of the picture's fade only.
			art := ui.NewMemo(func() float32 {
				in := inside()
				full := in * theme.ModeArt
				reach := face.Size().Get().Width*theme.ModeText + max(wide[0](), wide[1](), wide[2]())
				return max(in*theme.ModeArtLeast, min(full, in-reach+theme.ModeArtUnder*theme.ModeArtFade*full))
			}).Get
			// The picture covers the box of the design as the draft's does
			// (xMidYMid slice), inside the card's corners, and fades in from
			// the left edge of the box it has.
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(0), s.Dynamic(func() s.Attr { return s.Width(art()) })).
				Mask(ui.Mask{Image: ui.LinearGradient{Angle: 90, From: theme.Ink.Alpha(0), To: theme.Ink, Start: 0, End: theme.ModeArtFade}}).
				Draw(func(p *ui.Painter, r ui.Rect) {
					const in = theme.ModeRadius - theme.RuleWidth
					full := max(r.W, (face.Size().Peek().Width-2*theme.RuleWidth)*theme.ModeArt)
					p.Clip(ui.Rect{X: r.X - in, Y: r.Y, W: r.W + in, H: r.H}, in, func() {
						p.Image(look.art, ui.Rect{X: r.X + r.W - full, Y: r.Y, W: full, H: r.H}, ui.Cover)
					})
				})
			ui.Box().Style(s.Position(s.Absolute), s.Right(theme.ModeArrowRight-theme.ModeArrow), s.Top(s.Percent(50)), s.MarginTop(-theme.ModeArrow),
				s.Size(s.Px(2*theme.ModeArrow), s.Px(2*theme.ModeArrow)), s.Radius(theme.ModeArrow), s.Background(theme.HubModeArrowBg)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					x, y := r.X+r.W/2, r.Y+r.H/2
					p.StrokePolyline([][2]float32{{x - theme.ModeArrowIn, y - theme.ModeArrowHalf}, {x + theme.ModeArrowIn, y}, {x - theme.ModeArrowIn, y + theme.ModeArrowHalf}}, theme.ModeArrowLine, theme.Ink)
				})
		})
	})
}
