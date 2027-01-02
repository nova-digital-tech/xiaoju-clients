package view

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// TestHubShots writes pictures of the pages with the mode cards and of those
// with the handicap board into the directory XJ_SHOTS names, for a look at
// them beside the visual draft; without it, it is skipped.
func TestHubShots(t *testing.T) {
	dir := os.Getenv("XJ_SHOTS")
	if dir == "" {
		t.Skip("XJ_SHOTS is not set")
	}
	shot := func(tt *ui.Tester, name string) {
		tt.MoveTo(ui.Point{X: 160, Y: 540}) // off every key
		tt.Advance(time.Second)
		w, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		if err := png.Encode(w, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	me := *newMe
	level, best, score := 3, 5, 456
	me.Ratings.Xiangqi = protocol.Strength{Placed: true, Level: &level, BestLevel: &best, Score: &score, Free: protocol.FreeRecord{Games: 32, Wins: 18}}
	me.Ratings.Jieqi = protocol.Strength{Placed: true, Level: &level, BestLevel: &best, Score: &score, Free: protocol.FreeRecord{Games: 12, Wins: 7}}
	for _, size := range [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {430, 836}} {
		at := fmt.Sprintf("%.0fx%.0f", size[0], size[1])
		for who, snap := range map[string]account.Snapshot{"in": {State: account.SignedIn, Me: &me}, "local": localUser} {
			for _, lang := range []string{"zh-Hans", "en"} {
				if lang == "en" && size[0] != 320 {
					continue
				}
				f, a, tt := start(t)
				tt.SetLocale(lang)
				tt.Resize(size[0], size[1])
				publish(f, tt, snap)
				for page, to := range map[string]core.Page{"xiangqi": core.PageXiangqi, "jieqi": core.PageJieqi} {
					notify(f, tt, core.Navigate{To: to})
					tt.Advance(time.Second)
					shot(tt, fmt.Sprintf("hub-%s-%s-%s-%s", page, who, lang, at))
					if page == "xiangqi" && who == "in" && lang == "zh-Hans" {
						click(t, tt, "人机对战")
						if _, ok := tt.Find("让子棋盘"); !ok {
							shot(tt, "computer-compact-"+at)
							click(t, tt, "让子设置，未让子")
						}
						tapHalf(t, tt, "b0")
						shot(tt, "computer-"+at)
						click(t, tt, "关闭")
						tt.Advance(time.Second)
						if _, ok := tt.Find("开始对局"); ok {
							click(t, tt, "关闭")
						}
					}
				}
				if who == "in" && lang == "zh-Hans" {
					for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
						a.Skin.Set(skin.Of(look))
						for name, arg := range map[string]string{"online": "", "wifi": "wifi"} {
							notify(f, tt, core.Navigate{To: core.PageCreateRoom, Arg: arg})
							tt.Advance(time.Second)
							if _, ok := tt.Find("让子棋盘"); ok {
								tapHalf(t, tt, "b0")
								tapHalf(t, tt, "h2")
							}
							shot(tt, fmt.Sprintf("create-%s-%s-%s", name, look, at))
						}
					}
				}
			}
		}
	}
}
