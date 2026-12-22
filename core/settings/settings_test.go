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
	m.SetSkin(SkinChunxiao)
	m.SetMoveSound(false)
	m.SetPieceVoice(false)
	m.SetCoordinates(false)
	m.SetSkin("nope")     // not in the catalogue
	m.SetSkin(goneQingxi) // no longer in it
	m.SetMoveSound(false) // no change
	if last := (*got)[len(*got)-1]; len(*got) != 5 || !reflect.DeepEqual(last, want(SkinChunxiao, false, false, false)) {
		t.Fatalf("published %d, last %+v", len(*got), last)
	}

	m2, got2 := newTest(st)
	m2.Load("u1")
	m2.Load("u2") // another account keeps its own
	if !reflect.DeepEqual(*got2, []Snapshot{want(SkinChunxiao, false, false, false), want(SkinPavilion, true, true, true)}) {
		t.Fatalf("reloaded %+v", *got2)
	}
}

func TestNoAccountNoChange(t *testing.T) {
	st := mock.NewStorage()
	m, got := newTest(st)
	m.SetSkin(SkinChunxiao)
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
	st.Save(key("u1"), []byte(`{"skin":"chunxiao"}`))
	m, got := newTest(st)
	m.Load("u1")
	if !reflect.DeepEqual(*got, []Snapshot{want(SkinChunxiao, true, true, true)}) {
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
	if err := m.SetSkin(SkinChunxiao); err == nil {
		t.Fatal("failed save not reported")
	}
	if len(got) != 1 {
		t.Fatalf("published after a failed save: %+v", got)
	}
	if err := m.SetSkin(SkinChunxiao); err != nil || st.saves != 2 {
		t.Fatalf("retry: err=%v saves=%d", err, st.saves)
	}
	if !reflect.DeepEqual(got[len(got)-1], want(SkinChunxiao, true, true, true)) {
		t.Fatalf("after retry %+v", got[len(got)-1])
	}
	m2, got2 := newTest(st.Storage)
	m2.Load("u1")
	if !reflect.DeepEqual(*got2, []Snapshot{want(SkinChunxiao, true, true, true)}) {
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

// A file of a version that had the skin qingxi gives chunxiao and keeps the
// rest. Reading writes nothing; the next change saves the new id.
func TestGoneSkinIsReplaced(t *testing.T) {
	st := &failOnce{Storage: mock.NewStorage()}
	old := `{"skin":"qingxi","moveSound":false,"pieceVoice":true,"coordinates":false,"vibrate":false}`
	st.Storage.Save(key("u1"), []byte(old))
	st.Storage.Save(key("u2"), []byte(`{"skin":"pavilion","moveSound":false}`))
	var got []Snapshot
	m := New(st, func(s Snapshot) { got = append(got, s) })
	m.Load("u1")
	w := want(SkinChunxiao, false, true, false)
	w.Vibrate = false
	if !reflect.DeepEqual(got, []Snapshot{w}) {
		t.Fatalf("read %+v", got)
	}
	if data, _ := st.Storage.Load(key("u1")); st.saves != 0 || string(data) != old {
		t.Fatalf("reading wrote %d times: %s", st.saves, data)
	}
	if err := m.SetCoordinates(true); err != nil {
		t.Fatal(err)
	}
	if data, _ := st.Storage.Load(key("u1")); string(data) != `{"skin":"chunxiao","moveSound":false,"pieceVoice":true,"coordinates":true,"vibrate":false}` {
		t.Fatalf("saved %s", data)
	}
	m.Load("u2")
	if last := got[len(got)-1]; !reflect.DeepEqual(last, want(SkinPavilion, false, true, true)) {
		t.Fatalf("another account read %+v", last)
	}
	saves := st.saves
	if m.SetSkin(goneQingxi); st.saves != saves || got[len(got)-1].Skin != SkinPavilion {
		t.Fatal("the gone skin can be chosen")
	}
}

func TestGoneSkinInDamagedDataGivesDefaults(t *testing.T) {
	for _, data := range []string{`{"skin":"qingxi","moveSound":null}`, `{"skin":"qingxi","moveSound":1}`, `{"skin":"qingxi"`} {
		if got := decode([]byte(data)); got != defaults {
			t.Errorf("%s: %+v", data, got)
		}
	}
}
