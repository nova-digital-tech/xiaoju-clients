package view

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
)

// entry is a row of the table of pages.
type entry struct {
	path string // an argument follows as one more segment: /room/1234567
	// depth is how far the page lies below the home page. A page the core asks
	// for takes the place of the pages as deep or deeper (navigate).
	depth int
	title func() string
	// view makes the page with its argument.
	view func(a *App, arg string)
}

// startPath is the app's start, before the core has said where to go.
const startPath = "/"

// pages is the table of the routed pages (client doc §7).
var pages = map[core.Page]entry{
	core.PageGuide:        {"/guide", 0, func() string { return "" }, func(a *App, _ string) { page.Guide(a.env) }},
	core.PageLogin:        {"/login", 0, locales.PageLogin, login},
	core.PageProfileSetup: {"/profile-setup", 0, locales.PageProfileSetup, func(a *App, _ string) { page.ProfileSetup(a.env) }},
	core.PageHome:         {"/home", 0, locales.PageHome, func(a *App, _ string) { page.Home(a.env) }},
	core.PageProfile:      {"/profile", 1, locales.PageProfile, func(a *App, _ string) { page.Profile(a.env) }},
	core.PageBindings:     {"/bindings", 1, locales.PageBindings, func(a *App, _ string) { page.Bindings(a.env) }},
	core.PageSettings:     {"/settings", 1, locales.PageSettings, func(a *App, _ string) { page.Settings(a.env) }},
	core.PageXiangqi:      {"/xiangqi", 1, locales.PageXiangqi, func(a *App, _ string) { page.Xiangqi(a.env) }},
	core.PageJieqi:        {"/jieqi", 1, locales.PageJieqi, func(a *App, _ string) { page.Jieqi(a.env) }},
	core.PageFriend:       {"/friend", 1, locales.PageFriend, func(a *App, _ string) { page.Friend(a.env) }},
	core.PageRecords:      {"/records", 1, locales.PageRecords, func(a *App, arg string) { page.Records(a.env, arg) }},
	core.PageSavedGames:   {"/saved-games", 1, locales.PageSavedGames, func(a *App, arg string) { page.SavedGames(a.env, arg) }},
	core.PageCreateRoom:   {"/create", 2, locales.CreateRoom, func(a *App, arg string) { page.CreateRoom(a.env, arg) }},
	core.PageJoinRoom:     {"/join", 2, locales.JoinRoom, func(a *App, _ string) { page.JoinRoom(a.env) }},
	core.PageNearby:       {"/nearby", 2, locales.PageNearby, func(a *App, _ string) { page.NearbyRooms(a.env) }},
	core.PageJoinWifi:     {"/wifi", 3, locales.JoinRoom, func(a *App, _ string) { page.JoinWifi(a.env) }},
	core.PageMode:         {"/mode", 2, locales.PageMode, func(a *App, arg string) { page.Mode(a.env, arg) }},
	core.PageRoom:         {"/room", 2, locales.PageRoom, func(a *App, arg string) { page.Room(a.env, arg) }},
	core.PageGame:         {"/game", 3, locales.PageGame, game},
}

func login(a *App, arg string) {
	if arg == page.PhoneArg {
		page.Phone(a.env)
	} else {
		page.Login(a.env)
	}
}

func game(a *App, arg string) {
	switch arg {
	case page.ComputerArg:
		page.ComputerGame(a.env)
	case page.EditorArg:
		page.Simulation(a.env)
	default:
		page.OnlineGame(a.env)
	}
}

// target is what the router is told to show a page with its argument.
func target(path, arg string) string {
	if arg == "" {
		return path
	}
	return path + "/" + url.PathEscape(arg)
}

// page makes the page of a route.
func (a *App) page(r *ui.Route) {
	if r.Match(startPath) {
		page.Start()
		return
	}
	for _, p := range pages {
		if !r.Match(p.path) && !r.Match(p.path+"/{arg}") {
			continue
		}
		r.Title(p.title)
		// The settings hold the pictures of every skin, for the previews: they
		// go with the page once it is out of sight. So do the search for rooms and the camera of joining over Wi-Fi.
		r.KeepAlive(p.path != pages[core.PageSettings].path && p.path != pages[core.PageNearby].path && p.path != pages[core.PageJoinWifi].path)
		a.env.Shown = r.Active
		p.view(a, r.Param("arg"))
		a.env.Shown = nil
		*a.env.Pending = page.Pending{} // for the page just made, and no later one
		return
	}
}

// navigate goes to a page the core decided on. It first leaves the pages as
// deep or deeper, so that Back never returns to a room that was closed or to
// the home page after logging out; a page already below is shown again.
func (a *App) navigate(n core.Navigate) {
	p, ok := pages[n.To]
	if !ok {
		return
	}
	// A log-in asked for by a page goes on with what the user was doing, after
	// the first-log-in profile when there is one; any other move forgets it.
	back := a.resume
	if n.To != core.PageProfileSetup {
		a.resume = nil
	}
	if n.To == core.PageHome && back != nil {
		// What the pages left behind close is closed first (the watch of the path
		// runs later): the replay of before the log-in must not close the one back opens.
		defer func() {
			a.leftReplay(a.Router.Path(), "")
			back()
		}()
	}
	path := p.path
	if n.Arg != "" {
		path += "/" + n.Arg
	}
	r := a.Router
	for r.Path() != path && depth(r.Path()) >= p.depth && r.CanGoBack() {
		r.Back()
	}
	if depth(r.Path()) >= p.depth {
		r.Replace(target(p.path, n.Arg)) // does nothing when it is the page shown
	} else {
		r.Push(target(p.path, n.Arg))
	}
}

// depth is the depth of the page at path, 0 for the start.
func depth(path string) int {
	for _, p := range pages {
		if path == p.path || strings.HasPrefix(path, p.path+"/") {
			return p.depth
		}
	}
	return 0
}

// leftReplay closes the core's replay once the page shown is no longer a
// replay (of a local record or a saved game) or a page above it: the lists,
// the home page or any other page no deeper than the replay. The router keeps a page it left, so the
// replay page cannot do this on its own cleanup; and a return to the replay
// from the editor it opened keeps the move shown. It goes by the replay's
// route, not by its snapshot: the core may not have opened the replay yet,
// and its queue runs the close after the open. The pages of a log-in do not
// count as leaving.
func (a *App) leftReplay(path, _ string) {
	// The log-in pages a replay asked for lie over it, whatever their depth: the
	// replay stays as it is for the way back. A log-in that succeeds goes by the
	// home page, which closes it before the account's own game is looked for.
	if strings.HasPrefix(path, pages[core.PageLogin].path) || strings.HasPrefix(path, pages[core.PageProfileSetup].path) {
		return
	}
	a.resume = nil // a log-in the user went back from goes on with nothing later
	rec, saved := pages[core.PageRecords], pages[core.PageSavedGames]
	switch {
	case strings.HasPrefix(path, rec.path+"/"), strings.HasPrefix(path, saved.path+"/"):
		a.replaying = true
	case a.replaying && depth(path) <= rec.depth:
		a.replaying = false
		a.env.Core.CloseReplay()
	}
}
