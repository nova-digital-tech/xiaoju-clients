package settings

import (
	"errors"
	"reflect"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

func newTest(st *mock.Storage) (*Settings, *[]Snapshot) {
	var got []Snapshot
	return New(st, func(s Snapshot) { got = append(got, s) }), &got
}

func want(skin string, sound, voice, coords bool) Snapshot {
	return Snapshot{Catalogue, DefaultSkin, skin, sound, voice, coords, true}
}

func TestDefaults(t *testing.T) {
	m, got := newTest(mock.NewStorage())
	m.Load("u1")
	if !reflect.DeepEqual(*got, []Snapshot{want(SkinPavilion, true, true, true)}) {
		t.Fatalf("got %+v", *got)
	}
}

func TestChangesAreSavedPerAccount(t *testing.T) {
	st := mock.NewStorage()
	m, got := newTest(st)
	m.Load("u1")
	m.SetSkin(SkinQingxi)
	m.SetMoveSound(false)
	m.SetPieceVoice(false)
	m.SetCoordinates(false)
	m.SetSkin("nope")     // not in the catalogue
	m.SetMoveSound(false) // no change
	if last := (*got)[len(*got)-1]; len(*got) != 5 || !reflect.DeepEqual(last, want(SkinQingxi, false, false, false)) {
		t.Fatalf("published %d, last %+v", len(*got), last)
	}

	m2, got2 := newTest(st)
	m2.Load("u1")
	m2.Load("u2") // another account keeps its own
	if !reflect.DeepEqual(*got2, []Snapshot{want(SkinQingxi, false, false, false), want(SkinPavilion, true, true, true)}) {
		t.Fatalf("reloaded %+v", *got2)
	}
}

func TestNoAccountNoChange(t *testing.T) {
	st := mock.NewStorage()
	m, got := newTest(st)
	m.SetSkin(SkinQingxi)
	if len(*got) != 0 {
		t.Fatalf("published before Load: %+v", *got)
	}
}

func TestCorruptStorageGivesDefaults(t *testing.T) {
	for _, data := range []string{"", "{", "null", `{"skin":"gone","moveSound":false}`, `{"skin":1}`, `[]`, `{"skin":null,"moveSound":false}`, `{"moveSound":null}`} {
		st := mock.NewStorage()
		st.Save(key("u1"), []byte(data))
		m, got := newTest(st)
		m.Load("u1")
		if !reflect.DeepEqual(*got, []Snapshot{want(SkinPavilion, true, true, true)}) {
			t.Errorf("%q: got %+v", data, *got)
		}
	}
}

func TestPartialStorageKeepsDefaultsForMissingFields(t *testing.T) {
	st := mock.NewStorage()
	st.Save(key("u1"), []byte(`{"skin":"qingxi"}`))
	m, got := newTest(st)
	m.Load("u1")
	if !reflect.DeepEqual(*got, []Snapshot{want(SkinQingxi, true, true, true)}) {
		t.Fatalf("got %+v", *got)
	}
}

func TestSnapshotCloneSharesNothing(t *testing.T) {
	m, got := newTest(mock.NewStorage())
	m.Load("u1")
	c := (*got)[0].Clone()
	c.Skins[0].Name = "x"
	if Catalogue[0].Name == "x" || (*got)[0].Skins[0].Name == "x" {
		t.Fatal("clone shares the catalogue")
	}
}

// failOnce is storage whose next Save fails once.
type failOnce struct {
	*mock.Storage
	fail  bool
	saves int
}

func (f *failOnce) Save(k string, d []byte) error {
	f.saves++
	if f.fail {
		f.fail = false
		return errors.New("disk full")
	}
	return f.Storage.Save(k, d)
}

func TestFailedSaveChangesNothingAndCanBeRetried(t *testing.T) {
	st := &failOnce{Storage: mock.NewStorage()}
	var got []Snapshot
	m := New(st, func(s Snapshot) { got = append(got, s) })
	m.Load("u1")
	st.fail = true
	if err := m.SetSkin(SkinQingxi); err == nil {
		t.Fatal("failed save not reported")
	}
	if len(got) != 1 {
		t.Fatalf("published after a failed save: %+v", got)
	}
	if err := m.SetSkin(SkinQingxi); err != nil || st.saves != 2 {
		t.Fatalf("retry: err=%v saves=%d", err, st.saves)
	}
	if !reflect.DeepEqual(got[len(got)-1], want(SkinQingxi, true, true, true)) {
		t.Fatalf("after retry %+v", got[len(got)-1])
	}
	m2, got2 := newTest(st.Storage)
	m2.Load("u1")
	if !reflect.DeepEqual(*got2, []Snapshot{want(SkinQingxi, true, true, true)}) {
		t.Fatalf("rebuilt %+v", *got2)
	}
}

// The vibration is on until the user turns it off, and stays as chosen.
func TestVibrate(t *testing.T) {
	st := mock.NewStorage()
	m, got := newTest(st)
	m.Load("u1")
	if !(*got)[len(*got)-1].Vibrate {
		t.Fatal("the vibration is off at first")
	}
	m.SetVibrate(false)
	m2, got2 := newTest(st)
	m2.Load("u1")
	if (*got)[len(*got)-1].Vibrate || (*got2)[len(*got2)-1].Vibrate {
		t.Error("the vibration turned off is not kept")
	}
}
