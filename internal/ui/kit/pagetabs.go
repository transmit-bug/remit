package kit

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/ui/design"
)

// PageTab is one page as a page-tab row shows it: the id navigation knows it by,
// the word in the window's language, and the count it carries. A count of zero
// draws no badge.
type PageTab struct {
	ID    string
	Label string
	Count int
}

// PageNav is an area's pages as one of its pages draws them: the row's word
// list, the page marked up, and where a choice goes. The zero value draws
// nothing, so a screen handed no navigation stays a single page.
type PageNav struct {
	// Label names the row for assistive technology, in the frame's language.
	Label string
	// Tabs are the pages in tab order, with the counts the data gives them.
	Tabs []PageTab
	// Current is the page the tabs mark as up.
	Current string
	// Open switches to the page named.
	Open func(string)
}

// Draw puts the row under the page's own head, inside the measure the page
// gives it. Fewer than two pages draw nothing: a page beside no other is the
// head's own name, not a tab. A page entered from another — the document — is
// never in the row, since the area does not offer it as a page beside it.
func (n PageNav) Draw(c *ui.Context, tk design.Tokens) {
	if len(n.Tabs) < 2 || n.Open == nil {
		return
	}
	PageTabs(c, tk, n.Label, n.Tabs, n.Current, n.Open)
}

// PageTabs draws the pages of the area on screen under the page's own head: a
// row of words with their counts and an accent underline on the page up. The row
// scrolls sideways inside the measure it is given, so it never wraps and never
// pushes the window wider; ui.TabsBase is the keyboard — one tab stop, arrows,
// Home and End.
//
// Composed rather than taken from a widget (checked against MyGo v0.10.0):
// ui.Tabs draws the theme's own tab look and no count beside a word, while the
// area's navigation needs the page's count on the tab and the row inside a
// page's measure rather than across the window.
func PageTabs(c *ui.Context, tk design.Tokens, label string, tabs []PageTab, current string, onChoose func(string)) ui.Element {
	chosen := 0
	for i, tab := range tabs {
		if tab.ID == current {
			chosen = i
			break
		}
	}
	clicked := ""
	row := ui.ScrollHorizontal(c).FillWidth().Height(tk.Control).Shrink(0).Label(label)
	var list ui.Element
	row.Children(func() {
		base := ui.TabsBase(c, &chosen, len(tabs))
		list = base.List.AlignItems(ui.Stretch).Gap(tk.SpaceXS).Shrink(0)
		list.Children(func() {
			for i, tab := range tabs {
				face := base.Tab(i)
				if face.Clicked() {
					clicked = tab.ID
				}
				pageTab(c, tk, face, tab, i == chosen)
			}
		})
	})
	switch {
	case clicked != "":
		if onChoose != nil {
			onChoose(clicked)
		}
	case list.Changed() && chosen >= 0 && chosen < len(tabs):
		if onChoose != nil {
			onChoose(tabs[chosen].ID)
		}
	}
	return row
}

// pageTab is one page: its word and count, the hover face, and the underline
// that grows and shrinks as the choice moves, so the mark follows the eye rather
// than blinking to the new page.
func pageTab(c *ui.Context, tk design.Tokens, tab ui.Element, page PageTab, chosen bool) {
	tab = HoverFace(c, tab.Height(tk.Control).Padding(0, tk.SpaceM).
		Radius(0).Justify(ui.Center).Label(page.Label))
	target := float32(0)
	if chosen {
		target = 1
	}
	mark := tab.AnimateTo("underline", target, design.ModeSwitch)
	colour := tk.TextMuted
	if chosen {
		colour = tk.Text
	}
	if tab.Hovered() && !chosen {
		tab.Background(tk.SurfaceHover)
	}
	tab.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(tk.SpaceXS).Children(func() {
			weight := 400
			if chosen {
				weight = 600
			}
			ui.Text(c, page.Label).FontSize(tk.TypeUI).
				FontWeight(weight).TextColor(colour).SingleLine()
			if page.Count > 0 {
				ui.Badge(c, strconv.Itoa(page.Count))
			}
		})
	})
	tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if mark <= 0 {
			return
		}
		room := max(1, r.W-2*tk.SpaceM)
		p.Fill(ui.Rect{
			X: r.X + (r.W-room*mark)/2,
			Y: r.Y + r.H - 2,
			W: room * mark,
			H: 2,
		}, tk.Accent, 1)
	})
}
