package ui

import (
	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/ext/contrib"
	"github.com/transmit-bug/remit/internal/ui/design"
	"github.com/transmit-bug/remit/internal/ui/kit"
	screenstats "github.com/transmit-bug/remit/internal/ui/screens/stats"
	"github.com/transmit-bug/remit/internal/ui/shell"
)

// View draws the window. It reads state and returns; anything that changes
// state belongs in a handler.
func (a *App) View(c *ui.Context) {
	// What a plugin's callback answered since the last frame is applied first,
	// so the frame that draws it draws the result. The work itself already ran
	// off this pass: no frame ever waits on a plugin.
	a.applyBackground(c)
	// The library's writes are the contract's event: make every page old, so the
	// page on screen asks again off this frame.
	if a.stale.Swap(false) {
		a.ui.pages.Invalidate()
	}

	// One place resolves the look: the appearance the user chose folded over the
	// desktop's, and the paper's measure from the settings (a.tokens).
	tk := a.tokens(c)
	c.SetTheme(tk.Theme)

	// Window shortcuts belong to the window, not to the column they are built
	// beside, so that they work with no control focused.
	a.shortcuts(c)

	ui.Column(c).Fill().Background(tk.Background).LineHeight(design.LineHeight).Children(func() {
		// A session takes the window whole: no area bar, no page tabs, just the card or
		// the note. So does the welcome before a library opens, since there is
		// nothing yet to navigate — and the settings page, which is the app's
		// rather than the library's, keeps the frame.
		if a.framed() {
			shell.View(c, a.shellDeps(c), func() { a.stage(c, tk) })
		} else {
			a.stage(c, tk)
		}
		// The overlays come last: each takes the window's keyboard while it
		// shows, and the one opened last is the one on top.
		a.paletteView(c, tk)
		a.keysView(c, tk)
		a.importView(c, tk)
		a.exportView(c, tk)
		a.recallScopeView(c)
		a.relinkView(c)
		a.cardEditView(c, tk)
		a.cardDetailView(c, tk)
	})
}

// framed reports whether the window draws its frame around the stage. A session
// takes the window whole, and so does the welcome before a library opens: there
// is nothing for the bar to navigate yet. The settings page is the app's, not the
// library's, so it keeps the frame without one.
func (a *App) framed() bool {
	if a.takingOver() {
		return false
	}
	if a.area == areaSettings {
		return true
	}
	return a.lib != nil && !a.start && a.openErr == nil
}

// stage draws the page on screen. One area — or one page of it — replacing
// another fades in and rises, played by the count the navigation keeps, and the
// page itself asks the app for nothing but what a load path already left.
func (a *App) stage(c *ui.Context, tk design.Tokens) {
	stage := ui.Column(c).Grow(1).MinWidth(0)
	rise := stage.Keyframes("area", design.ModeFrames, ui.KeyframeOptions{Run: a.anim.mode})
	stage.Opacity(rise).Translate(0, design.Rise*(1-rise)).Children(func() {
		switch {
		case a.openErr != nil:
			a.libraryErrorView(c, tk)
		case a.area == areaSettings:
			// The settings page does not need a library: a first run turns
			// reminders and update checks on before it makes one.
			a.viewPage(c)
		case a.start:
			a.startView(c)
		case a.session == sessionReview:
			a.reviewView(c, tk)
		case a.session == sessionReading:
			a.readingView(c)
		case a.plugin.Page.ID != "":
			a.pluginPageView(c)
		case a.area == areaToday:
			a.todayView(c)
		default:
			a.viewPage(c)
		}
	})
}

// viewPage draws the page the route names, from the one table every page is
// declared in. An area with no pages of its own never asks.
func (a *App) viewPage(c *ui.Context) {
	if p, ok := pageOf(a.area, a.sub); ok {
		p.view(a, c)
	}
}

// currentPage is the page the window is on. A place the table does not declare —
// today, a plugin's page — is the zero page, with no name and no word of its own:
// the area's own screen answers for it.
func (a *App) currentPage() page {
	p, _ := pageOf(a.area, a.sub)
	return p
}

// statsDeps is what the statistics pages ask of the app: the review data the
// last load derived, the two ways a block reaches beyond it, and what runs a
// plugin's command.
func (a *App) statsDeps(c *ui.Context) screenstats.Deps {
	return screenstats.Deps{
		Pages:      a.pageNav(c, areaStats),
		Items:      a.statsBlockItems(),
		PluginText: a.pluginText,
		Run:        a.runContribution,
	}
}

// shellDeps is the frame as the app hands it over: where the user is, what the
// areas count, and how to go somewhere. Every action is a callback; the frame
// reads no store.
func (a *App) shellDeps(c *ui.Context) shell.Deps {
	return shell.Deps{
		Title:       Name,
		Areas:       a.areaItems(c),
		Current:     a.areaChoice(),
		PluginTitle: a.pluginTitle(c),
		OnSelect:    func(item shell.Area) { a.selectArea(c, item) },
		OnPalette:   func() { a.openPalette(c) },
		Overflow:    func(menu *ui.Menu) { a.overflowMenu(c, menu) },
	}
}

// stageWidth is the room the stage has: the window. The frame no longer keeps a
// column beside it, and a page computes its columns from this one source.
func (a *App) stageWidth(w float32) float32 { return max(0, w) }

// pluginTitle is the page a plugin contributed, when that is the place; the bar
// shows it in place of the areas.
func (a *App) pluginTitle(c *ui.Context) string {
	if a.plugin.Page.ID == "" {
		return ""
	}
	return a.pluginText(c, a.plugin.Plugin, string(a.plugin.Page.Title))
}

// areaItems are the six areas, each with what its own queue holds: the mixed
// queue for today, the notes for writing, the due notes for reading, the due
// cards for recall. A count that is zero is no badge at all.
func (a *App) areaItems(c *ui.Context) []shell.Item {
	msgs := m(c)
	counts := a.queueCounts()
	return []shell.Item{
		{ID: shell.Today, Label: msgs.AreaToday(), Icon: "inbox", Count: counts.Cards + counts.Reading},
		{ID: shell.Write, Label: msgs.AreaWrite(), Icon: "notebook-pen", Count: len(a.data.notes)},
		{ID: shell.Read, Label: msgs.AreaRead(), Icon: "book-open", Count: counts.Reading},
		{ID: shell.Recall, Label: msgs.AreaRecall(), Icon: "layers", Count: counts.Cards},
		{ID: shell.Stats, Label: msgs.AreaStats(), Icon: "chart-column"},
		{ID: shell.Settings, Label: msgs.AreaSettings(), Icon: "settings"},
	}
}

// pageArea is a contributed page's id and its route: one stable name for
// the area bar's choice and the page.
func pageArea(page contrib.PageRef) shell.Area {
	return shell.Area("plugin/" + page.Plugin + "/" + page.Page.ID)
}

// areaChoice is the area that is chosen. A plugin page has no area of its own;
// the bar shows its title instead of the tabs.
func (a *App) areaChoice() shell.Area { return areaName(a.area) }

// selectArea goes where the area tab was told to go: an area at its first
// page.
func (a *App) selectArea(c *ui.Context, item shell.Area) {
	for _, area := range []areaID{areaToday, areaWrite, areaRead, areaRecall, areaStats, areaSettings} {
		if areaName(area) == item {
			a.goTo(area, defaultSub(area))
			return
		}
	}
}

// pageCount is what a page's tab counts, read from the data the last load left:
// zero for a page whose number is not a queue or a list of its own.
func (a *App) pageCount(p page) int {
	switch p.sub {
	case subNoteList:
		return len(a.data.notes)
	case subRecallQueue:
		return a.queueCounts().Cards
	case subRecallCards:
		return len(a.data.cards)
	case subRecallTypes:
		return len(a.typeList)
	case subRecallRelink:
		return len(a.lostCards)
	case subReadQueue:
		return a.queueCounts().Reading
	}
	return 0
}

// pageNav is an area's pages as the page on screen draws them under its own
// head: every page the area offers, the one up marked, and the choice sent
// through the same setSub the frame's band used — so back, deep links and a
// plugin's when expression read one route either way. An area's detail state —
// the document — is not a page beside the others and never draws the row.
func (a *App) pageNav(c *ui.Context, area areaID) kit.PageNav {
	msgs := m(c)
	pages := pagesOf(area)
	tabs := make([]kit.PageTab, 0, len(pages))
	for _, p := range pages {
		tabs = append(tabs, kit.PageTab{ID: p.name, Label: p.label(msgs), Count: a.pageCount(p)})
	}
	return kit.PageNav{
		Label:   msgs.Subnav(),
		Tabs:    tabs,
		Current: a.currentPage().name,
		Open:    func(name string) { a.setSub(subOfName(area, name)) },
	}
}
