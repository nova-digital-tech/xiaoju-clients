package core

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"strconv"
)

// The UI's calls into the records module: the local records and the saved
// games on the server. Each change publishes a new record.Snapshot; a failure
// raises a Toast with its status code. The saved games need an account: without one
// these calls do nothing, and the UI asks the user to log in.

// ShowRecords shows page n of the local records, from 0.
func (c *Core) ShowRecords(n int) { c.post(func() { c.records.Page(n) }) }

// ReplayRecord opens a replay of the local record id, seen from the user's side.
func (c *Core) ReplayRecord(id int) {
	c.post(func() {
		if g, ok := c.records.Find(id); ok {
			c.replayRecord(g.StartFEN, g.Moves, g.Side == rules.Black.String())
		}
	})
}

// ReplayRecordLike opens the replay of the local record that is the game g and
// sends the UI to it, after a log-in gave the records new ids; to the list of
// records when the account has no such game.
func (c *Core) ReplayRecordLike(g record.Game) {
	c.post(func() {
		arg := ""
		if o, ok := c.records.Like(g); ok && c.replayRecord(o.StartFEN, o.Moves, o.Side == rules.Black.String()) {
			arg = strconv.Itoa(o.ID)
		}
		c.notify(Navigate{To: PageRecords, Arg: arg})
	})
}

// SaveRecord keeps the local record id on the server under name.
func (c *Core) SaveRecord(id int, name string) { c.post(func() { c.records.SaveLocal(id, name) }) }

// SaveLocalGame keeps the open local game on the server under name, from its
// result dialog.
func (c *Core) SaveLocalGame(name string) {
	c.post(func() {
		if c.local != nil {
			in, _ := c.localInput(c.local)
			in.Name = name
			c.records.Save(in, nil)
		}
	})
}

// SaveImportedGame keeps a game read from a file (record.Import) on the server.
func (c *Core) SaveImportedGame(in protocol.RecordInput) {
	c.post(func() { c.records.Save(in, nil) })
}

// The work on many saved games at once (record.Job): ExportSavedGames writes
// those named to one file, CheckImport finds which games are saved already,
// ImportGames keeps games one after another, and StopSavedGames gives up what
// is under way, or its result.
func (c *Core) ExportSavedGames(tag int, ids []string) {
	c.post(func() { c.records.ExportGames(tag, ids) })
}
func (c *Core) CheckImport(tag int, games []protocol.RecordInput) {
	c.post(func() { c.records.CheckGames(tag, games) })
}
func (c *Core) ImportGames(tag int, games []protocol.RecordInput) {
	c.post(func() { c.records.SaveGames(tag, games) })
}
func (c *Core) StopSavedGames() { c.post(c.records.StopJob) }

// ListSavedGames fetches the saved games, page after page; MoreSavedGames
// goes on after a page that failed. CountSavedGames fetches them for their number
// alone, unless they are known, and reports no failure.
func (c *Core) ListSavedGames()  { c.post(c.records.List) }
func (c *Core) CountSavedGames() { c.post(c.records.Count) }
func (c *Core) MoreSavedGames()  { c.post(c.records.More) }

// OpenSavedGame fetches the saved game id into the snapshot's Detail and
// opens a replay of it, unless CloseReplay came first.
func (c *Core) OpenSavedGame(id string) {
	c.post(func() {
		c.savedReplay = id
		c.records.Open(id, func(r protocol.Record) bool {
			if c.savedReplay != id { // left, or another one was opened since
				return true
			}
			c.savedReplay = ""
			return c.replayRecord(r.StartFEN, r.Moves, false)
		})
	})
}

func (c *Core) RenameSavedGame(id, name string) { c.post(func() { c.records.Rename(id, name) }) }
func (c *Core) DeleteSavedGame(id string)       { c.post(func() { c.records.Delete(id) }) }

func (c *Core) newRecords() *record.Records {
	return record.New(record.Config{
		Storage: c.p.Storage,
		Do:      c.request,
		Publish: func(s record.Snapshot) { publish(c, s) },
		Toast:   func(code string) { c.notify(Toast{code}) },
	})
}

// replayRecord runs on the queue. It reports whether the record can be replayed.
// shortcut: a local record that cannot be replayed (its file was edited) opens nothing and is not reported, since spec/codes.md has no code for it; add a Toast once one exists.
func (c *Core) replayRecord(start string, moves []string, flipped bool) bool {
	ms, err := record.ParseMoves(moves)
	if err != nil {
		return false
	}
	r, err := local.NewReplay(start, ms)
	if err != nil {
		return false
	}
	if flipped {
		r.Flip()
	}
	c.setReplay(r)
	return true
}

// localInput describes the local game g for the records and the saved games,
// and names the user's side. The user's seats carry the account's name; the
// engine's seat has none, the UI names it.
func (c *Core) localInput(g *local.Game) (in protocol.RecordInput, side string) {
	p := g.Played()
	source := protocol.SourceSimulation
	name := c.account.Name()
	players := protocol.BySide[string]{Red: name, Black: name}
	switch {
	case p.Engine[rules.Red]:
		source, side, players.Red = protocol.SourceComputer, rules.Black.String(), ""
	case p.Engine[rules.Black]:
		source, side, players.Black = protocol.SourceComputer, rules.Red.String(), ""
	}
	return record.Input(source, p.Start, p.Moves, p.Status, players, c.p.Clock.Now().UnixMilli()), side
}

// recordLocal writes the finished local game to the local records. A
// simulated game is not kept: Add refuses its source.
func (c *Core) recordLocal(g *local.Game) {
	in, side := c.localInput(g)
	_ = c.records.Add(record.Game{Side: side, RecordInput: in})
	if in.Source == protocol.SourceComputer {
		c.account.ComputerGameEnded()
	}
}
