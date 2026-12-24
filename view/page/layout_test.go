package page

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// The places of the parts are those GameLayout of the Design System gives,
// which testdata/layout.json was written with.
func TestLayoutsOfTheDraft(t *testing.T) {
	data, err := os.ReadFile("testdata/layout.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Kind, Skin, Cls                                        string
		Size                                                   [2]float32
		K, Top, Plate, Pz, Start, Span, Tools, Bottom          float32
		TitleY, KeyX, KeyY, Left, Right, Unit, PanelTop, Width float32
		HeadTop, Head, FootTop, Foot                           float32
		Board                                                  struct{ X, Y, Pitch float32 }
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		stacked, id := r.Skin == "chunxiao", settings.SkinPavilion
		if stacked {
			id = settings.SkinChunxiao
		}
		check := func(what string, got, want float32) {
			t.Helper()
			if math.Abs(float64(got-want)) > 0.01 {
				t.Errorf("%s %s %v: %s is %v, want %v", r.Kind, r.Skin, r.Size, what, got, want)
			}
		}
		w, h := r.Size[0], r.Size[1]
		if band := map[string]int{"phone": bandNarrow, "mid": bandMedium, "wide": bandWide}[r.Cls]; bandOf(w, h) != band {
			t.Errorf("%v: band %v, want %v", r.Size, bandOf(w, h), r.Cls)
		}
		k, top := float32(0), float32(0)
		if r.Kind == "game" {
			l := gameLayoutOf(w, h, stacked)
			k, top = l.k, l.top
			check("tools", l.tools, r.Tools)
			if l.band == bandWide {
				check("left", l.left, r.Left)
				check("right", l.right, r.Right)
				check("unit", l.unit, r.Unit)
				check("panelTop", l.panelTop, r.PanelTop)
			} else {
				check("start", l.start, r.Start)
				check("bottom", l.bottom, r.Bottom)
				check("plate", l.plate, r.Plate)
				check("pz", l.pz, r.Pz)
				check("span", l.span, r.Span)
				check("titleY", l.titleY, r.TitleY)
				check("keyX", l.keyX, r.KeyX)
				check("keyY", l.keyY, r.KeyY)
			}
		} else {
			l := studyLayoutOf(w, h, stacked)
			k, top = l.k, l.top
			check("width", l.width, r.Width)
			check("headTop", l.headTop, r.HeadTop)
			check("head", l.head, r.Head)
			check("footTop", l.footTop, r.FootTop)
			check("foot", l.foot, r.Foot)
		}
		check("k", k, r.K)
		check("top", top, r.Top)
		look := skin.Of(id)
		grid := component.BoardGrid(look, boardAt(look, w/2, top, k))
		check("pitch", grid.W/8, r.Board.Pitch)
		check("the board's middle", grid.X+grid.W/2, w/2)
	}
}

// Nothing of a page leaves the window at any size a phone or a window has.
func TestLayoutsFit(t *testing.T) {
	for _, stacked := range []bool{false, true} {
		for w := float32(320); w <= 1600; w += 33 {
			for h := float32(548); h <= 1400; h += 37 {
				g, st := gameLayoutOf(w, h, stacked), studyLayoutOf(w, h, stacked)
				ref := refOf(stacked)
				for _, l := range []struct{ k, top float32 }{{g.k, g.top}, {st.k, st.top}} {
					if l.k <= 0 || l.top < 0 || l.top+ref.h*l.k > h || ref.w*l.k > w {
						t.Fatalf("%v×%v stacked %v: the board %+v leaves the window", w, h, stacked, l)
					}
				}
				if g.band == bandWide {
					board := (w - ref.w*ref.frame*g.k) / 2
					if g.left < 0 || g.left+292*g.unit > board || g.panelTop < 0 {
						t.Fatalf("%v×%v stacked %v: the panel at %v is over the board at %v", w, h, stacked, g.left, board)
					}
				}
			}
		}
	}
}
