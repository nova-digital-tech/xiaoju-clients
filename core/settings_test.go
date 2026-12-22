package core

import (
	"reflect"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

// settingsRec keeps the last settings snapshot it received.
type settingsRec struct{ last *settings.Snapshot }

func (r *settingsRec) Snapshot(s any) {
	if ss, ok := s.(settings.Snapshot); ok {
		r.last = &ss
	}
}
func (r *settingsRec) Notify(Notification) {}

func TestSettingsSurviveRebuild(t *testing.T) {
	st := mock.NewStorage()
	build := func() (*Core, *settingsRec) {
		c := New(Platform{Storage: st, Secure: mock.NewSecureStorage(), Clock: mock.NewClock(time.Unix(0, 0)), Login: mock.NewLogin()})
		t.Cleanup(c.Close)
		r := &settingsRec{}
		c.Subscribe(r)
		c.post(func() { c.useAccount("u1") })
		c.Sync()
		return c, r
	}

	c, r := build()
	c.SetSkin(settings.SkinChunxiao)
	c.SetMoveSound(false)
	c.SetCoordinates(false)
	c.Sync()
	if r.last == nil || r.last.Skin != settings.SkinChunxiao || r.last.MoveSound || r.last.Coordinates {
		t.Fatalf("snapshot after change: %+v", r.last)
	}
	if data, err := st.Load("settings/u1"); err != nil || len(data) == 0 {
		t.Fatalf("not written: %q %v", data, err)
	}
	c.Close()

	_, r2 := build()
	if r2.last == nil || !reflect.DeepEqual(*r2.last, *r.last) {
		t.Fatalf("rebuilt core read %+v", r2.last)
	}
}

func TestCorruptSettingsDoNotCrashCore(t *testing.T) {
	st := mock.NewStorage()
	st.Save("settings/u1", []byte("\x00not json"))
	c := New(Platform{Storage: st, Secure: mock.NewSecureStorage(), Clock: mock.NewClock(time.Unix(0, 0)), Login: mock.NewLogin()})
	t.Cleanup(c.Close)
	r := &settingsRec{}
	c.Subscribe(r)
	c.post(func() { c.useAccount("u1") })
	c.Sync()
	if r.last == nil || r.last.Skin != settings.DefaultSkin || !r.last.MoveSound || !r.last.Coordinates {
		t.Fatalf("got %+v", r.last)
	}
}
