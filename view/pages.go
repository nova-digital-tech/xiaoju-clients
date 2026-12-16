package view

import (
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// entry is a row of the table of pages.
type entry struct {
	path string // an argument follows as one more segment: /room/1234567
	// depth is how far the page lies below the home page. A page the core asks
	// for takes the place of the pages as deep or deeper (navigate).
	depth int
	title func() string
	// view makes the page with its argument; nil until the page is built,
	// which shows the title alone.
	view func(a *App, arg string)
}

// pages is the table of the routed pages (client doc §7). The path "/" is the
// app's start, before the core has said where to go.
var pages = map[core.Page]entry{
	core.PageLogin:        {"/login", 0, locales.PageLogin, nil},
	core.PageProfileSetup: {"/profile-setup", 0, locales.PageProfileSetup, nil},
	core.PageHome:         {"/home", 0, locales.PageHome, nil},
	core.PageProfile:      {"/profile", 1, locales.PageProfile, nil},
	core.PageBindings:     {"/bindings", 1, locales.PageBindings, nil},
	core.PageSettings:     {"/settings", 1, locales.PageSettings, nil},
	core.PageXiangqi:      {"/xiangqi", 1, locales.PageXiangqi, nil},
	core.PageJieqi:        {"/jieqi", 1, locales.PageJieqi, nil},
	core.PageFriend:       {"/friend", 1, locales.PageFriend, nil},
	core.PageRecords:      {"/records", 1, locales.PageRecords, nil},
	core.PageSavedGames:   {"/saved-games", 1, locales.PageSavedGames, nil},
	core.PageMode:         {"/mode", 2, locales.PageMode, nil},
	core.PageRoom:         {"/room", 2, locales.PageRoom, nil},
	core.PageGame:         {"/game", 3, locales.PageGame, nil},
}

// page makes the page of a route.
func (a *App) page(r *ui.Route) {
	for _, p := range pages {
		if !r.Match(p.path) && !r.Match(p.path+"/{arg}") {
			continue
		}
		r.Title(p.title)
		if p.view != nil {
			p.view(a, r.Param("arg"))
			return
		}
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(p.title).Style(s.FontSize(theme.Title18.Size), s.FontWeight(theme.Title18.Weight), s.TextColor(theme.Ink))
		})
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
	path, target := p.path, p.path
	if n.Arg != "" {
		path, target = path+"/"+n.Arg, target+"/"+url.PathEscape(n.Arg)
	}
	r := a.Router
	for r.Path() != path && depth(r.Path()) >= p.depth && r.CanGoBack() {
		r.Back()
	}
	if depth(r.Path()) >= p.depth {
		r.Replace(target) // does nothing when it is the page shown
	} else {
		r.Push(target)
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
