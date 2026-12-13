package mode

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

func TestMode(t *testing.T) {
	var (
		snaps  []Snapshot
		toasts []string
		done   []func(error)
		out    any
	)
	m := New(Config{
		Do: func(method, path string, _ url.Values, _, o any, d func(error)) {
			if method+" "+path != "GET /v1/modes" {
				t.Errorf("request %s %s", method, path)
			}
			out, done = o, append(done, d)
		},
		Publish: func(s Snapshot) { snaps = append(snaps, s.Clone()) },
		Toast:   func(code string) { toasts = append(toasts, code) },
	})

	m.SetRatings(nil) // signed out from the start: nothing published
	if len(snaps) != 0 {
		t.Fatalf("snapshots %+v", snaps)
	}
	level := 7
	r := &protocol.Ratings{Xiangqi: protocol.Strength{Placed: true, PlacementGames: 5, Level: &level, Games: 9, Wins: 4, Draws: 2, Losses: 3}}
	m.SetRatings(r)
	level = 1 // the caller's value; the snapshot keeps its own
	if s := snaps[0]; *s.Ratings.Xiangqi.Level != 7 || s.Ratings.Xiangqi.Wins != 4 || s.Ratings.Jieqi.Placed || s.Loaded {
		t.Errorf("snapshot %+v", s)
	}

	m.Load()
	m.Load() // ignored: loading
	if len(done) != 1 {
		t.Fatalf("requests %d", len(done))
	}
	json.Unmarshal([]byte(`{"modes":[{"game":"jieqi","mode":"rated","baseMs":600000,"moveLimitMs":60000,"takeback":false}],
		"friend":{"baseMs":[300000],"moveLimitMs":[0]}}`), out)
	done[0](nil)
	want := []protocol.ModeRule{{Game: "jieqi", Mode: "rated", BaseMs: 600000, MoveLimitMs: 60000}}
	if s := snaps[len(snaps)-1]; !s.Loaded || !reflect.DeepEqual(s.Rules, want) || !reflect.DeepEqual(s.Friend, protocol.FriendOptions{BaseMs: []int64{300000}, MoveLimitMs: []int64{0}}) {
		t.Errorf("loaded %+v", s)
	}

	// Failures are toasts, except unauthorized, which the core handles.
	n := len(snaps)
	for _, err := range []error{&protocol.Error{Code: "rate-limited"}, errors.New("offline"), &protocol.Error{Code: "unauthorized"}} {
		m.Load()
		done[len(done)-1](err)
	}
	if !reflect.DeepEqual(toasts, []string{"rate-limited", "unavailable"}) || len(snaps) != n {
		t.Errorf("toasts %q, snapshots %d → %d", toasts, n, len(snaps))
	}

	m.SetRatings(nil)
	if s := snaps[len(snaps)-1]; s.Ratings != nil || !s.Loaded {
		t.Errorf("signed out: %+v", s)
	}
}
