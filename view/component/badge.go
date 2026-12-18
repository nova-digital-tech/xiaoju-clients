package component

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// RankBadge is the badge of a rank (等级徽章, visual spec 3.7), drawn in code
// after the sample page badge.html: for xiangqi (game "xiangqi") an
// eight-lobed mirror with the 科举 objects, for jieqi a waist tablet with the
// 军阶 ones. level is the server's, 1 (lowest) to 18; nil gives the empty
// badge of an account not rated yet. size is the width in DIPs; the badge is
// RankBadgeAspect times as high. Smaller badges leave out detail as the
// visual spec 3.7 asks: no patterns below 30, no opening below 24, gold beads
// for the plum nails below 56.
func RankBadge(game string, level func() *int, size float32) ui.Element {
	return ui.Image(func() ui.ImageSource { return rankBadgeSVG(game == "xiangqi", level(), size) }).
		Style(s.Size(s.Px(size), s.Px(size*RankBadgeAspect)), s.NoShrink(true))
}

// RankBadgeAspect is a badge's height over its width.
const RankBadgeAspect = 1.07

type badgeKey struct {
	wen         bool
	level, look int
}

var badges sync.Map // badgeKey → *ui.SVG

// rankBadgeSVG parses each badge once, for each of the four looks by size
// (visual spec 3.7): small below 24 (no opening, no patterns), between small
// and medium below 30 (no patterns), medium below 56 (all detail, gold beads
// for the nails), large (plum nails). The empty badge shows its dashed ring
// from 30 up.
func rankBadgeSVG(wen bool, level *int, size float32) *ui.SVG {
	k := badgeLook(wen, level, size)
	if v, ok := badges.Load(k); ok {
		return v.(*ui.SVG)
	}
	v, _ := badges.LoadOrStore(k, ui.MustParseSVG([]byte(k.doc())))
	return v.(*ui.SVG)
}

func badgeLook(wen bool, level *int, size float32) badgeKey {
	k := badgeKey{wen: wen}
	if level != nil {
		k.level = max(1, min(*level, 18))
	}
	switch {
	case size < 24:
		k.look = 0
	case size < 30:
		k.look = 1
	case size < 56:
		k.look = 2
	default:
		k.look = 3
	}
	return k
}

// doc is the SVG of a look, drawn at the least size it covers.
func (k badgeKey) doc() string {
	at := [...]float64{18, 24, 30, 56}[k.look]
	if k.level == 0 {
		return unratedBadge(k.wen, at)
	}
	tier, sub := (k.level-1)/3, (k.level-1)%3+1
	if k.level > 15 {
		tier, sub = k.level-11, 0
	}
	return rankedBadge(k.wen, tier, sub, at)
}

// The badge is drawn on a 200 × 214 box as in badge.html, whose shapes it
// copies; the objects on a 100 × 100 box of their own.

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func hex(c s.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func mix(a, b s.Color, t float32) string { return hex(a.Mix(b, t)) }

// roundRect is a rectangle with corners of radius r.
func roundRect(x, y, w, h, r float64) string {
	return fmt.Sprintf("M%s %sH%sQ%s %s %s %sV%sQ%s %s %s %sH%sQ%s %s %s %sV%sQ%s %s %s %sZ",
		num(x+r), num(y), num(x+w-r), num(x+w), num(y), num(x+w), num(y+r), num(y+h-r), num(x+w), num(y+h), num(x+w-r), num(y+h),
		num(x+r), num(x), num(y+h), num(x), num(y+h-r), num(y+r), num(x), num(y), num(x+r), num(y))
}

// lobed is the outline of the eight-lobed mirror around (100, 100).
func lobed(rc, rq float64) string {
	pp := func(r, a float64) string {
		a *= math.Pi / 180
		return fmt.Sprintf("%.1f %.1f", 100+r*math.Cos(a), 100+r*math.Sin(a))
	}
	var b strings.Builder
	b.WriteString("M" + pp(rc, 22.5))
	for k := range 8 {
		a := 22.5 + 45*float64(k)
		fmt.Fprintf(&b, "Q%s %sQ%s %s", pp(rq*.965, a+10.5), pp(rq*.925, a+22.5), pp(rq*.965, a+34.5), pp(rc, a+45))
	}
	return b.String() + "Z"
}

func rotate(a, cx float64, g string) string {
	return fmt.Sprintf(`<g transform="rotate(%s %s %s)">%s</g>`, num(a), num(cx), num(cx), g)
}

// pen draws an object in one colour, ink, cut by lines of the colour behind
// it, bg.
type pen struct{ ink, bg string }

func (p pen) stroke(d string, w float64, col string) string {
	return fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"/>`, d, col, num(w))
}
func (p pen) S(d string, w float64) string   { return p.stroke(d, w, p.ink) }
func (p pen) cut(d string, w float64) string { return p.stroke(d, w, p.bg) }
func (p pen) fill(d, col string) string {
	return fmt.Sprintf(`<path d="%s" fill="%s" stroke="%s" stroke-width="1.2" stroke-linejoin="round"/>`, d, col, col)
}
func (p pen) F(d string) string { return p.fill(d, p.ink) }
func (p pen) dot(x, y, r float64, col string) string {
	return fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`, num(x), num(y), num(r), col)
}
func (p pen) C(x, y, r float64) string { return p.dot(x, y, r, p.ink) }
func (p pen) ring(x, y, r, w float64) string {
	return fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="none" stroke="%s" stroke-width="%s"/>`, num(x), num(y), num(r), p.ink, num(w))
}

func polar(cx, cy, r, deg float64) (float64, float64) {
	a := deg * math.Pi / 180
	return cx + r*math.Cos(a), cy + r*math.Sin(a)
}

// wenObjects are the objects of the xiangqi tiers: brush, thread-bound
// book, inkstone, scroll, official seal, hairpin flower, gold list, the
// first scholar's hat.
var wenObjects = [8]func(p pen) string{
	func(p pen) string {
		return rotate(38, 50, p.S("M50 20V56", 4.6)+p.F("M45.5 54h9v5h-9z")+p.F("M45.5 60h9Q55 70 50 81Q45 70 45.5 60Z"))
	},
	func(p pen) string {
		return p.S("M34 30H66V70H34Z", 3.2) + p.S("M42 30V70", 2.4) + p.S("M34 38h8M34 46h8M34 54h8M34 62h8", 2) + p.S("M52 36h8v18h-8z", 2.2)
	},
	func(p pen) string {
		return p.S("M29 36Q29 30 35 30H55Q61 30 61 36V66Q61 72 55 72H35Q29 72 29 66Z", 3.2) + p.F("M35 42Q45 31 55 42Q45 48 35 42Z") +
			p.S("M35 50V64Q35 66 37 66H53Q55 66 55 64V50", 1.8) + p.F("M65 40L72.5 38L76 66L68.5 68Z") + p.cut("M66.5 47L74 45", 1.4)
	},
	func(p pen) string {
		return p.S("M37 40H63V60H37Z", 2.4) + p.S("M33 33V67", 6) + p.S("M67 33V67", 6) + p.S("M43 46H57M43 50H57M43 54H52", 1.8)
	},
	func(p pen) string {
		return p.F("M28 58H72V73H28Z") + p.F("M35 50H65V58H35Z") + p.F("M44 34H56V50H44Z") + p.F("M41 28H59V35H41Z") +
			p.cut("M28 66H72", 1.5) + p.cut("M44 42H56", 1.4) + p.S("M56 42Q69 40 71 50Q72 57 79 58M71 50Q66 58 68 66", 2.2)
	},
	func(p pen) string {
		g := p.S("M47 48L73 74", 2.8) + p.C(73, 74, 2.4) + p.F("M53 38q10-7 17 0q-8 7-17 0z")
		for k := range 5 {
			x, y := polar(42, 42, 9, float64(k*72-90))
			g += p.C(x, y, 6.6)
		}
		return g + p.dot(42, 42, 3.8, p.bg)
	},
	func(p pen) string {
		return p.S("M28 30H72", 5) + p.S("M34 30V70H66V30", 2.6) + p.S("M41 38V62M47 38V62M53 38V55M59 38V62", 2) + p.S("M28 31v10M72 31v10", 2)
	},
	func(p pen) string {
		return `<g transform="translate(0 4)">` + p.F("M40 46Q40 28 50 28Q60 28 60 46Z") + p.F("M36 60V50Q36 41 50 41Q64 41 64 50V60Z") +
			p.cut("M37.5 49Q50 41.5 62.5 49", 1.7) + p.S("M34 61H66", 4.2) + p.F("M34 53H19Q14.5 53 14.5 56.5Q14.5 60 19 60H34Z") +
			p.F("M66 53H81Q85.5 53 85.5 56.5Q85.5 60 81 60H66Z") + p.cut("M34.8 52V61M65.2 52V61", 1.4) + p.dot(50, 52.5, 2.6, p.bg) + `</g>`
	},
}

// wuObjects are the objects of the jieqi tiers: spear, ring-pommel sabre,
// shield, bow and arrow, helmet, sword, battle-axe, the marshal's banner.
var wuObjects = [8]func(p pen) string{
	func(p pen) string {
		return rotate(35, 50, p.S("M50 82V38", 3.8)+p.F("M50 15L56.5 31L50 38L43.5 31Z")+p.F("M45 40h10l-2 9h-6z"))
	},
	func(p pen) string {
		return rotate(35, 50, p.F("M46.5 58V27L53.5 18V58Z")+p.S("M42 60H58", 3.8)+p.S("M50 62V70", 4.2)+p.ring(50, 76, 5, 2.8))
	},
	func(p pen) string {
		g := p.ring(50, 50, 20, 3.4) + p.ring(50, 50, 12, 2) + p.C(50, 50, 4.6)
		for _, a := range []float64{45, 135, 225, 315} {
			x, y := polar(50, 50, 16, a)
			g += p.C(x, y, 1.7)
		}
		return g
	},
	func(p pen) string {
		return p.S("M40 26Q70 50 40 74", 3.8) + p.S("M40 26V74", 1.6) + p.S("M27 50H68", 2.6) + p.F("M75 50l-10-5.5v11z") +
			p.S("M27 50l-4-4M27 50l-4 4M32 50l-4-4M32 50l-4 4", 1.6)
	},
	func(p pen) string {
		return p.F("M32 58Q32 33 50 33Q68 33 68 58Z") + p.S("M28 60H72", 4.2) + p.S("M50 33V25", 3) + p.C(50, 22, 3.4) +
			p.S("M33 64L31 74M67 64L69 74", 3) + p.fill("M42 58V49Q50 43 58 49V58Z", p.bg)
	},
	func(p pen) string {
		return p.F("M50 16L54.5 25V58H45.5V25Z") + p.cut("M50 25V56", 1.4) + p.F("M37 58H63V62.5H37Z") + p.S("M50 64V72", 4.2) + p.C(50, 76.5, 3.8)
	},
	func(p pen) string {
		return `<g transform="translate(50 50) scale(.9) translate(-50 -50)">` + rotate(8, 50, p.S("M42 18V86", 3.8)+p.F("M42 7L47.5 20H36.5Z")+
			p.S("M42 34H52M42 62H52", 3.2)+p.F("M47 25Q77 25 83 48Q77 71 47 71Q60 48 47 25Z")+p.cut("M55 33Q71 48 55 63", 1.5)+
			p.F("M40 40L27 48L40 56Z")+p.F("M38 73h8l-1.5 8h-5z")) + `</g>`
	},
	func(p pen) string {
		return p.S("M36 25V80", 3.8) + p.F("M36 14L40.5 20.5L36 27L31.5 20.5Z") + p.F("M38.5 29H73L66 39L73 49H38.5Z") + p.dot(51, 39, 4.8, p.bg)
	},
}

func svgDoc(size float64, metal [3]s.Color, body string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -2 200 214" width="%s" height="%s"><defs>`+
		`<linearGradient id="m" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset=".5" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`+
		`</defs>%s</svg>`, num(size), num(size*RankBadgeAspect), hex(metal[0]), hex(metal[1]), hex(metal[2]), body)
}

// The tablet's body and cloud head, and from tier 4 its cloud foot and tenons.
const (
	tabletHead = "M55 51C50 34 68 29 76 37C80 24 93 22 100 22C107 22 120 24 124 37C132 29 150 34 145 51Z"
	tabletFoot = "M62 153C57 167 74 171 81 164C86 175 95 177 100 177C105 177 114 175 119 164C126 171 143 167 138 153Z"
)

// rankedBadge is gf2 of badge.html: tier 0–7, sub 1–3 nails (0: none), at
// size.
func rankedBadge(wen bool, tier, sub int, size float64) string {
	L := tier
	col := theme.RankBase[L].Mix(theme.RankMute, .18)
	mt := 2
	if L < 2 {
		mt = 0
	} else if L < 5 {
		mt = 1
	}
	M := theme.RankMetal[mt]
	edge := mix(M[2], theme.RankShade, .35)
	mid, tiny := size < 30, size < 24
	frame, pat := L >= 1 && !tiny, !mid
	line := hex(theme.RankLine[mt])
	acc := line
	if L == 4 {
		acc = hex(theme.RankAccent)
	}
	dark := col.Mix(theme.RankShade, .2)
	ink := hex(theme.RankObject)
	if mt == 2 {
		ink = line
	}
	shine := hex(theme.RankShine)

	gl := func(d string, sw float64, c string, op float64) string {
		return fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-opacity="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"/>`, d, c, num(op), num(sw))
	}
	relief := func(d string) string {
		return fmt.Sprintf(`<path d="%[1]s" fill="none" stroke="%[2]s" stroke-width="6" stroke-linecap="round"/><path d="%[1]s" fill="none" stroke="url(#m)" stroke-width="4.2" stroke-linecap="round"/><path d="%[1]s" fill="none" stroke="%[3]s" stroke-opacity=".35" stroke-width=".9" stroke-linecap="round" transform="translate(-.6 -.8)"/>`, d, edge, shine)
	}
	dot := func(x, y, r float64) string {
		return fmt.Sprintf(`<circle cx="%[1]s" cy="%[2]s" r="%[3]s" fill="%[5]s"/><circle cx="%[1]s" cy="%[2]s" r="%[4]s" fill="%[6]s"/>`, num(x), num(y), num(r+1), num(r), edge, hex(M[0]))
	}
	jewel := func(x, y, r float64) string {
		return fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="url(#m)" stroke="%s" stroke-width=".8"/><circle cx="%s" cy="%s" r="%s" fill="%s"/><circle cx="%s" cy="%s" r="%s" fill="%s" opacity=".7"/>`,
			num(x), num(y), num(r+1.6), edge, num(x), num(y), num(r), hex(theme.RankGem), num(x-r*.3), num(y-r*.35), num(r*.3), shine)
	}
	mirror := func(g string) string { return g + `<g transform="translate(200 0) scale(-1 1)">` + g + `</g>` }

	bg := col
	if frame {
		bg = dark
	}
	opening := func(d string, inner string) string {
		w := 1.2
		c := line
		if L >= 4 {
			w, c = 1.8, acc
		}
		g := fmt.Sprintf(`<path d="%s" fill="%s"/><path d="%s" fill="none" stroke="%s" stroke-width="%s" stroke-opacity=".95"/>`, d, hex(dark), d, c, num(w))
		if L >= 4 && pat {
			g += fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-opacity=".5" stroke-width=".8"/>`, inner, line)
		}
		return g
	}
	faceOf := func(d string) string {
		return fmt.Sprintf(`<path d="%s" fill="%s"/><path d="%s" fill="none" stroke="%s" stroke-opacity=".16" stroke-width="3"/>`, d, hex(col), d, hex(theme.RankShade))
	}

	var sil []string
	var face, deco string
	var top, bot, cyo, sc float64
	var object func(pen) string
	if wen { // the eight-lobed mirror, about 126 across
		object = wenObjects[L]
		top, bot, cyo = 37, 163, 100
		sc = 1.16
		if tiny {
			sc = 1.36
		} else if frame && mid {
			sc = 1.22
		} else if frame {
			sc = 1.14
		}
		sil = []string{lobed(57.5, 70)}
		face = faceOf(lobed(53.6, 65.4))
		R := 44.5
		if mid {
			R = 48
		}
		if frame {
			circle := func(r float64) string {
				return fmt.Sprintf("M%s 100a%s %s 0 1 0 %s 0a%s %s 0 1 0 %s 0Z", num(100-r), num(r), num(r), num(2*r), num(r), num(r), num(-2*r))
			}
			face += opening(circle(R), circle(R-2.6))
		}
		if pat {
			if L >= 2 && L < 5 {
				for k := range 36 {
					deco += rotate(float64(k*10), 100, gl("M97.2 52.6v-5.4h5.6v3.7h-3v-1.8", 1, line, .9))
				}
				deco += fmt.Sprintf(`<circle cx="100" cy="100" r="53" fill="none" stroke="%s" stroke-opacity=".5" stroke-width=".7"/>`, line)
			}
			if L >= 3 && L < 5 {
				for k := range 8 {
					deco += rotate(float64(k*45), 100, gl("M95.4 44.6q0-3.6 4.6-3.6t4.6 3.6", 1.1, line, .9))
				}
			}
			if L >= 5 {
				n := 4
				if L >= 6 {
					n = 8
				}
				for k := range n {
					deco += rotate(22.5+float64(k)*360/float64(n), 100, relief("M87 51.5C92 44 108 57 113 49.5"))
				}
				for k := range 8 {
					deco += rotate(float64(k*45), 100, dot(100, 42.2, 2.1))
				}
			}
			if L == 4 {
				deco += jewel(100, 42.4, 2.8)
			}
			if L >= 7 {
				for _, a := range []float64{0, 90, 180, 270} {
					deco += rotate(a, 100, jewel(100, 42.2, 3))
				}
			}
		}
	} else { // the waist tablet, 102 wide
		object = wuObjects[L]
		top, bot, cyo = 22, 158, 101
		if L >= 3 {
			bot = 177
		}
		sc = 1.04
		if tiny {
			sc = 1.24
		} else if frame && mid {
			sc = 1.08
		} else if frame {
			sc = 1.02
		}
		if L == 6 {
			sc *= .86
		}
		sil = []string{roundRect(49, 44, 102, 114, 10), tabletHead}
		if L >= 3 {
			sil = append(sil, tabletFoot, roundRect(43.5, 68, 9, 18, 2.5), roundRect(43.5, 118, 9, 18, 2.5), roundRect(147.5, 68, 9, 18, 2.5), roundRect(147.5, 118, 9, 18, 2.5))
		}
		face = faceOf(roundRect(53.5, 48.5, 93, 105, 7))
		if frame {
			cd := roundRect(61, 56, 78, 90, 8)
			if mid {
				cd = roundRect(57, 52, 86, 98, 7)
			}
			face += opening(cd, roundRect(63.6, 58.6, 72.8, 84.8, 6))
		}
		deco += gl("M87 40Q87 32 94 32Q100 32 100 37.5Q100 32 106 32Q113 32 113 40M66 46q0-7 7-7M134 46q0-7-7-7", 1.2, edge, .55)
		if L >= 3 {
			deco += gl("M90 160Q90 168 95.5 168Q100 168 100 163Q100 168 104.5 168Q110 168 110 160", 1.2, edge, .55)
		}
		if pat {
			if L >= 2 {
				var d string
				for k := range 10 {
					x := 64 + float64(k)*7.4
					for _, y := range []float64{49.8, 147.4} {
						d += fmt.Sprintf("M%s %sv-5h5.4v3.5h-2.9v-1.7", num(x), num(y+5))
					}
				}
				deco += gl(d, 1, line, .9)
			}
			if L >= 3 && L < 5 {
				var d string
				for k := range 11 {
					d += fmt.Sprintf("M59.6 %sh-4.6v5.4h3.2v-3h-1.6", num(60+float64(k)*7.6))
				}
				deco += mirror(gl(d, 1, line, .9))
			}
			if L >= 5 {
				deco += mirror(relief("M57 142C48 132 62 122 55 108C48 96 62 86 55 72C52 64 57 57 63 59") + relief("M55 108C50 106 48 111 51.5 114") +
					dot(60.5, 125, 2.4) + dot(50.5, 90, 2.4) + dot(60, 77, 2.4))
				if L >= 6 {
					deco += mirror(relief("M66 52C78 47 90 55 99 50") + relief("M64 150C76 155 89 148 99 152") + dot(71, 56.5, 2) + dot(69, 146, 2))
				}
			}
			if L == 4 {
				deco += jewel(100, 41, 3)
			}
			if L >= 7 {
				deco += jewel(100, 41, 3.4) + jewel(100, 163, 3)
			}
		}
	}

	// The object, over its shadow.
	obj := fmt.Sprintf(`<g transform="translate(100 %s) scale(%s) translate(-50 -50)"><g transform="translate(.8 1.2)">%s</g>%s</g>`,
		num(cyo), num(sc), object(pen{ink: mix(bg, theme.RankShade, .55), bg: hex(bg)}), object(pen{ink: ink, bg: hex(bg)}))

	var b strings.Builder
	if L >= 5 { // the cord with its jade bead, from tier 6
		bead := theme.RankJade
		if L >= 7 {
			bead = theme.RankGem
		}
		fmt.Fprintf(&b, `<path d="M100 %sV%s" stroke="%s" stroke-width="2"/><circle cx="100" cy="%s" r="5.2" fill="%s" stroke="%s" stroke-width="1"/><circle cx="98.4" cy="%s" r="1.5" fill="%s" opacity=".6"/>`,
			num(top+2), num(top-20), hex(theme.RankCord), num(top-9), hex(bead), hex(theme.RankKnot), num(top-10.6), shine)
		if L >= 6 {
			fmt.Fprintf(&b, `<circle cx="100" cy="%s" r="2.6" fill="%s"/>`, num(top-16.5), hex(theme.RankKnot))
		}
	}
	if L >= 7 { // the tassel
		t := theme.RankTassel
		fmt.Fprintf(&b, `<path d="M100 %sv6" stroke="%s" stroke-width="1.6"/><path d="M96.6 %sh6.8l1 4.6h-8.8z" fill="url(#m)" stroke="%s" stroke-width=".8"/>`+
			`<path d="M95.2 %sh9.6l3.2 22h-16z" fill="%s" stroke="%s" stroke-width=".8" stroke-linejoin="round"/>`+
			`<path d="M98 %[8]sl-1.1 18M100 %[8]sv19M102 %[8]sl1.1 18" stroke="%[9]s" stroke-opacity=".28" stroke-width=".7"/>`,
			num(bot-1), edge, num(bot+5), edge, num(bot+9.6), hex(t), mix(t, theme.RankShade, .45), num(bot+12), hex(theme.RankShade))
	}
	for _, d := range sil {
		fmt.Fprintf(&b, `<path d="%s" fill="url(#m)" stroke="%s" stroke-width="2.6" stroke-linejoin="round"/>`, d, edge)
	}
	for _, d := range sil {
		fmt.Fprintf(&b, `<path d="%s" fill="url(#m)"/>`, d)
	}
	b.WriteString(face + deco + obj)
	if sub > 0 && L < 5 {
		y := bot - 4
		if wen {
			y = 161
		} else if L >= 3 {
			y = bot - 10
		}
		b.WriteString(plumNails(sub, 100, y, 13, size >= 56))
	}
	return svgDoc(size, M, b.String())
}

// plumNails are the n nails of a sub-rank across the badge's lower edge:
// five-petalled plum flowers, or gold beads on a small badge.
func plumNails(n int, cx, y, R float64, flower bool) string {
	dk, g2, g1, hi := hex(theme.RankNail[0]), hex(theme.RankNail[1]), hex(theme.RankNail[2]), hex(theme.RankNail[3])
	c := func(x, y, r float64, fill string, op string) string {
		o := ""
		if op != "" {
			o = ` opacity="` + op + `"`
		}
		return fmt.Sprintf(`<circle cx="%.2f" cy="%.2f" r="%s" fill="%s"%s/>`, x, y, num(r), fill, o)
	}
	var b strings.Builder
	for k := range n {
		x := cx + (float64(k)-float64(n-1)/2)*R*2.05
		if !flower {
			b.WriteString(c(x, y, R*.92, dk, "") + c(x, y, R*.7, g1, "") + c(x-R*.2, y-R*.22, R*.2, hi, ".75"))
			continue
		}
		var pts [5][2]float64
		for i := range pts {
			pts[i][0], pts[i][1] = polar(x, y, R*.56, float64(-90+72*i))
		}
		for _, p := range pts {
			b.WriteString(c(p[0], p[1], R*.44, dk, ""))
		}
		b.WriteString(c(x, y, R*.62, dk, ""))
		for _, p := range pts {
			b.WriteString(c(p[0], p[1], R*.3, g2, "") + c(p[0]-R*.04, p[1]-R*.05, R*.22, g1, ""))
		}
		b.WriteString(c(x, y, R*.47, dk, "") + c(x, y, R*.38, g2, "") + c(x-R*.05, y-R*.06, R*.29, g1, "") + c(x-R*.13, y-R*.15, R*.09, hi, ".8"))
	}
	return b.String()
}

// unratedBadge is gf2Un of badge.html: the badge's shape, plain, light
// greyish brown, with a dashed ring in the middle from 30 up.
func unratedBadge(wen bool, size float64) string {
	sil := []string{roundRect(49, 44, 102, 114, 10), tabletHead}
	face := roundRect(53.5, 48.5, 93, 105, 7)
	dash := roundRect(68, 64, 64, 74, 8)
	if wen {
		sil, face, dash = []string{lobed(57.5, 70)}, lobed(53.6, 65.4), "M66 100a34 34 0 1 0 68 0a34 34 0 1 0 -68 0Z"
	}
	var b strings.Builder
	for _, d := range sil {
		fmt.Fprintf(&b, `<path d="%s" fill="url(#m)" stroke="%s" stroke-width="2.6" stroke-linejoin="round"/>`, d, hex(theme.RankUnratedEdge))
	}
	for _, d := range sil {
		fmt.Fprintf(&b, `<path d="%s" fill="url(#m)"/>`, d)
	}
	fmt.Fprintf(&b, `<path d="%s" fill="%s"/><path d="%s" fill="none" stroke="%s" stroke-opacity=".14" stroke-width="3"/>`, face, hex(theme.RankUnratedFace), face, hex(theme.RankShade))
	if size >= 30 {
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="2.6" stroke-dasharray="6 7" stroke-linecap="round"/>`, dash, hex(theme.RankUnratedDash))
	}
	return svgDoc(size, theme.RankUnratedMetal, b.String())
}
