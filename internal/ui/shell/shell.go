// Package shell is the window's frame: one top bar with the stage under it.
//
// It is a leaf. It reads Deps, draws, and reports what the user chose through
// callbacks; it never reaches the store, a screen or package ui. The bar is a
// structure of three zones: the areas are ui.TabsBase in a horizontal scroll, the
// brand and the utilities are buttons. There is no navigation rail, sub-navigation
// or status line: every area's pages live inside its own pages, and the frame is
// one band.
package shell

import (
	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/ui/design"
)

// Area is an area's stable id: one of the six areas, or a plugin page's
// "plugin/<name>/<page>" as the app names it.
type Area string

// The six areas of the workbench, in the order the bar shows them.
const (
	Today    Area = "today"
	Write    Area = "write"
	Read     Area = "read"
	Recall   Area = "recall"
	Stats    Area = "stats"
	Settings Area = "settings"
)

// Item is one area on the bar: its word, its mark and its count.
type Item struct {
	ID    Area
	Label string
	// Icon is a name design.Icon resolves; an empty one draws no icon.
	Icon string
	// Count is the badge's number. Zero draws no badge: an empty queue is
	// quiet, not a zero to read.
	Count int
}

// Deps is everything the frame draws and every action it reports. The app
// resolves the catalog and the counts; the frame reads nothing else.
type Deps struct {
	// Title names the window in the bars' accessible labels.
	Title string

	// Areas are the six areas in bar order.
	Areas []Item
	// PluginTitle is a page a plugin contributed, when that is the place; it
	// replaces the area tabs in the bar. Empty draws the areas.
	PluginTitle string
	// Current is the area chosen.
	Current Area
	// OnSelect is told which item the user chose.
	OnSelect func(Area)

	// OnPalette opens the command palette; nil draws no search button.
	OnPalette func()
	// Overflow builds the ⋯ menu; nil draws no overflow button.
	Overflow func(menu *ui.Menu)
}

// View draws the frame around stage: the top bar and the stage.
func View(c *ui.Context, d Deps, stage func()) {
	tk := design.NewTokens(c.Theme())
	ui.Column(c).Fill().Background(tk.Background).Children(func() {
		topbar(c, tk, d)
		stage()
	})
}
