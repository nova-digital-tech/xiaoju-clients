package record

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// library is an account with n saved games on pages of two, r1 the newest,
// whose games differ by their first move.
func library(n int) *env {
	e := newEnv()
	e.m.Load("u_1", false)
	e.pages = map[string]string{}
	cursor := ""
	for i := 1; i <= n; i += 2 {
		var items []string
		for k := i; k <= min(i+1, n); k++ {
			id := fmt.Sprint("r", k)
			items = append(items, saved(id, fmt.Sprint("局", k), k))
			e.replies["GET /v1/records/"+id] = strings.Replace(saved(id, fmt.Sprint("局", k), k), `"h2e2"`, fmt.Sprintf(`"h2%c2"`, 'c'+k%5), 1)
		}
		next, end := fmt.Sprintf(`"c%d"`, i), "null"
		if i+1 < n {
			end = next
		}
		e.pages[cursor] = `{"items":[` + strings.Join(items, ",") + `],"nextCursor":` + end + `}`
		cursor = fmt.Sprint("c", i)
	}
	return e
}

func ids(s []protocol.RecordSummary) (out []string) {
	for _, r := range s {
		out = append(out, r.ID)
	}
	return out
}

func TestListTakesEveryPage(t *testing.T) {
	e := library(5)
	e.failCursor = "c3"
	e.m.List()
	if got := ids(e.snap.Saved); !slices.Equal(got, []string{"r1", "r2", "r3", "r4"}) || !e.snap.More || !e.snap.MoreFailed || e.snap.Busy {
		t.Fatalf("after a page that failed: %v %+v", got, e.snap)
	}
	e.failCursor = ""
	e.m.More()
	if got := ids(e.snap.Saved); len(got) != 5 || e.snap.More || e.snap.MoreFailed {
		t.Fatalf("tried again: %v", got)
	}
}

// A page asked before a game was deleted, or before the list was asked anew,
// brings neither back.
func TestStalePage(t *testing.T) {
	e := library(3)
	e.hold = true
	e.m.List()
	e.held() // the first page; the second is held
	second := e.held
	e.hold = false
	e.replies["DELETE /v1/records/r3"] = ""
	e.m.Delete("r3")
	second()
	if got := ids(e.snap.Saved); !slices.Equal(got, []string{"r1", "r2"}) {
		t.Errorf("a deleted game is back: %v", got)
	}

	e = library(3)
	e.hold = true
	e.m.List()
	e.held()
	second = e.held
	e.hold = false
	e.m.List()
	second()
	if got := ids(e.snap.Saved); !slices.Equal(got, []string{"r1", "r2", "r3"}) {
		t.Errorf("two lists at once: %v", got)
	}
}

// Every game is in the file, in the order asked for, and reads back; one
// that cannot be had makes no file, and trying again reads only that one.
func TestExportGames(t *testing.T) {
	e := library(5)
	e.m.List()
	good := e.replies["GET /v1/records/r4"]
	e.replies["GET /v1/records/r4"] = errors.New("cut")
	all := []string{"r1", "r2", "r3", "r4", "r5"}
	e.m.ExportGames(1, all)
	if j := e.snap.Job; !j.Failed || j.Running || j.Data != nil {
		t.Fatalf("a game missing: %+v", j)
	}
	e.replies["GET /v1/records/r4"] = good
	e.calls = nil
	e.m.ExportGames(1, all)
	j := e.snap.Job
	if j.Failed || j.Done != 5 || j.Total != 5 {
		t.Fatalf("tried again: %+v", j)
	}
	if slices.Contains(e.calls, "GET /v1/records/r1") || !slices.Contains(e.calls, "GET /v1/records/r4") {
		t.Errorf("read again %v", e.calls)
	}
	games, err := Import("a.pgn", j.Data)
	if err != nil || len(games) != 5 {
		t.Fatalf("%d games, %v", len(games), err)
	}
	for i, g := range games {
		want := fmt.Sprintf("h2%c2", 'c'+(i+1)%5)
		if g.Err != nil || g.Name != fmt.Sprint("局", i+1) || g.StartFEN != rules.StartFEN || !slices.Equal(g.Moves, []string{want}) || *g.Result.Winner != "red" {
			t.Errorf("game %d: %+v", i+1, g)
		}
	}
	if strings.Contains(string(j.Data), "\r\n\r\n\r\n") || strings.Count(string(j.Data), "[Game ") != 5 {
		t.Errorf("not one blank line between games:\n%s", j.Data)
	}
	if e.snap.Plies["r3"] != 1 {
		t.Error("the moves read are not told")
	}

	// A game the list no longer has is not left out silently.
	e.m.ExportGames(1, []string{"r1", "gone"})
	if j := e.snap.Job; !j.Failed || j.Data != nil {
		t.Errorf("exported without it: %+v", j)
	}
	e.m.StopJob()
	if e.snap.Job.Kind != JobNone {
		t.Error("the job stays")
	}
}

// Games are the same by start, side and moves, on every page and in the file
// itself; a name alone says nothing.
func TestCheckGames(t *testing.T) {
	e := library(5)
	in := func(name, start string, moves ...string) protocol.RecordInput {
		return protocol.RecordInput{Name: name, StartFEN: start, Moves: moves}
	}
	black := strings.Replace(rules.StartFEN, " w ", " b ", 1)
	games := []protocol.RecordInput{
		in("别名", strings.Replace(rules.StartFEN, "0 1", "4 9", 1), "h2c2"), // r5, on the last page
		in("局1", rules.StartFEN, "a0a1"),
		in("新", rules.StartFEN, "a0a1"),
		in("黑先", black, "h2c2"),
		in("空", rules.StartFEN),
	}
	e.failCursor = "c3"
	e.m.List()
	e.m.CheckGames(1, games)
	if !e.snap.Job.Failed || e.snap.Job.Duplicate != nil {
		t.Fatalf("checked against part of the list: %+v", e.snap.Job)
	}
	e.failCursor = ""
	e.m.CheckGames(1, games)
	if j := e.snap.Job; j.Failed || j.Running || !slices.Equal(j.Duplicate, []bool{true, false, true, false, false}) {
		t.Fatalf("%+v", j)
	}
	// One deleted elsewhere is no duplicate and no failure.
	e = library(1)
	e.m.List()
	e.replies["GET /v1/records/r1"] = &protocol.Error{Code: "not-found"}
	e.m.CheckGames(1, games[:1])
	if j := e.snap.Job; j.Failed || !slices.Equal(j.Duplicate, []bool{false}) || len(e.snap.Saved) != 0 {
		t.Errorf("%+v, saved %v", j, e.snap.Saved)
	}
}

// Games are saved one at a time; one refused leaves the others, a stop leaves
// the rest, and another account hears of nothing.
func TestSaveGames(t *testing.T) {
	e := newEnv()
	e.m.Load("u_1", false)
	games := []protocol.RecordInput{game(1).RecordInput, game(2).RecordInput, game(3).RecordInput}
	e.hold = true
	e.m.SaveGames(1, games)
	e.m.SaveGames(1, games) // pressed twice
	if len(e.calls) != 1 {
		t.Fatalf("calls %v", e.calls)
	}
	answer := func(r any) { e.replies["POST /v1/records"] = r; e.held() }
	answer(saved("a", "一", 1))
	answer(errors.New("cut"))
	if j := e.snap.Job; !j.Running || j.Done != 2 {
		t.Fatalf("%+v", j)
	}
	answer(saved("c", "三", 3))
	if j := e.snap.Job; j.Running || !slices.Equal(j.Saved, []bool{true, false, true}) || !slices.Equal(ids(e.snap.Saved), []string{"c", "a"}) || len(e.toasts) > 0 {
		t.Fatalf("%+v, saved %v, toasts %v", j, e.snap.Saved, e.toasts)
	}

	e.calls = nil
	e.m.SaveGames(1, games)
	e.m.StopJob()
	answer(saved("d", "一", 1))
	if j := e.snap.Job; j.Running || j.Done != 1 || !slices.Equal(j.Saved, []bool{true, false, false}) || len(e.calls) != 1 {
		t.Fatalf("stopped: %+v, calls %v", j, e.calls)
	}

	// Work asked for while the last game is still being saved waits for it.
	e.m.SaveGames(2, games)
	e.m.StopJob()
	e.m.SaveGames(3, games[:1])
	e.calls = nil
	answer(saved("f", "一", 1))
	answer(saved("g", "一", 1))
	if j := e.snap.Job; j.Tag != 3 || j.Running || j.Done != 1 || len(e.calls) != 1 {
		t.Fatalf("after a stop: %+v, calls %v", j, e.calls)
	}

	e.m.SaveGames(1, games)
	e.m.Load("u_2", false)
	e.calls = nil
	answer(saved("e", "一", 1))
	if len(e.calls) > 0 || len(e.snap.Saved) > 0 || e.snap.Job.Kind != JobNone {
		t.Errorf("after another account: calls %v, %+v", e.calls, e.snap)
	}

	e.m.Load("g_1", true)
	e.m.SaveGames(1, games)
	if len(e.calls) > 0 || !slices.Equal(e.toasts, []string{protocol.CodeRegisteredOnly}) {
		t.Errorf("a guest: calls %v, toasts %v", e.calls, e.toasts)
	}
}
