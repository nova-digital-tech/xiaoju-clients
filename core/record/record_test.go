package record

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// env is a records module on fake storage and a fake server.
type env struct {
	storage *mock.Storage
	m       *Records
	snap    Snapshot
	toasts  []string
	calls   []string       // "METHOD path?query body"
	replies map[string]any // "METHOD path" to a JSON reply or an error
	held    func()         // a reply held back by hold
	hold    bool
	// pages, when set, answers the list by its cursor, but fails at failCursor.
	pages      map[string]string
	failCursor string
}

func newEnv() *env {
	e := &env{storage: mock.NewStorage(), replies: map[string]any{}}
	e.m = New(Config{
		Storage: e.storage,
		Do:      e.do,
		Publish: func(s Snapshot) { e.snap = s },
		Toast:   func(code string) { e.toasts = append(e.toasts, code) },
	})
	return e
}

func (e *env) do(method, path string, q url.Values, in, out any, done func(error)) {
	call := method + " " + path
	if q != nil {
		call += "?" + q.Encode()
	}
	if in != nil {
		b, _ := json.Marshal(in)
		call += " " + string(b)
	}
	e.calls = append(e.calls, call)
	reply := func() {
		answer := e.replies[method+" "+path]
		if path == "/v1/records" && method == "GET" && e.pages != nil {
			answer = e.pages[q.Get("cursor")]
			if c := e.failCursor; c != "" && c == q.Get("cursor") {
				answer = errors.New("cut")
			}
		}
		switch r := answer.(type) {
		case string:
			if out != nil {
				json.Unmarshal([]byte(r), out)
			}
			done(nil)
		case error:
			done(r)
		default:
			done(errors.New("no route"))
		}
	}
	if e.hold {
		e.held = reply
		return
	}
	reply()
}

// game is a finished game against the computer played at time n.
func game(n int) Game {
	m, _ := rules.ParseMove("h2e2")
	st := rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonResign}
	in := Input(protocol.SourceComputer, rules.StartFEN, []rules.Move{m}, st, protocol.BySide[string]{Red: "me"}, int64(n))
	return Game{Side: "red", RecordInput: in}
}

func played(games []Game) (out []int64) {
	for _, g := range games {
		out = append(out, g.PlayedAt)
	}
	return out
}

func TestTwentyFirstGameDropsTheOldest(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	for n := 1; n <= 21; n++ {
		if err := e.m.Add(game(n)); err != nil {
			t.Fatal(err)
		}
	}
	if s := e.snap; s.Total != 20 || s.Pages != 2 || s.Page != 0 ||
		!reflect.DeepEqual(played(s.Games), []int64{21, 20, 19, 18, 17, 16, 15, 14, 13, 12}) {
		t.Fatalf("first page %+v of %d in %d pages", played(s.Games), s.Total, s.Pages)
	}
	e.m.Page(1)
	if got := played(e.snap.Games); !reflect.DeepEqual(got, []int64{11, 10, 9, 8, 7, 6, 5, 4, 3, 2}) {
		t.Fatalf("second page %v: game 1 must be gone", got)
	}
	e.m.Page(7)
	if e.snap.Page != 1 {
		t.Errorf("page %d, want it clamped to 1", e.snap.Page)
	}
	// A rebuilt module reads the same twenty back, IDs all different.
	m := New(Config{Storage: e.storage, Publish: func(s Snapshot) { e.snap = s }})
	m.Load("u_1", false)
	ids := map[int]bool{}
	for p := range 2 {
		m.Page(p)
		for _, g := range e.snap.Games {
			ids[g.ID] = true
		}
	}
	if e.snap.Total != 20 || len(ids) != 20 {
		t.Errorf("read back %d records with %d ids", e.snap.Total, len(ids))
	}
}

// The result of a game against the computer opens its replay by Local: the
// record of the game that ended last, and none when that game was not kept.
func TestLocalIsTheGameThatEndedLast(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	for n := 1; n <= 2; n++ {
		if err := e.m.Add(game(n)); err != nil {
			t.Fatal(err)
		}
		if g, ok := e.m.Find(e.snap.Local); !ok || g.PlayedAt != int64(n) {
			t.Fatalf("after game %d Local is record %d: %+v", n, e.snap.Local, g)
		}
	}
	online := game(3)
	online.GameID, online.Source = "g1", protocol.SourceFree
	if err := e.m.Add(online); err != nil {
		t.Fatal(err)
	}
	if g, _ := e.m.Find(e.snap.Local); g.PlayedAt != 2 {
		t.Errorf("an online game changed Local to %+v", g)
	}
	bad := game(4)
	bad.StartFEN = "x"
	if err := e.m.Add(bad); err == nil || e.snap.Local != 0 {
		t.Errorf("a game not kept: err %v, Local %d", err, e.snap.Local)
	}
}

func TestOnlyXiangqiGamesPlayedAgainstSomeoneAreKept(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	for _, src := range []string{protocol.SourceRated, protocol.SourceFree, protocol.SourceFriend, protocol.SourceComputer} {
		g := game(1)
		g.Source = src
		if err := e.m.Add(g); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
	sim := game(2)
	sim.Source = protocol.SourceSimulation
	if err := e.m.Add(sim); !errors.Is(err, ErrSource) {
		t.Errorf("simulated game: %v", err)
	}
	jieqi := game(3)
	jieqi.Source = protocol.SourceFree
	jieqi.StartFEN = "xxxxkxxxx/9/1x5x1/x1x1x1x1x/9/9/X1X1X1X1X/1X5X1/9/XXXXKXXXX w - - 0 1"
	if err := e.m.Add(jieqi); err == nil {
		t.Error("jieqi game kept")
	}
	if e.snap.Total != 4 {
		t.Errorf("%d records, want 4", e.snap.Total)
	}
}

func TestAnotherAccountsRecordsAreNotVisible(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.m.Add(game(1))
	e.m.Load("u_2", false)
	if e.snap.Total != 0 || len(e.snap.Games) != 0 {
		t.Fatalf("u_2 sees %+v", e.snap.Games)
	}
	e.m.Add(game(2))
	e.m.Load("", false) // signed out
	if e.snap.Total != 0 {
		t.Fatalf("signed out sees %d records", e.snap.Total)
	}
	if err := e.m.Add(game(3)); err != nil || e.snap.Total != 0 {
		t.Fatalf("a game was kept while signed out: %v", err)
	}
	e.m.Load("u_1", false)
	if got := played(e.snap.Games); !reflect.DeepEqual(got, []int64{1}) {
		t.Fatalf("u_1 sees %v", got)
	}
}

func TestCorruptFileGivesAnEmptyList(t *testing.T) {
	for _, data := range []string{"", "{", "null", "[]", `{"games":7}`, `{"next":"x","games":[]}`, `{"games":[null,{"moves":3}]}`, "\x00\xff"} {
		e := newEnv()
		e.storage.Save("records/u_1", []byte(data))
		e.m.Load("u_1", false)
		if e.snap.Total != 0 || len(e.snap.Games) != 0 {
			t.Errorf("%q: %d records", data, e.snap.Total)
		}
		// The next game replaces the unreadable file.
		if err := e.m.Add(game(1)); err != nil || e.snap.Total != 1 {
			t.Errorf("%q: add after corrupt file: %v, %d records", data, err, e.snap.Total)
		}
	}
}

func TestGuestRecordsMoveIntoTheFormalAccount(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.m.Add(game(10))
	e.m.Load("g_1", true)
	e.m.Add(game(5))
	e.m.Add(game(20))
	// The guest account expired and a new one took its place: same records.
	e.m.Load("g_2", true)
	if got := played(e.snap.Games); !reflect.DeepEqual(got, []int64{20, 5}) {
		t.Fatalf("new guest sees %v", got)
	}
	e.m.Load("u_1", false) // the guest logs in
	if got := played(e.snap.Games); !reflect.DeepEqual(got, []int64{20, 10, 5}) {
		t.Fatalf("after log-in %v", got)
	}
	ids := map[int]bool{}
	for _, g := range e.snap.Games {
		ids[g.ID] = true
	}
	if len(ids) != 3 {
		t.Errorf("ids not unique: %v", ids)
	}
	e.m.Load("", false)
	e.m.Load("g_2", true)
	if e.snap.Total != 0 {
		t.Errorf("the guest still has %d records", e.snap.Total)
	}
	// Signed out in between, a formal account takes nothing from the guest.
	e.m.Add(game(30))
	e.m.Load("", false)
	e.m.Load("u_2", false)
	if e.snap.Total != 0 {
		t.Errorf("u_2 took %d guest records", e.snap.Total)
	}
}

func TestGuestSavingGetsTheLoginPrompt(t *testing.T) {
	e := newEnv()
	e.m.Load("g_1", true)
	e.m.Add(game(1))
	id := e.snap.Games[0].ID
	for _, f := range []func(){
		func() { e.m.SaveLocal(id, "a") },
		func() { e.m.Save(game(2).RecordInput, nil) },
		e.m.List,
		func() { e.m.Open("r1", nil) },
		func() { e.m.Rename("r1", "b") },
		func() { e.m.Delete("r1") },
	} {
		e.toasts = nil
		f()
		if !reflect.DeepEqual(e.toasts, []string{protocol.CodeRegisteredOnly}) {
			t.Errorf("toasts %v", e.toasts)
		}
	}
	if len(e.calls) != 0 || e.snap.Busy {
		t.Errorf("a guest's request was sent: %v", e.calls)
	}
}

func saved(id, name string, savedAt int) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"source":"computer","result":{"winner":"red","reason":"resign"},
		"players":{"red":"me","black":""},"playedAt":1,"savedAt":%d,"startFen":%q,"moves":["h2e2"]}`, id, name, savedAt, rules.StartFEN)
}

func names(items []protocol.RecordSummary) (out []string) {
	for _, r := range items {
		out = append(out, r.ID+"="+r.Name)
	}
	return out
}

// The number for the home page is fetched quietly, once.
func TestCount(t *testing.T) {
	e := newEnv()
	e.m.Load("g_1", true)
	e.m.Count()
	e.m.Load("", false)
	e.m.Count()
	if len(e.calls) != 0 {
		t.Fatalf("no account, calls %v", e.calls)
	}
	e.m.Load("u_1", false)
	e.replies["GET /v1/records"] = &protocol.Error{Code: protocol.CodeUnavailable}
	e.m.Count()
	if e.snap.Listed || e.snap.ListFailed || e.snap.Busy || len(e.toasts) != 0 {
		t.Fatalf("failed: %+v, toasts %v", e.snap, e.toasts)
	}
	e.replies["GET /v1/records"] = `{"items":[` + saved("r1", "one", 1) + `],"nextCursor":null}`
	e.hold = true
	e.m.Count()
	e.m.Count()
	if len(e.calls) != 2 || e.snap.Busy {
		t.Fatalf("under way: calls %v, %+v", e.calls, e.snap)
	}
	e.held()
	e.m.Count()
	if !e.snap.Listed || e.snap.More || len(e.snap.Saved) != 1 || len(e.calls) != 2 {
		t.Fatalf("counted: %+v, calls %v", e.snap, e.calls)
	}
	// An answer for the account before is dropped.
	e.m.Load("u_2", false)
	e.m.Count()
	e.m.Load("u_3", false)
	e.held()
	if e.snap.Listed || len(e.snap.Saved) != 0 {
		t.Fatalf("another account's games: %+v", e.snap)
	}
}

func TestSavedGames(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.m.Add(game(1))

	// List, then the next page by its cursor.
	e.replies["GET /v1/records"] = `{"items":[` + saved("r2", "two", 2) + `],"nextCursor":"c1"}`
	e.hold = true
	e.m.List()
	e.held()
	if !e.snap.More || e.snap.Busy || !reflect.DeepEqual(names(e.snap.Saved), []string{"r2=two"}) {
		t.Fatalf("first page %+v", e.snap)
	}
	// A game twice, as after one saved between the two pages, is shown once.
	e.replies["GET /v1/records"] = `{"items":[` + saved("r2", "two", 2) + "," + saved("r1", "one", 1) + `],"nextCursor":null}`
	e.hold = false
	e.held()
	if e.snap.More || !reflect.DeepEqual(names(e.snap.Saved), []string{"r2=two", "r1=one"}) {
		t.Fatalf("second page %+v", e.snap)
	}
	if e.calls[1] != "GET /v1/records?cursor=c1&limit=50" {
		t.Errorf("next page asked with %q", e.calls[1])
	}
	e.m.More() // no further page: nothing is sent
	if len(e.calls) != 2 {
		t.Errorf("calls %v", e.calls)
	}

	// Save from a local record: the request carries the whole game.
	e.replies["POST /v1/records"] = saved("r3", "my game", 3)
	e.m.SaveLocal(e.snap.Games[0].ID, "my game")
	want := `POST /v1/records {"name":"my game","source":"computer","startFen":"` + rules.StartFEN +
		`","moves":["h2e2"],"result":{"winner":"red","reason":"resign"},"players":{"red":"me","black":""},"playedAt":1}`
	if e.calls[2] != want {
		t.Errorf("save sent\n%s\nwant\n%s", e.calls[2], want)
	}
	if e.snap.SavedID != "r3" || names(e.snap.Saved)[0] != "r3=my game" {
		t.Fatalf("after save %+v", e.snap)
	}

	// A failed save: its code as a toast, nothing marked saved, and it can be tried again.
	e.replies["POST /v1/records"] = &protocol.Error{Code: "record-quota-full"}
	e.m.Save(game(2).RecordInput, nil)
	if e.snap.SavedID != "" || e.snap.Busy || !reflect.DeepEqual(e.toasts, []string{"record-quota-full"}) || len(e.snap.Saved) != 3 {
		t.Fatalf("after failed save %+v, toasts %v", e.snap, e.toasts)
	}
	e.replies["POST /v1/records"] = saved("r4", "", 4)
	e.m.Save(protocol.RecordInput{Name: "again", Source: protocol.SourceSimulation, StartFEN: rules.StartFEN}, nil)
	if e.snap.SavedID != "r4" {
		t.Fatalf("retry %+v", e.snap)
	}
	if got := e.calls[len(e.calls)-1]; !json.Valid([]byte(got[len("POST /v1/records "):])) || !strings.Contains(got, `"moves":[]`) {
		t.Errorf("a game without moves sent as %s", got)
	}

	// Detail, rename, delete.
	e.replies["GET /v1/records/r3"] = saved("r3", "my game", 3)
	e.m.Open("r3", nil)
	if d := e.snap.Detail; d == nil || d.StartFEN != rules.StartFEN || !reflect.DeepEqual(d.Moves, []string{"h2e2"}) || d.ID != "r3" {
		t.Fatalf("detail %+v", e.snap.Detail)
	}
	e.replies["PATCH /v1/records/r3"] = saved("r3", "renamed", 3)
	e.m.Rename("r3", "renamed")
	if got := e.calls[len(e.calls)-1]; got != `PATCH /v1/records/r3 {"name":"renamed"}` {
		t.Errorf("rename sent %s", got)
	}
	if e.snap.Detail.Name != "renamed" || names(e.snap.Saved)[1] != "r3=renamed" {
		t.Fatalf("after rename %+v", e.snap)
	}
	e.replies["DELETE /v1/records/r3"] = &protocol.Error{Code: "not-found"}
	e.m.Delete("r3")
	if e.snap.Detail == nil || len(e.snap.Saved) != 4 || e.toasts[len(e.toasts)-1] != "not-found" {
		t.Fatalf("after failed delete %+v", e.snap)
	}
	e.replies["DELETE /v1/records/r3"] = ""
	e.m.Delete("r3")
	if e.snap.Detail != nil || !reflect.DeepEqual(names(e.snap.Saved), []string{"r4=", "r2=two", "r1=one"}) {
		t.Fatalf("after delete %+v", e.snap)
	}

	// A request that never got an answer is shown as unavailable.
	e.m.Open("nowhere", nil)
	if e.snap.OpenFailed != "nowhere" || e.snap.Busy {
		t.Errorf("after a failed open %+v", e.snap)
	}
	e.replies["GET /v1/records/r1"] = saved("r1", "one", 1)
	e.m.Open("r1", func(protocol.Record) bool { return false })
	if e.snap.OpenFailed != "r1" || e.snap.Detail != nil {
		t.Errorf("a game that cannot be shown: %+v", e.snap)
	}
	e.m.Open("r1", nil)
	if e.snap.OpenFailed != "" || e.snap.Detail == nil {
		t.Errorf("after opening r1 %+v", e.snap)
	}
	e.m.Open("nowhere", nil)
	if e.toasts[len(e.toasts)-1] != protocol.CodeUnavailable {
		t.Errorf("toasts %v", e.toasts)
	}
}

func TestReplyAfterAccountChangeIsDropped(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.replies["GET /v1/records"] = `{"items":[` + saved("r1", "one", 1) + `],"nextCursor":null}`
	e.hold = true
	e.m.List()
	if !e.snap.Busy {
		t.Fatal("not busy while the request is under way")
	}
	e.m.Open("r1", nil) // waits for the list, and is dropped with its account
	if len(e.calls) != 1 {
		t.Fatalf("calls %v", e.calls)
	}
	e.m.Load("u_2", false)
	e.held()
	if len(e.snap.Saved) != 0 || e.snap.Busy {
		t.Errorf("u_2 got u_1's saved games: %+v", e.snap)
	}
}

// A saved game opened while the next page loads is fetched once the page has
// arrived.
func TestOpenWaitsForTheRequestUnderWay(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.replies["GET /v1/records"] = `{"items":[` + saved("r1", "one", 1) + `],"nextCursor":null}`
	e.replies["GET /v1/records/r1"] = saved("r1", "one", 1)
	e.hold = true
	e.m.List()
	var got []string
	e.m.Open("r1", func(r protocol.Record) bool { got = r.Moves; return true })
	e.m.Open("r1", func(r protocol.Record) bool { got = r.Moves; return true }) // replaces the one waiting
	if len(e.calls) != 1 {
		t.Fatalf("calls %v", e.calls)
	}
	e.hold = false
	e.held()
	if len(e.calls) != 2 || e.snap.Detail == nil || e.snap.Detail.ID != "r1" || !reflect.DeepEqual(got, []string{"h2e2"}) || e.snap.Busy {
		t.Fatalf("calls %v, detail %+v, moves %v", e.calls, e.snap.Detail, got)
	}
}

// A first page that failed is told apart from an empty list until a retry
// succeeds.
func TestListFailure(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.replies["GET /v1/records"] = &protocol.Error{Code: protocol.CodeUnavailable}
	e.m.List()
	if !e.snap.ListFailed || e.snap.Busy || len(e.snap.Saved) != 0 {
		t.Fatalf("after failure %+v", e.snap)
	}
	e.replies["GET /v1/records"] = `{"items":[` + saved("r1", "one", 1) + `],"nextCursor":null}`
	e.m.List()
	if e.snap.ListFailed || len(e.snap.Saved) != 1 {
		t.Fatalf("after retry %+v", e.snap)
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.m.Add(game(1))
	e.snap.Games[0].Moves[0] = "zzzz"
	*e.snap.Games[0].Result.Winner = "black"
	e.m.Page(0)
	if g := e.snap.Games[0]; g.Moves[0] != "h2e2" || *g.Result.Winner != "red" {
		t.Errorf("the module's data changed: %+v", g)
	}
}

func TestInputAndParseMoves(t *testing.T) {
	in := Input(protocol.SourceFree, rules.StartFEN, nil, rules.Status{Over: true, Drawn: true, Reason: rules.ReasonRepetition}, protocol.BySide[string]{}, 0)
	if in.Result.Winner != nil || *in.Result.Reason != "repetition" || in.Moves == nil {
		t.Errorf("draw %+v", in)
	}
	in = Input(protocol.SourceSimulation, rules.StartFEN, nil, rules.Status{}, protocol.BySide[string]{}, 0)
	if in.Result.Winner != nil || in.Result.Reason != nil {
		t.Errorf("unfinished %+v", in.Result)
	}
	if ms, err := ParseMoves([]string{"h2e2", "h9g7"}); err != nil || len(ms) != 2 || ms[0].String() != "h2e2" {
		t.Errorf("moves %v %v", ms, err)
	}
	if _, err := ParseMoves([]string{"h2e2", "nope"}); err == nil {
		t.Error("bad move accepted")
	}
}

// A record written before the rating change was kept loads without one.
func TestRecordWithoutRatingChangeLoads(t *testing.T) {
	e := newEnv()
	old := `{"next":2,"games":[{"id":1,"side":"red","gameId":"g_1","name":"","source":"rated","startFen":"` + rules.StartFEN + `","moves":["h2e2"],"result":{},"players":{"red":"a","black":"b"},"playedAt":5}]}`
	if err := e.storage.Save("records/u_1", []byte(old)); err != nil {
		t.Fatal(err)
	}
	e.m.Load("u_1", false)
	if e.snap.Total != 1 || e.snap.Games[0].RatingChange != nil || e.snap.Games[0].GameID != "g_1" {
		t.Fatalf("records %+v", e.snap.Games)
	}
}

// A first page asked while a save is under way waits for it, then is fetched
// and replaces Saved, whether the save worked or not.
// A save ignored because another request is under way must not find the id of an earlier
// save once that request ends: the page would say the game is kept.
func TestSaveIgnored(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	e.replies["POST /v1/records"] = saved("r1", "one", 1)
	e.m.Save(game(1).RecordInput, nil)
	if e.snap.SavedID != "r1" {
		t.Fatalf("after the first save %+v", e.snap)
	}
	e.replies["GET /v1/records"] = `{"items":[` + saved("r1", "one", 1) + `],"nextCursor":null}`
	e.hold = true
	e.m.List()
	e.m.Save(game(2).RecordInput, nil)
	e.held()
	if e.snap.Busy || e.snap.SavedID != "" || len(e.calls) != 2 {
		t.Fatalf("after the ignored save %+v, calls %v", e.snap, e.calls)
	}
}

func TestListWaitsForSave(t *testing.T) {
	for _, saveOK := range []bool{true, false} {
		e := newEnv()
		e.m.Load("u_1", false)
		if saveOK {
			e.replies["POST /v1/records"] = saved("r3", "new", 3)
		} else {
			e.replies["POST /v1/records"] = &protocol.Error{Code: protocol.CodeUnavailable}
		}
		e.replies["GET /v1/records"] = `{"items":[` + saved("r2", "two", 2) + `,` + saved("r1", "one", 1) + `],"nextCursor":null}`
		e.hold = true
		e.m.Save(game(1).RecordInput, nil)
		e.m.List()
		if len(e.calls) != 1 || !e.snap.Listing {
			t.Fatalf("save %v: calls %v, snap %+v", saveOK, e.calls, e.snap)
		}
		e.held() // the save answers; the list request goes out and is held
		if len(e.calls) != 2 || !strings.HasPrefix(e.calls[1], "GET /v1/records") || !e.snap.Listing || !e.snap.Busy {
			t.Fatalf("save %v: calls %v, snap %+v", saveOK, e.calls, e.snap)
		}
		e.held()
		var names []string
		for _, s := range e.snap.Saved {
			names = append(names, s.Name)
		}
		if e.snap.Listing || e.snap.ListFailed || e.snap.Busy || !reflect.DeepEqual(names, []string{"two", "one"}) {
			t.Fatalf("save %v: saved %v, snap %+v", saveOK, names, e.snap)
		}
	}
}

// After a reconnect the finished game comes before game-end, which brings the rating
// change: the record kept without it gets the change, once, and is not kept twice.
func TestRatingChangeAddedToKeptGame(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	g := game(1)
	g.Source, g.GameID = protocol.SourceRated, "g_1"
	if err := e.m.Add(g); err != nil {
		t.Fatal(err)
	}
	d := 12
	g.RatingChange = &d
	if err := e.m.Add(g); err != nil {
		t.Fatal(err)
	}
	other := -3
	g.RatingChange = &other
	_ = e.m.Add(g) // a change already kept is not replaced
	if e.snap.Total != 1 || e.snap.Games[0].RatingChange == nil || *e.snap.Games[0].RatingChange != 12 {
		t.Fatalf("records %+v", e.snap.Games)
	}
	if e.snap.Online["g_1"] != e.snap.Games[0].ID { // the online game's record, for 复盘
		t.Errorf("online %v", e.snap.Online)
	}
	e.m.Load("u_1", false) // and it is on disk
	if e.snap.Games[0].RatingChange == nil || *e.snap.Games[0].RatingChange != 12 {
		t.Fatal("the rating change was not written")
	}
}

// flakyLoad fails Load while fail is set, as a file held by another program.
type flakyLoad struct {
	*mock.Storage
	fail bool
}

func (s *flakyLoad) Load(key string) ([]byte, error) {
	if s.fail {
		return nil, errors.New("sharing violation")
	}
	return s.Storage.Load(key)
}

// A failed read of the records file writes nothing over it: the next game is
// kept once the file can be read again, with the records it held.
func TestFailedReadKeepsRecords(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	for i := range 3 {
		if err := e.m.Add(game(i)); err != nil {
			t.Fatal(err)
		}
	}
	st := &flakyLoad{Storage: e.storage, fail: true}
	m := New(Config{Storage: st, Publish: func(Snapshot) {}})
	m.Load("u_1", false)
	if err := m.Add(game(3)); err == nil {
		t.Fatal("a game was kept while the file could not be read")
	}
	st.fail = false
	if err := m.Add(game(3)); err != nil {
		t.Fatal(err)
	}
	m.Load("u_1", false)
	if len(m.games) != 4 {
		t.Fatalf("%d records, want the 3 before and the new one", len(m.games))
	}
}

// A file that cannot be read is put aside before the next game takes its place, and
// nothing is written while that fails.
func TestCorruptFileKept(t *testing.T) {
	e := newEnv()
	const bad = `{"next":3,"games":[{"id":"two"}]}`
	_ = e.storage.Save("records/u_1", []byte(bad))
	full := &fullStorage{Storage: e.storage, full: true}
	e.m.cfg.Storage = full
	e.m.Load("u_1", false)
	g := Game{Side: "red", RecordInput: protocol.RecordInput{Source: protocol.SourceComputer, StartFEN: rules.StartFEN, Moves: []string{"h2e2"}}}
	if e.m.Add(g) == nil {
		t.Fatal("added with the old file not put aside")
	}
	if d, _ := e.storage.Load("records/u_1"); string(d) != bad {
		t.Fatalf("the file is now %s", d)
	}
	full.full = false
	if err := e.m.Add(g); err != nil || e.snap.Total != 1 {
		t.Fatalf("add: %v, %d records", err, e.snap.Total)
	}
	if d, _ := e.storage.Load("records/u_1-bad"); string(d) != bad {
		t.Fatalf("put aside: %s", d)
	}
}

type fullStorage struct {
	*mock.Storage
	full bool
}

func (s *fullStorage) Save(key string, data []byte) error {
	if s.full {
		return errors.New("full")
	}
	return s.Storage.Save(key, data)
}

// The texts of an imported file are cut to what the server takes.
func TestFit(t *testing.T) {
	in := protocol.RecordInput{Name: strings.Repeat("棋", 51), Players: protocol.BySide[string]{Red: strings.Repeat("友", 21), Black: "对手"}}
	in = fit(in)
	if in.Name != strings.Repeat("棋", 50) || in.Players.Red != strings.Repeat("友", 20) || in.Players.Black != "对手" {
		t.Errorf("%+v", in)
	}
}
