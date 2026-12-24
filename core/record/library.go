package record

import (
	"bytes"
	"errors"
	"strings"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Work on many saved games at once: writing them to one PGN file, finding
// which games to import are kept already, and keeping the games chosen. The
// list tells neither a game's moves nor its start, so the first two read each
// game once and remember it while the account stays.

// JobKind is what a Job does.
type JobKind int

const (
	JobNone JobKind = iota
	JobExport
	JobCheck
	JobImport
)

// Job is the state of such work.
type Job struct {
	// Tag is the caller's, given with the work, to tell it from earlier work.
	Tag     int
	Kind    JobKind
	Running bool
	// Failed: an export or a check did not get every game, and has no result.
	// Asking for it again reads only the games still missing.
	Failed      bool
	Done, Total int // games
	// Data is the file of an export that is done.
	Data []byte
	// Duplicate tells, once a check is done, which of the games to import are
	// kept already or come earlier among them.
	Duplicate []bool
	// Saved tells which games of an import are kept so far, and Code is the
	// status code of the last one refused, "" for none.
	Saved []bool
	Code  string
}

// job is a Job with what is left of it. An answer to a job given up finds
// m.job another one.
type job struct {
	Job
	ids     []string // to read
	next    int      // the first of ids, or of games, not asked for yet
	flying  int      // requests under way
	games   []protocol.RecordInput
	waiting bool // a check: for the whole list
	stopped bool // an import given up
	after   *job // what was asked for since
}

// content is a saved game's own part, which never changes.
type content struct {
	start string
	moves []string
}

func (m *Records) learn(r protocol.Record) { m.contents[r.ID] = content{r.StartFEN, r.Moves} }

// readers is how many saved games are read at a time.
const readers = 4

// ExportGames writes the saved games ids, in that order, to one file: Job.Data.
func (m *Records) ExportGames(tag int, ids []string) {
	m.start(&job{Job: Job{Tag: tag, Kind: JobExport}, ids: ids}, len(ids))
}

// CheckGames finds which of games are saved already: Job.Duplicate. It waits
// for the whole list, and asks again for a part that failed.
func (m *Records) CheckGames(tag int, games []protocol.RecordInput) {
	switch {
	case m.listFailed && !m.listing:
		m.List()
	case m.moreFailed:
		m.More()
	}
	m.start(&job{Job: Job{Tag: tag, Kind: JobCheck}, games: games, waiting: true}, 0)
}

// SaveGames keeps games on the server, one after another: Job.Saved. A game
// that is refused does not stop the others.
func (m *Records) SaveGames(tag int, games []protocol.RecordInput) {
	m.start(&job{Job: Job{Tag: tag, Kind: JobImport, Saved: make([]bool, len(games))}, games: games}, len(games))
}

// StopJob gives up the work under way, or its result. The game an import is
// saving is still kept, and the import then ends with what it has.
func (m *Records) StopJob() {
	if j := m.job; j != nil && j.Kind == JobImport && j.Running {
		j.next, j.stopped, j.after = len(j.games), true, nil
		return
	}
	m.job = nil
	m.publish()
}

// start begins j: once the last game of an import given up is answered, and
// not at all while an import runs.
func (m *Records) start(j *job, total int) {
	if m.account == "" {
		return
	}
	if m.guest {
		m.toastCode(protocol.CodeRegisteredOnly)
		return
	}
	j.Total, j.Running = total, true
	if now := m.job; now != nil && now.Kind == JobImport && now.Running {
		if now.stopped {
			now.after = j
		}
		return
	}
	m.job = j
	m.step()
	m.publish()
}

// step carries the job on as far as it goes without another answer.
func (m *Records) step() {
	j := m.job
	if j == nil || !j.Running {
		return
	}
	if j.waiting {
		switch {
		case m.moreFailed && !m.paging, m.listFailed && !m.listing:
			j.Running, j.Failed = false, true
			return
		case m.cursor != nil || m.listing:
			return
		}
		j.waiting = false
		for _, s := range m.saved {
			j.ids = append(j.ids, s.ID)
		}
		j.Total = len(j.ids)
	}
	if j.Kind == JobImport {
		m.saveNext(j)
		return
	}
	for m.job == j && j.Running && j.flying < readers && j.next < len(j.ids) {
		id := j.ids[j.next]
		j.next++
		if _, ok := m.contents[id]; ok {
			j.Done++
			continue
		}
		m.readOne(j, id)
	}
	if m.job == j && j.Running && j.Done == len(j.ids) {
		m.finish(j)
	}
}

func (m *Records) readOne(j *job, id string) {
	j.flying++
	gen := m.gen
	var r protocol.Record
	m.cfg.Do("GET", path(id), nil, nil, &r, func(err error) {
		if gen != m.gen {
			return
		}
		j.flying--
		var e *protocol.Error
		gone := errors.As(err, &e) && e.Code == "not-found"
		switch {
		case err == nil:
			m.learn(r)
		case gone:
			m.forget(id)
		}
		// A game deleted elsewhere is no duplicate; a file would lack it.
		if err == nil || gone && j.Kind == JobCheck {
			j.Done++
		} else {
			j.Running, j.Failed = false, true
		}
		if m.job == j {
			m.step()
			m.progress(j)
		}
	})
}

// progress publishes about a hundred times in all, as each copies the list.
func (m *Records) progress(j *job) {
	if !j.Running || j.Done%max(1, j.Total/100) == 0 {
		m.publish()
	}
}

func (m *Records) finish(j *job) {
	j.Running = false
	if j.Kind == JobExport {
		var err error
		if j.Data, err = m.merge(j.ids); err != nil {
			j.Failed = true
		}
		return
	}
	kept := map[string]bool{}
	for _, id := range j.ids {
		if c, ok := m.contents[id]; ok {
			kept[gameKey(c.start, c.moves)] = true
		}
	}
	j.Duplicate = make([]bool, len(j.games))
	for i, g := range j.games {
		k := gameKey(g.StartFEN, g.Moves)
		j.Duplicate[i] = kept[k]
		kept[k] = true
	}
}

// merge writes the games one after another, a blank line between two.
// shortcut: runs on the core's queue, some 20 µs a game; move it off the queue if libraries grow to tens of thousands of games.
func (m *Records) merge(ids []string) ([]byte, error) {
	byID := make(map[string]protocol.RecordSummary, len(m.saved))
	for _, s := range m.saved {
		byID[s.ID] = s
	}
	var all bytes.Buffer
	for i, id := range ids {
		s, ok := byID[id]
		if !ok {
			return nil, errors.New("record: a game to export is gone")
		}
		c := m.contents[id]
		one, err := Export(protocol.Record{RecordSummary: s, StartFEN: c.start, Moves: c.moves})
		if err != nil {
			return nil, err
		}
		if i > 0 {
			all.WriteString("\r\n")
		}
		all.Write(one)
	}
	return all.Bytes(), nil
}

// saveNext sends the next game of an import once the one before is answered.
func (m *Records) saveNext(j *job) {
	if j.flying > 0 {
		return
	}
	if j.next >= len(j.games) {
		j.Running = false
		if j.after != nil {
			m.job = j.after
			m.step()
		}
		return
	}
	i, gen := j.next, m.gen
	in := fit(j.games[i])
	if in.Moves == nil {
		in.Moves = []string{} // the server wants an array
	}
	j.next++
	j.flying++
	var r protocol.Record
	m.cfg.Do("POST", "/v1/records", nil, in, &r, func(err error) {
		if gen != m.gen {
			return
		}
		j.flying--
		j.Done++
		if err == nil {
			j.Saved[i] = true
			m.added(r)
		} else {
			j.Code, _ = protocol.Shown(err)
		}
		m.step()
		m.progress(j)
	})
}

// gameKey is the same for two games with the same pieces, side to move and
// moves, whatever they are called.
func gameKey(start string, moves []string) string {
	if at, err := rules.ParseFEN(start); err == nil {
		start = at.FEN()
	}
	f := strings.Fields(start)
	return strings.Join(f[:min(2, len(f))], " ") + "|" + strings.Join(moves, "")
}
