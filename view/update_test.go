package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
)

func publishVersion(f *fakeCore, tt *ui.Tester, v core.AppVersion) {
	f.l.Snapshot(v)
	tt.Frame()
	tt.Advance(time.Second)
}

// A newer version is offered once per start: 去升级 opens the download address, 以后再说
// puts it off, and the same news again asks nothing.
func TestUpdateAvailable(t *testing.T) {
	f, _, tt := start(t)
	newer := core.AppVersion{Latest: "1.4.0", DownloadURL: "https://example.com/a"}
	publishVersion(f, tt, newer)
	wantText(t, tt, "发现新版本")
	wantText(t, tt, "新版本 1.4.0 可以下载了。")
	click(t, tt, "去升级")
	if !slices.Equal(tt.OpenedURLs(), []string{"https://example.com/a"}) {
		t.Errorf("opened %q", tt.OpenedURLs())
	}
	publishVersion(f, tt, core.AppVersion{})
	publishVersion(f, tt, newer)
	wantNoText(t, tt, "发现新版本")

	// Without a download address there is nothing to offer.
	f, _, tt = start(t)
	publishVersion(f, tt, core.AppVersion{Latest: "1.4.0"})
	wantNoText(t, tt, "发现新版本")
}

// Below the minimum the dialog cannot be closed: it has 去升级 only, which stays.
func TestUpdateRequired(t *testing.T) {
	f, _, tt := start(t)
	publishVersion(f, tt, core.AppVersion{TooOld: true, DownloadURL: "https://example.com/a"})
	wantText(t, tt, "版本过旧")
	wantNoText(t, tt, "以后再说")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	click(t, tt, "去升级")
	tt.Advance(time.Second)
	wantText(t, tt, "版本过旧")
	if !slices.Equal(tt.OpenedURLs(), []string{"https://example.com/a"}) {
		t.Errorf("opened %q", tt.OpenedURLs())
	}
}

// An account connected elsewhere is asked about, not only told: 重新连接 connects here again.
func TestReplacedAsks(t *testing.T) {
	f, _, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	for range 2 { // each time something needs the connection
		notify(f, tt, core.Toast{Code: "4002"})
		wantText(t, tt, "账号已在其他设备登录")
		click(t, tt, "取消")
		tt.Advance(time.Second)
		wantNoText(t, tt, "账号已在其他设备登录")
	}
	if slices.Contains(f.calls, "reconnect") {
		t.Fatal("reconnected without being asked")
	}
	notify(f, tt, core.Toast{Code: "4002"})
	click(t, tt, "重新连接")
	if !slices.Contains(f.calls, "reconnect") {
		t.Errorf("calls %q", f.calls)
	}
}
