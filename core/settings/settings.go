// Package settings holds the board preferences: the skin, the move sound and
// the board coordinates. They are kept per account in plain storage. The
// interface language is not here; the UI keeps it.
package settings

import (
	"encoding/json"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Skin is one entry of the skin catalogue. The UI looks up its appearance by ID.
type Skin struct {
	ID   string
	Name string // the 简体 name; the UI may translate it by ID
}

// Skin ids. They are stored, so they never change.
const (
	SkinPavilion = "pavilion" // 山亭夜弈, the default
	SkinChunxiao = "chunxiao" // 海棠春晓
)

// goneQingxi is the id of a skin no longer in the catalogue, which 海棠春晓
// replaced. It is only read from what earlier versions stored.
const goneQingxi = "qingxi"

// Catalogue lists the skins in display order (product doc, 棋盘皮肤).
var Catalogue = []Skin{
	{SkinPavilion, "山亭夜弈"},
	{SkinChunxiao, "海棠春晓"},
}

// DefaultSkin is the skin of an account that has chosen none.
const DefaultSkin = SkinPavilion

// Snapshot is what the settings module publishes.
type Snapshot struct {
	Skins       []Skin // the catalogue
	DefaultSkin string
	Skin        string // the chosen skin
	MoveSound   bool
	PieceVoice  bool // a voice calls each move (棋子语音); heard only with MoveSound on
	Coordinates bool // board coordinates (路标) shown
	Vibrate     bool // a phone vibrates at the board's hints (振动)
}

func (s Snapshot) Clone() Snapshot {
	s.Skins = slices.Clone(s.Skins)
	return s
}

// stored is the form saved in storage.
type stored struct {
	Skin        string `json:"skin"`
	MoveSound   bool   `json:"moveSound"`
	PieceVoice  bool   `json:"pieceVoice"`
	Coordinates bool   `json:"coordinates"`
	Vibrate     bool   `json:"vibrate"`
}

var defaults = stored{Skin: DefaultSkin, MoveSound: true, PieceVoice: true, Coordinates: true, Vibrate: true}

// Settings is the settings module. Its methods run on the core's queue.
type Settings struct {
	storage platform.Storage
	publish func(Snapshot)
	account string
	cur     stored
}

// New creates the module; it publishes nothing until Load.
func New(storage platform.Storage, publish func(Snapshot)) *Settings {
	return &Settings{storage: storage, publish: publish, cur: defaults}
}

func key(account string) string { return "settings/" + account }

// Load switches to account's settings and publishes them. Missing or
// unreadable stored content gives the defaults.
func (m *Settings) Load(account string) {
	m.account, m.cur = account, defaults
	if data, err := m.storage.Load(key(account)); err == nil {
		m.cur = decode(data)
	}
	m.publish(m.snapshot())
}

// decode reads stored content. Anything unreadable gives the defaults; fields
// left out keep their defaults, but a field present as null is unreadable.
func decode(data []byte) stored {
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil || raw == nil {
		return defaults
	}
	for _, v := range raw {
		if string(v) == "null" {
			return defaults
		}
	}
	s := defaults
	if json.Unmarshal(data, &s) != nil {
		return defaults
	}
	if s.Skin == goneQingxi {
		s.Skin = SkinChunxiao
	}
	if !known(s.Skin) {
		return defaults
	}
	return s
}

// SetSkin chooses a skin; an id not in the catalogue is ignored.
func (m *Settings) SetSkin(id string) error {
	if !known(id) {
		return nil
	}
	return m.change(func(s *stored) { s.Skin = id })
}

func (m *Settings) SetMoveSound(on bool) error {
	return m.change(func(s *stored) { s.MoveSound = on })
}

func (m *Settings) SetPieceVoice(on bool) error {
	return m.change(func(s *stored) { s.PieceVoice = on })
}

func (m *Settings) SetVibrate(on bool) error {
	return m.change(func(s *stored) { s.Vibrate = on })
}

func (m *Settings) SetCoordinates(on bool) error {
	return m.change(func(s *stored) { s.Coordinates = on })
}

// change applies f, saves, then publishes. If the save fails nothing changes
// and the error is returned, so the same change can be tried again. Before
// Load there is no account to save for, and the change is ignored.
func (m *Settings) change(f func(*stored)) error {
	if m.account == "" {
		return nil
	}
	next := m.cur
	f(&next)
	if next == m.cur {
		return nil
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err := m.storage.Save(key(m.account), data); err != nil {
		return err
	}
	m.cur = next
	m.publish(m.snapshot())
	return nil
}

func (m *Settings) snapshot() Snapshot {
	return Snapshot{
		Skins:       slices.Clone(Catalogue),
		DefaultSkin: DefaultSkin,
		Skin:        m.cur.Skin,
		MoveSound:   m.cur.MoveSound,
		PieceVoice:  m.cur.PieceVoice,
		Coordinates: m.cur.Coordinates,
		Vibrate:     m.cur.Vibrate,
	}
}

func known(id string) bool {
	return slices.ContainsFunc(Catalogue, func(s Skin) bool { return s.ID == id })
}
