package page

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// homeLayout is where the parts of the home page are in a window w wide and h
// high between the system's bars (visual spec 「P04 首页专用尺寸」).
type homeLayout struct {
	h, side, width         float32
	top, account, eyebrow  float32 // over the account, its height, over 对 弈
	gap                    float32 // under 对 弈 and under the study's card
	card, under            float32 // a ticket and the space under it
	cut                    float32 // a ticket's part above its dashed line
	study, row, bottom     float32
	avatar, piece, icon    float32 // diameters, and the side of a row's icon
	name, title, heading   float32 // sizes of the letters
	weight                 int     // of the name and the rows
	end                    float32 // where the rows end and the rest begins
	hills                  hillsLook
	artWidth, textX, cardX float32 // of the study's drawing, its text, a ticket's title
}

// homeLeast is the least height the page is laid out for; a lower one scrolls.
const homeLeast = 548

func homeLayoutOf(w, h float32) homeLayout {
	h = max(h, homeLeast)
	// size takes a part's height at the heights of the spec's table, and
	// between two of them what lies between.
	size := func(at548, at627, at779, at937 float32) float32 {
		at := func(from, to, a, b float32) float32 { return a + (b-a)*clamp((h-from)/(to-from), 0, 1) }
		switch {
		case h < 627:
			return at(548, 627, at548, at627)
		case h < 779:
			return at(627, 779, at627, at779)
		}
		return at(779, 937, at779, at937)
	}
	t, grown := clamp((w-320)/40, 0, 1), clamp((w-320)/70, 0, 1)
	side := max((w-theme.HomeColumn)/2, min(24, 0.05*w-2*(1-t)))
	l := homeLayout{
		h: h, side: side, width: w - 2*side,
		top: size(6, 6, 10, 16), account: size(42, 48, 48, 48), eyebrow: size(6, 6, 14, 22), gap: size(4, 4, 8, 12),
		card: size(86, 104, 128, 152), under: size(8, 10, 14, 20), study: size(76, 88, 112, 136), row: size(46, 48, 56, 64), bottom: size(10, 16, 20, 24),
		icon: 18 + 4*grown, name: 14 + 2*t, title: 16 + 2*t, heading: 17 + 3*t, weight: int(math.Round(float64(500 + 100*t))),
	}
	l.avatar = min(40+6*grown, l.account-2)
	l.piece = 2 * min(22+3*t, (l.card-28)*0.36)
	l.cut = l.card - min(38, 30+(l.card-104)/4)
	l.cardX = min(theme.HomeTicketText, l.width*0.32)
	l.artWidth = min(l.width-theme.HomeStudyText, (l.study-2)*theme.HomeStudyArtWidth/theme.HomeStudyArtHeight)
	l.textX = l.width * 0.055
	end := l.top + l.account + l.eyebrow + homeEyebrow + 2*l.gap + 2*(l.card+l.under) + l.study + 3*l.row
	l.end = end
	hh := min(theme.HomeHillsHeight, h-end-theme.HomeHillsGap)
	l.hills = hillsLook{w: min(w, theme.HillsWidth), h: hh, ink: 1, birds: hh >= theme.HillsBirdsMin}
	return l
}

// The heights that stay: 对 弈, and the proverb with the line under it.
const (
	homeEyebrow = 18
	homeProverb = 41
)

// Home is the home page (P04): the account and the six entries, all in the
// window from 320×548 up.
func Home(e Env) {
	menu := ui.NewSignal(false)
	savedLogin := ui.NewSignal(false)
	savedLoginSheet(savedLogin, nil, func() { e.LogIn(func() { e.Open(core.PageSavedGames, "") }) })
	ui.Effect(func() {
		if e.me().ID != "" {
			e.Core.CountSavedGames()
		}
	})

	size := pageRoom()
	l := ui.NewMemo(func() homeLayout { v := size(); return homeLayoutOf(v.Width, v.Height) }).Get
	high := func(of func(homeLayout) float32) s.Attr {
		return s.Of(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(of(l())) }))
	}
	name := s.Of(s.SingleLine(true), s.Dynamic(func() s.Attr { return s.Of(s.FontSize(l().name), s.FontWeight(l().weight)) }))

	hills(func(_, _ float32) hillsLook { return l().hills })
	scroll(func() {
		ui.Column().Style(high(func(l homeLayout) float32 { return l.h })).Children(func() {
			ui.Column().Style(s.Grow(1), s.Dynamic(func() s.Attr { return s.Of(s.PaddingTop(l().top), s.PaddingX(l().side), s.PaddingBottom(l().bottom)) })).Children(func() {
				ui.Row().Style(high(func(l homeLayout) float32 { return l.account }), s.Align(s.Center), s.Gap(theme.HomeAvatarGap)).Children(func() {
					// The account's zone: the avatar, the name and the ranks take one press
					// and show one hand, and the avatar alone answers the mouse.
					var face ui.Element
					component.Key(func() { menu.Set(true) }).Label(locales.Account).Description(func() string { return accountSays(e) }).Style(s.MinWidth(0), s.MarginLeft(1), s.Align(s.Center), s.Gap(theme.HomeAvatarGap),
						s.Dynamic(func() s.Attr {
							if e.signedIn() {
								return s.Of(s.Grow(1), s.Basis(0))
							}
							return s.Shrink(1) // 登录 / 注册 stands beside the name
						})).Children(func() {
						face = component.AvatarFace(func() {
							ui.Box().Style(s.Padding(theme.HomeAvatarRim-theme.AccountFrameBorder), s.Radius(theme.RadiusFull), s.BorderWidth(theme.AccountFrameBorder),
								s.BorderColor(theme.WoodLine), s.Background(theme.BoardWoodDark)).Children(func() {
								component.AvatarSized(func() float32 { return l().avatar - 2*theme.HomeAvatarRim }, func() *string { return e.me().Avatar })
							})
						}).Style(s.NoShrink(true))
						ui.Show(e.signedIn, func() {
							ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Basis(0)).Children(func() {
								text(func() string { return e.me().Name }, theme.Text16, theme.Ink).Style(name)
								ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space4)).Children(func() {
									rank(e, "象", theme.SealRed, "xiangqi", func(r protocol.Ratings) protocol.Strength { return r.Xiangqi })
									ui.Box().Style(s.Width(theme.Space8))
									rank(e, "揭", theme.Ink, "jieqi", func(r protocol.Ratings) protocol.Strength { return r.Jieqi })
								})
							})
						}, func() {
							text(func() string { return e.me().Name }, theme.Text16, theme.Ink).Style(name, s.Shrink(1), s.MinWidth(0))
						})
					})
					accountMenu(e, face, menu)
					ui.Show(func() bool { return !e.signedIn() }, func() {
						// A key of its own, outside the zone, as far from the name as it was.
						component.Key(func() { e.Open(core.PageLogin, "") }).Label(locales.LogInOrSignUp).Style(s.NoShrink(true), s.MarginLeft(theme.HomeLogInGap-theme.HomeAvatarGap), s.Height(theme.HomeKey), s.Align(s.Center)).Children(func() {
							ui.Row().Style(component.Dip(), s.Height(theme.HomeLogInKey), s.PaddingX(theme.Space8), s.Align(s.Center), s.Radius(theme.RadiusSm), s.Background(theme.Paper),
								s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder), component.FaceLit(theme.Paper, theme.LitSecondary)).Children(func() {
								text(locales.LogInOrSignUp, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
							})
						})
						ui.Box().Style(s.Grow(1), s.MarginLeft(-theme.HomeAvatarGap)) // the room left, without a gap of its own
					})
					// The second way into the account menu, which the avatar alone does not show.
					component.Key(func() { menu.Set(true) }).Label(locales.AccountMenu).Style(s.Size(s.Px(theme.HomeKey), s.Px(theme.HomeKey)), s.NoShrink(true),
						s.MarginRight((theme.HomeKeyDisc-theme.HomeKey)/2), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Row().Style(component.Dip(), s.Size(s.Px(theme.HomeKeyDisc), s.Px(theme.HomeKeyDisc)), s.Radius(theme.RadiusFull), s.Background(theme.Paper),
							s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							component.IconWash(theme.HomeKeyDisc)
							ui.Icon(slidersIcon).Style(s.Size(s.Px(22), s.Px(22)), s.TextColor(theme.Ink))
						})
					})
				})

				section(locales.HomePlay).Style(s.Height(homeEyebrow), s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Of(s.MarginTop(l().eyebrow), s.MarginBottom(l().gap)) }))
				// The pieces of the game page, in the default skin: the home page has no skin.
				king := board.Cell{Piece: rules.Piece{Color: rules.Red, Kind: rules.King}}
				homeTicket(e, l, locales.PageXiangqi, locales.HomeXiangqiNote, king, locales.HomeComputerReady, locales.HomeComputerOnly, "xiangqi", func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }, func() { e.Open(core.PageXiangqi, "") })
				homeTicket(e, l, locales.PageJieqi, locales.HomeJieqiNote, board.Cell{Piece: rules.Piece{Color: rules.Black}, Dark: true}, locales.HomeJieqiLogIn, locales.ServerDown, "jieqi", func(r protocol.Ratings) protocol.Strength { return r.Jieqi }, func() { e.Open(core.PageJieqi, "") })
				homeStudy(e, l)

				entry := func(icon *ui.SVG, title, note func() string, onClick func()) {
					component.Key(onClick).Label(title).Style(high(func(l homeLayout) float32 { return l.row }), s.Align(s.Stretch), s.BorderWidth(0, 0, 1), s.BorderColor(theme.Line)).Children(func() {
						component.RowWash(false)
						ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(theme.HomeRowGap)).Children(func() {
							ui.Row().Style(s.Width(theme.HomeRowIcon), s.NoShrink(true), s.Justify(s.Center)).Children(func() {
								ui.Icon(icon).Style(s.TextColor(theme.Ink), s.Dynamic(func() s.Attr { return s.Size(s.Px(l().icon), s.Px(l().icon)) }))
							})
							text(title, theme.Text16, theme.Ink).Style(name, s.Grow(1), s.MinWidth(0))
							text(note, theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
							ui.Icon(nextIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.HomeArrow), s.Px(theme.HomeArrow)), s.TextColor(theme.Ink), component.NextShift())
						})
					})
				}
				entry(peopleIcon, locales.PageFriend, locales.HomeFriendNote, func() { e.Open(core.PageFriend, "") })
				entry(historyIcon, locales.HomeRecords, locales.HomeRecordsNote, func() { openRecords(e) })
				entry(bookIcon, locales.HomeSavedGames, e.orDown(func() string {
					if !e.signedIn() {
						return locales.HomeSavedLogIn()
					}
					if r := e.Record.Get(); r.Listed && !r.More {
						return locales.HomeSavedCount(len(r.Saved))
					}
					return "" // not known
				}), e.online(savedLogin, func() { e.Open(core.PageSavedGames, "") }))

				ui.Box().Style(s.Grow(1))
				// A saying of two lines, in English on a narrow window, takes from the space over it.
				ui.Column().Style(s.MinHeight(homeProverb), s.NoShrink(true)).Children(func() {
					proverbLine(locales.Proverb).Style(s.FixedLineHeight(20), s.MarginY(2), s.Dynamic(func() s.Attr { return s.FontSize(l().name) }))
				})
			})
		})
	})
}

// homeTicket is the entry of xiangqi or jieqi, with the player's rank and
// rating on its stub: without an account local in their place, and while the
// server cannot be reached down.
func homeTicket(e Env, l func() homeLayout, title, note func() string, mark board.Cell, local, down func() string, game string, of func(protocol.Ratings) protocol.Strength, onClick func()) {
	component.Key(onClick).Label(title).Style(s.NoShrink(true), s.Align(s.Stretch), s.Dynamic(func() s.Attr { return s.Of(s.Height(l().card), s.MarginBottom(l().under)) })).Children(func() {
		ticketCard(func() float32 { return l().cut - theme.TicketBorder }).Children(func() {
			ui.Row().Style(s.Dynamic(func() s.Attr { return s.Height(l().cut - theme.TicketBorder) }), s.PaddingRight(theme.HomeArrowEnd), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.NoShrink(true), s.Justify(s.Center), s.PaddingLeft(4), s.PaddingBottom(4), s.Dynamic(func() s.Attr { return s.Width(l().cardX) })).Children(func() {
					component.Piece(0, skin.Of(""), mark).Style(s.Dynamic(func() s.Attr { return s.Size(s.Px(l().piece), s.Px(l().piece)) }))
				})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					text(title, theme.Title18, theme.Ink).Style(s.LetterSpacing(1), s.Dynamic(func() s.Attr { return s.FontSize(l().title) }))
					text(note, theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
				})
				ui.Icon(nextIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.HomeArrow), s.Px(theme.HomeArrow)), s.TextColor(theme.Ink))
			})
			ui.Row().Style(s.Grow(1), s.PaddingX(theme.HomeStubInset), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				text(func() string {
					switch {
					case e.Link.Get().Down:
						return down()
					case !e.signedIn():
						return local()
					}
					return locales.RatingNow()
				}, theme.Text12, theme.InkMuted)
				text(func() string {
					if !e.signedIn() || e.Link.Get().Down {
						return ""
					}
					r := of(e.me().Ratings)
					switch {
					case r.Score == nil:
						return locales.Unrated()
					case r.Level == nil:
						return locales.RatingScore(*r.Score)
					}
					return rankName(game, *r.Level) + " · " + locales.RatingScore(*r.Score)
				}, theme.Text12, theme.Ink).Style(s.SingleLine(true))
			})
		})
	})
}

// homeStudy is the card of 模拟棋局 (弈路图解), which says how far the draft of
// this account is. It needs an account (product doc §4.5).
func homeStudy(e Env, l func() homeLayout) {
	login := ui.NewSignal(false)
	open := func() {
		e.Core.OpenStudy()
		e.Open(core.PageGame, EditorArg)
	}
	loginSheet(login, nil, locales.LoginStudyTitle, locales.LoginStudyText, func() { e.LogIn(open) })
	// draft is none without an account, whatever the core still has of the last one.
	draft := func() local.DraftSnapshot {
		if !e.signedIn() {
			return local.DraftSnapshot{}
		}
		return e.Draft.Get()
	}
	note := func() string {
		switch d := draft(); {
		case !d.Kept:
			return locales.HomeStudyNone()
		case d.Playing:
			return locales.HomeStudyPlayed(d.Total, sideName(d.Turn))
		default:
			return locales.HomeStudySetUp(sideName(d.Turn))
		}
	}
	action := func() string {
		switch d := draft(); {
		case !d.Kept:
			return locales.HomeStudyStart()
		case d.Playing:
			return locales.HomeStudyPlayOn()
		default:
			return locales.HomeStudySetOn()
		}
	}
	// part is a line of the text, its middle at the share of the card's height
	// from the card's own.
	part := func(high, share, down float32) s.Attr {
		return at(func() ui.Rect {
			l := l()
			return ui.Rect{X: l.textX, Y: l.study*(0.5+share) + down - high/2, W: l.width - l.artWidth - l.textX, H: high}
		})
	}
	component.Key(func() {
		if e.Account.Peek().Me == nil {
			login.Set(true)
			return
		}
		open()
	}).Label(func() string { return locales.HomeEditor() + " · " + action() }).Style(s.NoShrink(true), s.Align(s.Stretch), s.Dynamic(func() s.Attr { return s.Of(s.Height(l().study), s.MarginBottom(l().gap)) })).Children(func() {
		ui.Box().AccessHidden(true).Style(component.Dip(), s.Grow(1), s.Radius(theme.HomeStudyRadius), ui.GradientFill(ui.LinearGradient{Angle: 90, From: theme.HomeStudy, To: theme.HomeStudyEnd, Start: theme.HomeStudyFlat, End: 1}), s.BorderWidth(1), s.BorderColor(theme.HomeStudyBorder),
			s.Shadow(s.BoxShadow{Y: theme.HomeStudyRise, Color: theme.HomeStudyEdge}),
			component.CardLift(s.BoxShadow{Y: theme.HomeStudyRise, Color: theme.HomeStudyEdge})).Children(func() {
			component.CardEdge(1, theme.HomeStudyRadius, nil)
			art := func() ui.Rect {
				l := l()
				return ui.Rect{X: l.width - l.artWidth - 2, W: l.artWidth, H: l.study - 2}
			}
			ui.Box().Style(at(art)).Draw(drawStudyArt)
			for _, m := range studyMen {
				component.Piece(0, skin.Of(""), board.Cell{Piece: rules.Piece{Color: m.color, Kind: m.kind}}).Style(at(func() ui.Rect {
					a := art()
					k := a.W / theme.HomeStudyArtWidth
					return ui.Rect{X: a.X + (m.x-m.r)*k, Y: a.Y + (a.H-theme.HomeStudyArtHeight*k)/2 + (m.y-m.r)*k, W: 2 * m.r * k, H: 2 * m.r * k}
				}))
			}
			text(locales.HomeEditor, theme.Title18, theme.Ink).Style(part(theme.Title18.LineHeight, -0.21, -6), s.LetterSpacing(1), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.FontSize(l().heading) }))
			text(note, theme.Text12, theme.InkMuted).Style(part(theme.Text12.LineHeight, 0, 1), s.SingleLine(true))
			ui.Row().Style(part(theme.Text12.LineHeight, 0.31, -4), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				text(action, theme.Text12, theme.HomeStudyAction).Style(s.FontSize(theme.HomeStudyActionSize), s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Box().Style(s.NoShrink(true), s.Size(s.Px(theme.HomeStudyGo), s.Px(10))).Draw(func(p *ui.Painter, r ui.Rect) {
					x, y := r.X+r.W, r.Y+r.H/2
					p.StrokePath((&ui.Path{}).MoveTo(r.X, y).LineTo(x, y).MoveTo(x-5, y-5).LineTo(x, y).LineTo(x-5, y+5), theme.HomeStudyGoWidth, theme.GoldText)
				})
			})
		})
	})
}

// studyMen are the pieces of the card's drawing: middle and radius in its box.
var studyMen = [...]struct {
	color   rules.Color
	kind    rules.Kind
	x, y, r float32
}{
	{rules.Black, rules.King, 75, 41, 15.7},
	{rules.Red, rules.Rook, 42, 74, 18.3},
	{rules.Red, rules.Knight, 141, 41, 16.2},
}

// drawStudyArt draws what lies under the men: a corner of a celadon board, whose
// lines stay inside a rounded box, and the way of the rook. The draft's drawing
// begins at 4 of its own height; here everything is 4 higher.
func drawStudyArt(p *ui.Painter, r ui.Rect) {
	k := r.W / theme.HomeStudyArtWidth
	top := (r.H - theme.HomeStudyArtHeight*k) / 2
	p.Transform(ui.Matrix{A: k, D: k, X: r.X, Y: r.Y + top}, func() {
		p.Clip(ui.Rect{X: 6, Y: 2, W: 165, H: 108}, 12, func() {
			p.FillPath(studyWash, theme.HomeStudyWash.Alpha(theme.HomeStudyWashShare))
			line := theme.HomeStudyGrid.Alpha(theme.HomeStudyLineShare)
			for x := float32(9); x <= 141; x += 33 {
				p.Line(x, 0, x, theme.HomeStudyArtHeight, 1, line)
			}
			for y := float32(8); y <= 107; y += 33 {
				p.Line(9, y, 172, y, 1, line)
			}
			// Straight lines are lines and polylines: a path takes a mask each (docs/mygo-usage.md §7).
			p.StrokePolyline(studyPalace, 1, theme.HomeStudyGrid.Alpha(theme.HomeStudyCrossShare))
			p.StrokePolyline(studyMark, 1, theme.HomeStudyMark)
		})
		p.StrokePath(studyWay, 2, theme.HomeStudyArrow) // dashed
		p.StrokePolyline(studyHead, 2, theme.HomeStudyArrow)
		p.StrokePath(studyGoal, 1, theme.HomeStudyTarget)
	})
}

var nan = float32(math.NaN())

var (
	studyWash   = drawing("M5 0H172V112H5Q52 56 5 0Z")
	studyPalace = [][2]float32{{75, 8}, {141, 74}, {nan, nan}, {141, 8}, {75, 74}} // p.Line draws no slanted line
	// The four corners of the cannon's mark around (108, 41), a NaN between them.
	studyMark = [][2]float32{{103, 36}, {97, 36}, {97, 30}, {nan, nan}, {113, 36}, {119, 36}, {119, 30}, {nan, nan},
		{103, 46}, {97, 46}, {97, 52}, {nan, nan}, {113, 46}, {119, 46}, {119, 52}}
	studyWay  = drawing("M62 74H108").Dash(0, 5, 3)
	studyHead = [][2]float32{{101, 68}, {108, 74}, {101, 80}}
	studyGoal = (&ui.Path{}).Circle(108, 74, 10)
)

// proverb is the saying at the foot of a page, pushed to the bottom.
func proverb(saying func() string) {
	ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space16))
	proverbLine(saying)
}

// proverbLine is the saying between two rules, over a small line that says
// what it is. It returns the saying's text.
func proverbLine(saying func() string) (words ui.Element) {
	// A saying too long for one line takes the rules' room before it takes a line more.
	rule := func() {
		ui.Box().Style(s.Grow(1), s.Basis(0), s.MaxWidth(theme.ProverbRule), s.Height(theme.RuleWidth), s.Background(theme.BtnSecondaryBorder))
	}
	ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space16)).Children(func() {
		rule()
		words = text(saying, theme.Kai16, theme.Ink).Style(s.MinWidth(0), s.LetterSpacing(theme.ProverbTracking), s.TextAlign(s.Center))
		rule()
	})
	text(locales.ProverbLabel, theme.Text10, theme.InkMuted).Style(s.AlignSelf(s.Center), s.FontWeight(s.Regular))
	return words
}

// section is a section's title after a short rule.
func section(label func() string) ui.Element {
	return ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		ui.Box().Style(s.Size(s.Px(theme.SectionRule), s.Px(theme.RuleWidth)), s.Background(theme.InkMuted))
		text(label, theme.Text12, theme.InkMuted).Style(s.LetterSpacing(4))
	})
}

// seal is a game's seal (象, 揭) as side wide, with its character in textStyle
// at size.
func seal(side float32, mark string, c s.Color, textStyle theme.TextStyle, size float32) ui.Element {
	return ui.Box().Style(s.Size(s.Px(side), s.Px(side)), s.NoShrink(true), s.Rotate(theme.SealTilt), s.Align(s.Center), s.Justify(s.Center)).Draw(func(p *ui.Painter, r ui.Rect) {
		// the outline of the draft's small seal, on its 20-unit square: sides a little uneven
		pts := [...][2]float32{{2, 1.7}, {10, 1.1}, {15.6, 1.5}, {18.5, 4.6}, {18.8, 10}, {18.1, 18.4}, {10, 18.9}, {1.6, 18.2}, {1.2, 10}}
		path := &ui.Path{}
		for i, pt := range pts {
			x, y := r.X+pt[0]*r.W/20, r.Y+pt[1]*r.H/20
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.FillPath(path.Close(), c)
	}).Children(func() {
		text(mark, textStyle, theme.BtnText).Style(s.FontSize(size), s.LineHeight(size+1), s.FontWeight(s.Bold))
	})
}

// rank is a game's small seal and the account's rank in it, 未定级 before one
// (visual spec: 首页账户区 shows no badge).
func rank(e Env, mark string, c s.Color, game string, of func(protocol.Ratings) protocol.Strength) {
	seal(16, mark, c, theme.Kai12, 11)
	text(func() string { return rankOf(e, game, of) }, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
}

// rankOf is the name of the account's rank in a game, 未定级 before one.
func rankOf(e Env, game string, of func(protocol.Ratings) protocol.Strength) string {
	if l := of(e.me().Ratings).Level; l != nil {
		return rankName(game, *l)
	}
	return locales.Unrated()
}

// accountSays is what assistive technology reads of the account's zone, whose
// texts are inside one key: the name and the rank in each game, or that the
// user has no account.
func accountSays(e Env) string {
	if !e.signedIn() {
		return locales.AccountLocal(e.me().Name)
	}
	return locales.AccountRanks(e.me().Name,
		rankOf(e, "xiangqi", func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }),
		rankOf(e, "jieqi", func(r protocol.Ratings) protocol.Strength { return r.Jieqi }))
}

// accountAvatar is the account's avatar on the home page and in its menu.
func accountAvatar(e Env) ui.Element {
	return framedAvatar(theme.AccountAvatar, theme.AccountFrame, func() *string { return e.me().Avatar })
}

// framedAvatar is an avatar in its wooden ring, frame wide inside the border.
func framedAvatar(diameter, frame float32, avatar func() *string) ui.Element {
	return ui.Box().Style(s.Padding(frame), s.NoShrink(true), s.Radius(theme.RadiusFull), s.BorderWidth(theme.AccountFrameBorder), s.BorderColor(theme.WoodLine), s.Background(theme.BoardWoodDark)).Children(func() {
		component.Avatar(diameter, avatar)
	})
}

// ticket is an entry ticket (入口票据卡, visual spec 3.2): mark, the title and
// a note above the dashed line, and two texts on the stub below it.
func ticket(title, note func() string, mark func(), stubLeft, stubRight func() string, onClick func()) {
	component.Key(onClick).Label(title).Style(s.MarginBottom(theme.Space12)).Children(func() {
		ticketCard(func() float32 { return theme.TicketTop }).Children(func() {
			ui.Row().Style(s.Height(theme.TicketTop), s.PaddingLeft(theme.Space24), s.PaddingRight(theme.Space16), s.Align(s.Center), s.Gap(theme.Space24)).Children(func() {
				mark()
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(theme.Space4)).Children(func() {
					text(title, theme.Title18, theme.Ink)
					text(note, theme.Text12, theme.InkMuted)
				})
				ui.Icon(nextIcon).Style(s.Size(s.Px(16), s.Px(16)), s.TextColor(theme.Ink))
			})
			ui.Row().Style(s.Height(theme.TicketStub), s.PaddingX(theme.Space20), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				text(stubLeft, theme.Text12, theme.InkMuted)
				text(stubRight, theme.Text12, theme.Ink)
			})
		})
	})
}

// ticketCard is the face of a ticket, its stub top below the inside of its border.
func ticketCard(top func() float32) ui.Element {
	return ui.Column().Style(component.Dip(), s.Grow(1), s.Radius(theme.RadiusMd), s.BorderWidth(theme.TicketBorder), s.BorderColor(theme.LineCard),
		s.Background(theme.Paper), s.Shadow(theme.ShadowCard), component.CardLift(theme.ShadowCard)).Draw(func(p *ui.Painter, r ui.Rect) { notches(top())(p, r) }).Children(func() {
		// Under the mouse the notches take the card's gold edge too.
		component.CardEdge(theme.TicketBorder, theme.RadiusMd, func(p *ui.Painter, r ui.Rect) { cuts(p, r, top(), theme.HoverEdge, theme.HoverCardEdge) })
	})
}

// notches draws the dashed line at the top of a ticket's stub, top below the
// inside of its border, and cuts its ends.
func notches(top float32) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		y := r.Y + theme.TicketBorder + top // the top of the stub
		p.StrokePath((&ui.Path{}).MoveTo(r.X+theme.TicketInset, y).LineTo(r.X+r.W-theme.TicketInset, y).Dash(0, theme.TicketDash, theme.TicketDash), theme.RuleWidth, theme.BtnSecondaryBorder)
		cuts(p, r, top, theme.LineCard, theme.TicketBorder)
	}
}

// cuts cuts the ends of a ticket's stub, with an edge of colour c, width wide.
func cuts(p *ui.Painter, r ui.Rect, top float32, c s.Color, width float32) {
	const n = theme.TicketNotch
	y := r.Y + theme.TicketBorder + top
	p.Clip(r, theme.RadiusMd, func() {
		for _, x := range []float32{r.X, r.X + r.W} {
			cut := ui.Rect{X: x - n, Y: y - n, W: 2 * n, H: 2 * n}
			p.Fill(cut, theme.Page, n)
			p.Border(cut, c, width, n)
		}
	})
}

var rowLook = s.Of(s.Height(52), s.Align(s.Center), s.BorderWidth(0, 0, 1), s.BorderColor(theme.Line))

// row is an entry in the list below the cards.
func row(icon *ui.SVG, title, note func() string, onClick func()) {
	component.Key(onClick).Label(title).Style(rowLook).Children(func() {
		component.RowWash(false)
		ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			rowTitle(icon, title)
			text(note, theme.Text12, theme.InkMuted)
			ui.Icon(nextIcon).Style(s.Size(s.Px(16), s.Px(16)), s.TextColor(theme.Ink), component.NextShift())
		})
	})
}

func rowTitle(icon *ui.SVG, title func() string) {
	ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(theme.Space12), s.PaddingLeft(theme.Space4)).Children(func() {
		ui.Icon(icon).Style(s.Size(s.Px(22), s.Px(22)), s.TextColor(theme.Ink))
		text(title, theme.Text16, theme.Ink).Style(s.SingleLine(true))
	})
}

var (
	nextIcon    = icon("M8 5l6 6-6 6")
	peopleIcon  = icon("M3 19q0-6 6-6t6 6m-2-14a3 3 0 1 1-6 0a3 3 0 0 1 6 0m2 6q5 0 5 5")
	historyIcon = icon("M3 9a8.5 8.5 0 1 1 1 7M3 4v5h5M11 6v6l4 2")
	slidersIcon = icon("M2 7h7m4 0h7M2 16h3m4 0h11M8.8 7a2.2 2.2 0 1 0 4.4 0a2.2 2.2 0 1 0-4.4 0M4.8 16a2.2 2.2 0 1 0 4.4 0a2.2 2.2 0 1 0-4.4 0")
	bookIcon    = icon("M3 3h7q2 0 2 2 0-2 2-2h5v15h-5q-2 0-2 2 0-2-2-2H3zM12 5v14")
)
