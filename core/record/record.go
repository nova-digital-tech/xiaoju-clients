// Package record is the records module (product doc §9; API doc §3.5). It
// keeps the local records, the latest xiangqi games played on this device,
// one file per account in plain storage; and it reaches the saved games, the
// games a formal account chose to keep on the server.
//
// All methods and callbacks run on the core's queue.
package record

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

const (
	// Limit is how many local records an account keeps; the oldest is dropped.
	Limit = 20
	// PageSize is how many local records one page shows.
	PageSize = 10
)

// guestKey holds the records of this device's guest. A guest account that
// expired is replaced by a new one, which keeps them (product doc §4.5).
const guestKey = "records-guest"

// ErrSource is returned by Add for a game that local records do not keep.
var ErrSource = errors.New("record: not a game local records keep")

// Game is one local record. Name is not used.
type Game struct {
	// ID tells the records of one list apart; it is not kept across accounts.
	ID int `json:"id"`
	// Side is the user's side, "red" or "black".
	Side string `json:"side"`
	// GameID is the server's id of an online game; Add keeps a game once.
	GameID string `json:"gameId,omitempty"`
	// RatingChange is the user's score change of a rated game, when the
	// server sent one and the user was placed before and after it; records
	// written before it existed have none.
	RatingChange *int `json:"ratingChange,omitempty"`
	// Guests tells which players were guests, whose names the UI writes in
	// the current language. It stays on this device and is not sent; records
	// written before it existed say none was.
	Guests protocol.BySide[bool] `json:"guests"`
	protocol.RecordInput
}

func (g Game) clone() Game {
	g.Moves = slices.Clone(g.Moves)
	if g.RatingChange != nil {
		d := *g.RatingChange
		g.RatingChange = &d
	}
	g.Result = g.Result.Clone()
	return g
}

// Snapshot is what the records module publishes.
type Snapshot struct {
	// Games is the page of local records shown, newest first.
	Games []Game
	Page  int // from 0
	Pages int
	Total int
	// Online is the local record of each online game kept, by game id, on every page.
	Online map[string]int
	// Local is the local record of the game against the computer that ended
	// last; 0 when it was not kept.
	Local int

	// Saved is the part of the saved-game list fetched so far, newest first.
	// The pages after the first follow by themselves: More is true until all
	// have come, and MoreFailed once one did not, until More asks again.
	Saved      []protocol.RecordSummary
	More       bool
	MoreFailed bool
	// Listed: a first page has come for this account. With More false, Saved
	// then has every saved game.
	Listed bool
	// Plies is how many moves the saved games read so far have, by id. The
	// list itself does not say.
	Plies map[string]int
	// Job is the work on many saved games last asked for.
	Job Job
	// Detail is the saved game last opened; nil before any and once deleted.
	Detail *protocol.Record
	// OpenFailed is the saved game whose last Open failed, "" for none. It is
	// also set while that request is under way.
	OpenFailed string
	// Busy is true while a saved-game request is under way; other saved-game
	// calls are ignored meanwhile.
	Busy bool
	// SavedID is the saved game the last save created; empty while that save
	// is under way and when it failed.
	SavedID string
	// ListFailed: the last request for the first page of Saved failed. It is
	// also true while that request is under way.
	ListFailed bool
	// Listing is true from a request for the first page of Saved, including
	// one waiting for another request, until its answer.
	Listing bool
}

func (s Snapshot) Clone() Snapshot {
	s.Online = maps.Clone(s.Online)
	s.Games = slices.Clone(s.Games)
	for i := range s.Games {
		s.Games[i] = s.Games[i].clone()
	}
	s.Plies = maps.Clone(s.Plies)
	s.Job.Duplicate, s.Job.Saved = slices.Clone(s.Job.Duplicate), slices.Clone(s.Job.Saved)
	s.Saved = slices.Clone(s.Saved)
	for i := range s.Saved {
		s.Saved[i] = s.Saved[i].Clone()
	}
	if s.Detail != nil {
		d := s.Detail.Clone()
		s.Detail = &d
	}
	return s
}

type Config struct {
	Storage platform.Storage
	Do      protocol.Do
	Publish func(Snapshot)
	// Toast reports a failure by its status code. A guest who uses the saved
	// games gets registered-only, which the UI shows as the log-in prompt.
	Toast func(code string)
}

// file is the form of an account's records in storage.
type file struct {
	Next  int    `json:"next"` // the next ID
	Games []Game `json:"games"`
}

// Records is the records module.
type Records struct {
	cfg     Config
	account string // empty when signed out
	guest   bool
	next    int
	games   []Game // newest first
	page    int
	local   int // Snapshot.Local
	// readErr is why the file could not be read, other than its absence. Until a
	// read works nothing is written, which would replace the records not read.
	readErr error
	// warned is the GameID of the online game last reported as not kept: the
	// core adds it again with every snapshot of its end.
	warned string

	saved      []protocol.RecordSummary
	cursor     *string
	paging     bool // a page after the first is under way
	moreFailed bool
	lists      int                // counts the first pages, to drop later pages of an earlier list
	contents   map[string]content // the saved games read so far, by id
	deleted    map[string]bool    // not to come back with a page asked before
	job        *job
	detail     *protocol.Record
	busy       bool
	savedID    string
	listFailed bool
	openFailed string
	listing    bool
	listed     bool
	counting   bool // Count's request is under way
	// listQueued is a List asked while another request was under way; it
	// runs once that one is answered, before any Open waiting.
	listQueued bool
	// queued is an Open asked while another request was under way; it runs
	// once that one is answered.
	queued func()
	// gen changes with the account, so a reply to a request made under an
	// earlier one is dropped.
	gen int
}

func New(cfg Config) *Records { return &Records{cfg: cfg} }

// Load switches to account's records and publishes them; an empty account
// (signed out) has none. A missing or unreadable file gives an empty list.
// When a guest logs in to a formal account, the guest's records move into
// that account's (product doc §4.5).
func (m *Records) Load(account string, guest bool) {
	fromGuest := m.guest && !guest && account != ""
	old := m.games
	*m = Records{cfg: m.cfg, account: account, guest: guest, gen: m.gen + 1, next: 1,
		contents: map[string]content{}, deleted: map[string]bool{}}
	if account != "" {
		m.read()
	}
	if fromGuest && len(old) > 0 && m.readErr == nil {
		games := slices.Clone(m.games)
		for i, g := range old {
			g.ID = m.next + i
			games = append(games, g)
		}
		slices.SortStableFunc(games, func(a, b Game) int { return cmp.Compare(b.PlayedAt, a.PlayedAt) })
		// The guest's file goes only once its records are safely in the account's.
		if m.write(m.next+len(old), games[:min(len(games), Limit)]) == nil {
			_ = m.cfg.Storage.Delete(guestKey)
		}
	}
	m.publish()
}

func (m *Records) key() string {
	if m.guest {
		return guestKey
	}
	return "records/" + m.account
}

// read loads the account's file. A missing file counts as no records. So does a
// corrupt one, which is first put aside, as the next write takes its place; a failed
// read, or a corrupt file that could not be put aside, is kept in readErr.
func (m *Records) read() {
	data, err := m.cfg.Storage.Load(m.key())
	m.readErr = nil
	if err != nil && !errors.Is(err, platform.ErrNotFound) {
		m.readErr = err
		return
	}
	var f file
	if err != nil {
		return
	}
	if json.Unmarshal(data, &f) != nil {
		m.readErr = m.cfg.Storage.Save(m.key()+"-bad", data)
		return
	}
	m.games = f.Games[:min(len(f.Games), Limit)]
	m.next = max(f.Next, 1)
	for _, g := range m.games {
		m.next = max(m.next, g.ID+1) // IDs stay unique even if the file was edited
	}
}

// write saves next and games, and makes them current only if that worked.
func (m *Records) write(next int, games []Game) error {
	data, err := json.Marshal(file{next, games})
	if err != nil {
		return err
	}
	if err := m.cfg.Storage.Save(m.key(), data); err != nil {
		return err
	}
	m.next, m.games = next, games
	return nil
}

// Add writes a finished game as the newest local record and drops the oldest
// beyond Limit. Online games and games against the computer are kept;
// simulated games are not (ErrSource), and neither is a game that does not
// start from a xiangqi position, which a jieqi game never does. g.ID is
// assigned here. Nothing is kept while signed out, and an online game
// already kept (the same GameID) is not kept again; only its rating change
// is added when it was kept without one (after a reconnect, game-end brings
// the change after the finished game).
func (m *Records) Add(g Game) error {
	if m.account == "" {
		return nil
	}
	if g.GameID == "" && m.local != 0 {
		m.local = 0 // the game before it is not the one that ended last
		m.publish()
	}
	if m.readErr != nil {
		if m.read(); m.readErr != nil {
			return m.notKept(g, m.readErr)
		}
	}
	if i := slices.IndexFunc(m.games, func(o Game) bool { return g.GameID != "" && o.GameID == g.GameID }); i >= 0 {
		if m.games[i].RatingChange != nil || g.RatingChange == nil {
			return nil
		}
		games := slices.Clone(m.games)
		games[i] = games[i].clone()
		games[i].RatingChange = g.RatingChange
		if err := m.write(m.next, games); err != nil {
			return m.notKept(g, err)
		}
		m.publish()
		return nil
	}
	switch g.Source {
	case protocol.SourceRated, protocol.SourceFree, protocol.SourceFriend, protocol.SourceComputer:
	default:
		return ErrSource
	}
	if _, err := rules.ParseFEN(g.StartFEN); err != nil {
		return err
	}
	g = g.clone()
	g.ID = m.next
	games := append([]Game{g}, m.games...)
	if err := m.write(m.next+1, games[:min(len(games), Limit)]); err != nil {
		return m.notKept(g, err)
	}
	if g.GameID == "" {
		m.local = g.ID
	}
	m.publish()
	return nil
}

// notKept tells the user, once a game, that g could not be written.
func (m *Records) notKept(g Game, err error) error {
	if g.GameID == "" || g.GameID != m.warned {
		m.warned = g.GameID
		m.toastCode(protocol.CodeStorageFailed)
	}
	return err
}

// Page shows page n of the local records, from 0; n is clamped to the pages.
func (m *Records) Page(n int) {
	m.page = n
	m.publish()
}

// Find returns the local record with id.
func (m *Records) Find(id int) (Game, bool) {
	for _, g := range m.games {
		if g.ID == id {
			return g.clone(), true
		}
	}
	return Game{}, false
}

// Save keeps a game on the server, from the result dialog. The new saved game
// is in SavedID and at the head of Saved; then, when not nil, runs before that
// is published, and never after the account changed.
func (m *Records) Save(in protocol.RecordInput, then func()) {
	if !m.ready() {
		return
	}
	if in.Moves == nil {
		in.Moves = []string{} // the server wants an array
	}
	in = fit(in)
	m.savedID = ""
	var r protocol.Record
	m.do("POST", "/v1/records", nil, in, &r, func() {
		m.savedID = r.ID
		m.added(r)
		if then != nil {
			then()
		}
	})
}

// The longest texts the server takes, in characters (openapi.yaml RecordInput).
const (
	maxName   = 50
	maxPlayer = 20
)

// fit cuts the texts an imported file may have too long for the server.
func fit(in protocol.RecordInput) protocol.RecordInput {
	in.Name = cut(in.Name, maxName)
	in.Players.Red, in.Players.Black = cut(in.Players.Red, maxPlayer), cut(in.Players.Black, maxPlayer)
	return in
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// SaveLocal keeps the local record id on the server under name.
func (m *Records) SaveLocal(id int, name string) {
	if g, ok := m.Find(id); ok {
		g.Name = name
		m.Save(g.RecordInput, nil)
	}
}

// List fetches the saved games anew: the first page replaces Saved, and the
// others follow. Asked while another request is under way, it waits for that one.
func (m *Records) List() {
	if m.busy {
		m.listQueued, m.listing, m.listFailed = true, true, true
		m.publish()
		return
	}
	if !m.ready() {
		return
	}
	m.listFailed = true // until the answer says otherwise
	m.listing = true
	var p protocol.RecordPage
	m.do("GET", "/v1/records", listQuery(nil), nil, &p, func() {
		m.saved, m.listFailed, m.listed = nil, false, true
		m.lists++
		m.paging = false
		m.took(p)
	})
}

// Count fetches the saved games once per account, for their number on the home
// page. Nobody asked for them there: it does not make the module busy, and a
// failure is not shown; the next Count tries again.
func (m *Records) Count() {
	if m.account == "" || m.guest || m.listed || m.counting {
		return
	}
	m.counting = true
	gen, list := m.gen, m.lists
	var p protocol.RecordPage
	m.cfg.Do("GET", "/v1/records", listQuery(nil), nil, &p, func(err error) {
		if gen != m.gen {
			return
		}
		m.counting = false
		if err != nil || list != m.lists { // or a List came first
			return
		}
		m.listed = true
		m.took(p)
		m.publish()
	})
}

// pageLimit is how many saved games a page has, the most the server gives.
const pageLimit = "50"

func listQuery(cursor *string) url.Values {
	q := url.Values{"limit": {pageLimit}}
	if cursor != nil {
		q.Set("cursor", *cursor)
	}
	return q
}

// took adds a page to Saved and asks for the one after it.
func (m *Records) took(p protocol.RecordPage) {
	have := map[string]bool{}
	for _, s := range m.saved {
		have[s.ID] = true
	}
	for _, s := range p.Items {
		if !have[s.ID] && !m.deleted[s.ID] {
			have[s.ID] = true
			m.saved = append(m.saved, s)
		}
	}
	m.cursor, m.moreFailed = p.NextCursor, false
	m.More()
}

// More fetches the next page of the saved games, if there is one, and those
// after it. It does not make the module busy.
func (m *Records) More() {
	if m.cursor == nil || m.paging {
		return
	}
	m.paging, m.moreFailed = true, false
	gen, list, asked := m.gen, m.lists, *m.cursor
	var p protocol.RecordPage
	m.cfg.Do("GET", "/v1/records", listQuery(m.cursor), nil, &p, func(err error) {
		if gen != m.gen || list != m.lists {
			return
		}
		m.paging = false
		if err != nil || p.NextCursor != nil && *p.NextCursor == asked { // the same page for ever
			m.moreFailed = true
		} else {
			m.took(p)
		}
		m.step()
		m.publish()
	})
}

// added puts a game just saved at the head of Saved.
func (m *Records) added(r protocol.Record) {
	m.saved = append([]protocol.RecordSummary{r.RecordSummary}, m.saved...)
	m.learn(r)
}

// Open fetches the saved game id, with its moves, into Detail; then, when not
// nil, runs with it before the snapshot is published; false from it, for a game
// that cannot be shown, makes the Open a failed one. Asked while another
// request is under way, it waits for that one, in place of any Open waiting.
func (m *Records) Open(id string, then func(protocol.Record) bool) {
	if m.busy {
		m.queued = func() { m.Open(id, then) }
		return
	}
	if !m.ready() {
		return
	}
	m.openFailed = id // until the answer says otherwise
	var r protocol.Record
	m.do("GET", path(id), nil, nil, &r, func() {
		if then != nil && !then(r.Clone()) {
			return
		}
		m.openFailed = ""
		m.detail = &r
		m.learn(r)
	})
}

// Detail returns the saved game last opened.
func (m *Records) Detail() (protocol.Record, bool) {
	if m.detail == nil {
		return protocol.Record{}, false
	}
	return m.detail.Clone(), true
}

// Rename gives the saved game id a new name.
func (m *Records) Rename(id, name string) {
	var r protocol.Record
	m.call("PATCH", path(id), nil, protocol.RecordRename{Name: name}, &r, func() {
		if m.detail != nil && m.detail.ID == id {
			m.detail = &r
		}
		for i := range m.saved {
			if m.saved[i].ID == id {
				m.saved[i] = r.RecordSummary
			}
		}
	})
}

// Delete removes the saved game id from the server.
func (m *Records) Delete(id string) {
	m.call("DELETE", path(id), nil, nil, nil, func() {
		if m.detail != nil && m.detail.ID == id {
			m.detail = nil
		}
		m.forget(id)
	})
}

// forget drops a saved game that is no longer on the server.
func (m *Records) forget(id string) {
	m.deleted[id] = true
	delete(m.contents, id)
	m.saved = slices.DeleteFunc(m.saved, func(s protocol.RecordSummary) bool { return s.ID == id })
}

func path(id string) string { return "/v1/records/" + url.PathEscape(id) }

// ready reports whether a saved-game request may be made now. Saved games
// need a formal account: a guest gets the log-in prompt and nothing is sent.
func (m *Records) ready() bool {
	if m.account == "" || m.busy {
		return false
	}
	if m.guest {
		m.toastCode(protocol.CodeRegisteredOnly)
		return false
	}
	return true
}

func (m *Records) call(method, path string, query url.Values, in, out any, ok func()) {
	if m.ready() {
		m.do(method, path, query, in, out, ok)
	}
}

// do makes one request; ok runs on success, before the snapshot is
// published. A failure is shown as a toast, except unauthorized, which the
// core handles for every module.
func (m *Records) do(method, path string, query url.Values, in, out any, ok func()) {
	m.busy = true
	m.publish()
	gen := m.gen
	list := m.listing && !m.listQueued // this is the first page's request
	m.cfg.Do(method, path, query, in, out, func(err error) {
		if gen != m.gen {
			return
		}
		m.busy = false
		if list {
			m.listing = false
		}
		if err == nil {
			ok()
		}
		if q := m.queued; q != nil {
			m.queued = nil
			defer q()
		}
		if m.listQueued { // deferred after q, so it runs first
			m.listQueued = false
			defer m.List()
		}
		m.step()
		m.publish()
		if code, ok := protocol.Shown(err); ok {
			m.toastCode(code)
		}
	})
}

func (m *Records) toastCode(code string) {
	if m.cfg.Toast != nil {
		m.cfg.Toast(code)
	}
}

func (m *Records) publish() {
	pages := (len(m.games) + PageSize - 1) / PageSize
	m.page = max(min(m.page, pages-1), 0)
	from := min(m.page*PageSize, len(m.games))
	online := map[string]int{}
	for _, g := range m.games {
		if g.GameID != "" {
			online[g.GameID] = g.ID
		}
	}
	plies := make(map[string]int, len(m.contents))
	for id, c := range m.contents {
		plies[id] = len(c.moves)
	}
	var j Job
	if m.job != nil {
		j = m.job.Job
	}
	m.cfg.Publish(Snapshot{
		Online:     online,
		Local:      m.local,
		Games:      m.games[from:min(from+PageSize, len(m.games))],
		Page:       m.page,
		Pages:      pages,
		Total:      len(m.games),
		Saved:      m.saved,
		More:       m.cursor != nil,
		Listed:     m.listed,
		MoreFailed: m.moreFailed,
		Plies:      plies,
		Job:        j,
		Detail:     m.detail,
		OpenFailed: m.openFailed,
		Busy:       m.busy,
		SavedID:    m.savedID,
		ListFailed: m.listFailed,
		Listing:    m.listing,
	}.Clone())
}

// Input describes a xiangqi game for Add and Save: st is its status at the
// end, or of a game left unfinished; name may be left empty for Add.
func Input(source, start string, moves []rules.Move, st rules.Status, players protocol.BySide[string], playedAt int64) protocol.RecordInput {
	in := protocol.RecordInput{Source: source, StartFEN: start, Moves: make([]string, len(moves)), Players: players, PlayedAt: playedAt}
	for i, mv := range moves {
		in.Moves[i] = mv.String()
	}
	if st.Over {
		reason := string(st.Reason)
		in.Result.Reason = &reason
		if !st.Drawn {
			winner := st.Winner.String()
			in.Result.Winner = &winner
		}
	}
	return in
}

// ParseMoves reads the moves of a record.
func ParseMoves(moves []string) ([]rules.Move, error) {
	out := make([]rules.Move, len(moves))
	for i, s := range moves {
		var err error
		if out[i], err = rules.ParseMove(s); err != nil {
			return nil, err
		}
	}
	return out, nil
}
