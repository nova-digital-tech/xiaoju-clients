package core

import (
	"errors"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

func TestLocalGameThroughCore(t *testing.T) {
	c, _, _ := newTestCore(t)
	var snaps []local.Snapshot
	var notes []Notification
	c.Subscribe(listenerFunc{
		snap: func(s any) {
			if ls, ok := s.(local.Snapshot); ok {
				snaps = append(snaps, ls)
			}
		},
		note: func(n Notification) { notes = append(notes, n) },
	})
	if err := c.StartLocalGame(local.Config{Engine: [2]bool{false, true}, Level: local.LevelNovice, Handicap: []rules.Square{rules.NewSquare(4, 0)}}); !errors.Is(err, rules.ErrHandicapKing) {
		t.Fatal("king handicap accepted")
	}
	if err := c.StartLocalGame(local.Config{}); err != nil {
		t.Fatal(err)
	}
	m, _ := rules.ParseMove("h2e2")
	c.LocalTap(m.From)
	c.LocalTap(m.To)
	c.Sync()
	s := snaps[len(snaps)-1]
	if !s.Active || !s.Board.HasLast || s.Board.LastMove != m || !s.CanUndo {
		t.Fatalf("snapshot %+v", s.Board)
	}
	if len(notes) != 1 || notes[0] != (BoardEvent{BoardMove}) {
		t.Fatalf("notifications %v", notes)
	}
	c.CloseLocalGame()
	c.Sync()
	if snaps[len(snaps)-1].Active {
		t.Error("still active after close")
	}
}

type listenerFunc struct {
	snap func(any)
	note func(Notification)
}

func (l listenerFunc) Snapshot(s any)        { l.snap(s) }
func (l listenerFunc) Notify(n Notification) { l.note(n) }
