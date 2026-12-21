package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The wide window of a skin with a wide look of its own (skin.Wide; the
// visual draft's 青溪石枰 · 横屏): no panel at the left, the board on the
// scene's stone, the chat on a veil.

// wideLook is the skin's wide look, empty in a skin without one.
func wideLook(e Env) skin.Wide {
	if k := e.Skin.Get().Wide; k != nil {
		return *k
	}
	return skin.Wide{}
}

// wideSide is the width of each side column: what the board leaves, at most
// theme.WideSide.
func wideSide() func() s.Attr {
	size := ui.Current().Size()
	return func() s.Attr {
		return s.Width(min(theme.WideSide, (size.Get().Width-theme.WideBoard)/2-2*theme.WideEdge))
	}
}

func wideColumns(e Env, c columns) {
	size := ui.Current().Size()
	look := func() skin.Wide { return wideLook(e) }
	ink := func(of func(skin.Wide) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
	}
	text, sub := ink(func(k skin.Wide) s.Color { return k.Text }), ink(func(k skin.Wide) s.Color { return k.Sub })
	side := wideSide()
	// As in the draft, the whole stone, the captured pieces and the tools on
	// it, fits the board's place: WideBoard wide at most, and the window's
	// height but its edges. The board is its part of the stone.
	width := func() float32 {
		return theme.WideBoardPart * min(theme.WideBoard, (size.Get().Height-2*theme.WideEdge)/theme.WideStone)
	}
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.WideEdge), s.Gap(theme.WideEdge), s.Justify(s.Center), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Padding(theme.Space16, theme.Space16, theme.Space24), s.Gap(theme.Space16), s.Dynamic(side)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true), s.PaddingX(theme.Space4)).Children(func() {
				ui.Text(c.title).Style(component.TextStyle(theme.Kai18), s.FontSize(theme.WideTitle), s.FontWeight(s.Semibold), s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), text)
				if c.setting != nil { // the gear alone, without a key's face
					component.Pressable(c.setting).Label(locales.GameSettings).Style(s.Size(s.Px(theme.ToolHeight), s.Px(theme.ToolHeight)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(gearIcon).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), text)
					})
				}
			})
			c.top()
			status := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(theme.Space8))
			paint(status, look, func(p *ui.Painter, r ui.Rect, k skin.Wide) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				foam := ui.Rect{X: cx - theme.WideFoamX, Y: cy - theme.WideFoamY, W: 2 * theme.WideFoamX, H: 2 * theme.WideFoamY}
				p.FillRadialGradient(foam, ui.RadialGradient{Stops: []ui.GradientStop{{Color: k.Foam}, {Color: k.Foam.Alpha(0), At: 1}}, Radius: theme.WideFoamX}, 0)
				drawEnso(p, cx, cy, theme.WideEnso, k.Enso)
			})
			status.Children(func() {
				if c.round != nil {
					ui.Text(c.round).Style(component.TextStyle(theme.Kai16), s.FontSize(theme.Text14.Size), s.TextAlign(s.Center), sub)
				}
				if c.status != nil {
					ui.Text(c.status).Style(component.TextStyle(theme.Kai18), s.FontSize(theme.WideStatus), s.FontWeight(s.Semibold), s.LetterSpacing(2), s.TextAlign(s.Center), text)
				}
			})
			c.bottom()
		})
		// The board's place is WideBoard wide, as wideSide counts it, and the
		// board stands in its middle: the side columns keep the draft's gap.
		ui.Column().Style(s.NoShrink(true), s.Width(theme.WideBoard), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Column().Style(s.NoShrink(true), s.Gap(theme.Space8), s.Dynamic(func() s.Attr { return s.Width(width()) })).Children(func() {
				// The rows above and below take the same height, and the one
				// above as much more as puts the stone's middle, not the
				// board's, in the window's middle, as the draft's is: the
				// board's coordinates make it longer than its grid below.
				lower := func() float32 {
					w := width()
					g := component.BoardGrid(ui.Rect{W: w, H: w / component.BoardAspect})
					return max(0, 2*(w/component.BoardAspect/2-(g.Y+g.H/2)-theme.WideGridRise*w/theme.WideBoardPhone))
				}
				slot := func(row func(), end bool) {
					at, more := s.Start, func() float32 { return 0 }
					if end {
						at, more = s.End, lower
					}
					ui.Column().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(theme.ToolKey + more()) }), s.Justify(at)).Children(func() {
						if row != nil {
							row()
						}
					})
				}
				slot(c.above, true)
				ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(width() / component.BoardAspect) })).Children(c.board)
				slot(c.below, false)
			})
		})
		ui.Column().Style(s.NoShrink(true), s.Dynamic(side)).Children(func() {
			if c.right != nil {
				c.right()
			}
		})
	})
}

// drawEnso draws the ink ring behind a wide window's status about cx and cy,
// k times the visual draft's size (qInk in v1.0.html).
func drawEnso(p *ui.Painter, cx, cy, k float32, c s.Color) {
	at := func(x, y float32) (float32, float32) { return cx + x*k, cy + y*k }
	stroke := func(start [2]float32, curves ...[6]float32) *ui.Path {
		path := (&ui.Path{}).MoveTo(at(start[0], start[1]))
		for _, v := range curves {
			c1x, c1y := at(v[0], v[1])
			c2x, c2y := at(v[2], v[3])
			x, y := at(v[4], v[5])
			path.CubeTo(c1x, c1y, c2x, c2y, x, y)
		}
		return path.Close()
	}
	p.FillPath(stroke([2]float32{42, -70},
		[6]float32{-25, -115, -106, -44, -80, 30}, [6]float32{-62, 85, 5, 96, 53, 60}, [6]float32{88, 33, 91, -31, 48, -62},
		[6]float32{82, -26, 80, 24, 42, 53}, [6]float32{-3, 85, -61, 53, -68, 14}, [6]float32{-79, -38, -25, -91, 42, -70}), c)
	p.FillPath(stroke([2]float32{-77, 38}, [6]float32{-43, 112, 73, 90, 83, 7}, [6]float32{81, 88, -37, 124, -77, 38}), c)
	p.FillPath(stroke([2]float32{-87, 7}, [6]float32{-88, -65, -21, -98, 25, -83}, [6]float32{-32, -93, -86, -46, -87, 7}), c)
	p.FillPath((&ui.Path{}).Circle(cx+58*k, cy-58*k, 2*k), c)
	p.FillPath((&ui.Path{}).Circle(cx-74*k, cy+52*k, 2.5*k), c)
}

// plateMore is what a wide window's plate shows besides: who the player is
// to the user (你, 好友, 对手, or the computer's level), and, built by badge
// when not nil, the rank's badge. identity, when not nil, is what a card
// shows in place of the rank: in a friend game who the player is and the
// side (好友 · 黑方), "" in other games.
type plateMore struct {
	who      func() string
	badge    func()
	identity func() string
}

// widePlate is a player's plate in a wide window: the avatar, the name with
// who the player is, the side's tag, and under a rule the move's time, large,
// with the game's time at the right. small is the plate of a window not wide
// enough for three columns: smaller, without who the player is, and the
// user's with the avatar at the right.
func widePlate(e Env, avatar func() *string, name func() string, more plateMore, clock func() (main, step string, low int), onAvatar func(), red func() bool, mine, small bool) {
	height, face, nameSize, clockSize := float32(theme.WidePlateHeight), float32(theme.WidePlateAvatar), float32(theme.WidePlateName), float32(theme.WideClock)
	if small {
		height, face, nameSize, clockSize = theme.MidPlateHeight, theme.MidPlateAvatar, theme.MidPlateName, theme.MidClock
	}
	look := func() skin.Wide { return wideLook(e) }
	ink := func(of func(skin.Wide) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
	}
	text, sub := func(k skin.Wide) s.Color { return k.Text }, func(k skin.Wide) s.Color { return k.Sub }
	// A time is red in the player's last seconds.
	timed := s.Dynamic(func() s.Attr {
		if _, _, low := clock(); low > 0 {
			return s.TextColor(e.Skin.Get().Marks.Check)
		}
		return s.TextColor(look().Text)
	})
	box := ui.Column().Label(name).Style(s.NoShrink(true), s.Height(height), s.Padding(theme.Space8, theme.Space12), s.Justify(s.SpaceBetween))
	paint(box, look, func(p *ui.Painter, r ui.Rect, k skin.Wide) {
		p.Shadow(r, theme.WidePlateRadius, 0, 5, 8, 0, k.Shadow)
		p.FillGradient(r, k.Silk, theme.WidePlateRadius)
		edge := k.Edge
		if mine {
			edge = k.EdgeMine
		}
		p.Border(r, edge, 1, theme.WidePlateRadius)
		y := r.Y + r.H - theme.WidePlateFoot
		p.Line(r.X+theme.Space12, y, r.X+r.W-theme.Space12, y, 1, k.Rule)
	})
	box.Children(func() {
		head := func() {
			ring := ui.Box().Style(s.NoShrink(true), s.Padding(2))
			paint(ring, look, func(p *ui.Painter, r ui.Rect, k skin.Wide) {
				c := k.Ring
				if mine {
					c = k.RingMine
				}
				p.Border(r, c, theme.PlateAvatarRingQingxi, r.H/2)
			})
			ring.Children(func() {
				component.AvatarSized(func() float32 { return face }, avatar)
				if onAvatar != nil { // a press on the avatar opens the player card
					component.Pressable(onAvatar).Label(func() string { return locales.PlayerOf(name()) }).Style(s.Position(s.Absolute), s.Insets(0))
				}
			})
		}
		words := func() {
			end := s.Justify(s.Start)
			if small && mine {
				end = s.Justify(s.End)
			}
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Baseline), s.Gap(theme.Space8), end).Children(func() {
				ui.Text(name).Style(component.TextStyle(theme.Text16), s.FontSize(nameSize), s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(2*nameSize), ink(text))
				if !small {
					ui.Text(more.who).Style(component.TextStyle(theme.Kai16), s.FontSize(theme.WidePlateWho), s.SingleLine(true), s.MinWidth(0), ink(sub))
				}
			})
		}
		marks := func() {
			if more.badge != nil {
				more.badge()
			}
			tag := ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.Size(s.Px(theme.WideTagWidth), s.Px(theme.WideTagHeight)), s.Align(s.Center), s.Justify(s.Center))
			paint(tag, func() s.Color {
				if k := look(); red() {
					return k.TagRed
				} else {
					return k.TagBlack
				}
			}, func(p *ui.Painter, r ui.Rect, c s.Color) { p.Fill(r, c, theme.WideTagRadius) })
			tag.Children(func() {
				ui.Text(func() string {
					if red() {
						return locales.TagRed()
					}
					return locales.TagBlack()
				}).Style(component.TextStyle(theme.Kai16), s.FontSize(theme.WideTagText), ink(func(k skin.Wide) s.Color { return k.TagText }))
			})
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			if small && mine {
				marks()
				words()
				head()
			} else {
				head()
				words()
				marks()
			}
		})
		// The move's time is the large one; a game without one has the
		// game's time there.
		ui.Show(func() bool { main, _, _ := clock(); return main != "" }, func() {
			mark := func(of func() string) {
				ui.Text(of).Style(component.TextStyle(theme.Kai12), s.NoWrap(true), ink(sub))
			}
			stepped := func() bool { _, step, _ := clock(); return step != "" }
			ui.Row().Style(s.Align(s.Baseline), s.Gap(theme.Space8)).Children(func() {
				mark(func() string {
					if stepped() {
						return locales.ClockMoveLong()
					}
					return locales.ClockGameLong()
				})
				ui.Text(func() string {
					if main, step, _ := clock(); step != "" {
						return twoDigits(step)
					} else {
						return twoDigits(main)
					}
				}).Style(component.TextStyle(theme.Numeral14), s.FontSize(clockSize), s.FontWeight(s.Semibold), s.NoWrap(true), timed)
				ui.Box().Style(s.Grow(1))
				ui.Show(stepped, func() {
					mark(locales.ClockGameLong)
					ui.Text(func() string { main, _, _ := clock(); return twoDigits(main) }).Style(component.TextStyle(theme.Numeral14), s.NoWrap(true), timed)
				})
			})
		})
	})
}

// wideKey is one of the keys of a wide window's action row: the item's name
// and, where it has one, how many are left under it.
func wideKey(e Env, it menuItem) {
	look := func() skin.Wide { return wideLook(e) }
	ink := func() s.Color {
		if k := look(); it.danger {
			return k.Danger
		} else {
			return k.Text
		}
	}
	b := component.Pressable(it.do).Label(it.label).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(theme.WideAction))
	if it.off != nil {
		b.Disabled(func() bool { return it.off() != "" })
	}
	b.Children(func() {
		face := ui.Column().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Disabled(s.Opacity(theme.SkinButtonOff)))
		paint(face, look, func(p *ui.Painter, r ui.Rect, k skin.Wide) {
			p.Shadow(r, theme.WideActionRadius, 0, 5, 8, 0, k.Shadow)
			p.FillGradient(r, k.Silk, theme.WideActionRadius)
			edge := k.Edge
			if it.danger {
				edge = k.Danger
			}
			p.Border(r, edge, 1, theme.WideActionRadius)
		})
		face.Children(func() {
			ui.Text(it.label).AccessHidden(true).Style(component.TextStyle(theme.Kai16), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(ink()) }))
			if it.left != nil {
				ui.Text(it.left).Style(component.TextStyle(theme.Kai12), s.FontSize(theme.WideActionLeft), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Sub) }))
			}
		})
	})
}
