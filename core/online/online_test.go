package online

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// The check values of spec/ws-examples.json are those of ws.md 5.4.
func TestDigestMatchesExamples(t *testing.T) {
	data, err := os.ReadFile("../../spec/ws-examples.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Examples []struct{ Message json.RawMessage }
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	fens := map[string]string{} // game id and seq to the position
	key := func(id string, seq int) string { return id + "|" + string(rune('0'+seq)) }
	checked, ends := 0, 0
	for _, e := range file.Examples {
		h, _ := decode[protocol.Head](e.Message)
		switch h.Type {
		case protocol.TypeGame, protocol.TypeGameStart:
			m, _ := decode[protocol.GameMsg](e.Message)
			g := m.Game
			fens[key(g.GameID, g.Seq)] = g.Fen
			if got := protocol.Digest(g.GameID, g.Seq, g.Fen, g.Status); got != g.Digest {
				t.Errorf("%s %s seq %d: digest %s, want %s", h.Type, g.GameID, g.Seq, got, g.Digest)
			}
			checked++
		case protocol.TypeGameEnd:
			m, _ := decode[protocol.GameEnd](e.Message)
			fen, ok := fens[key(m.GameID, m.Seq)]
			if !ok {
				continue // no example gives the position it ended in
			}
			if got := protocol.Digest(m.GameID, m.Seq, fen, protocol.Status{Over: true, Winner: m.Winner, Reason: &m.Reason}); got != m.Digest {
				t.Errorf("game-end %s: digest %s, want %s", m.GameID, got, m.Digest)
			}
			ends++
		}
	}
	if checked < 4 || ends == 0 {
		t.Fatalf("only %d games and %d game-ends checked", checked, ends)
	}
}
