package shell

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/ui/design"
	"github.com/transmit-bug/remit/internal/ui/kit"
	"github.com/transmit-bug/remit/locales"
)

// topbar is the window's only navigation row: the brand on the left, the areas
// centered in their own scroll, and the page's actions, the palette and the
// overflow on the right. The left and right zones take equal shares of the room
// the areas do not use, so the areas stay centered as the window and the labels
// change.
func topbar(c *ui.Context, tk design.Tokens, d Deps) {
	msgs := locales.In(c.Locale())
	ui.Row(c).FillWidth().Height(tk.FrameHeight).Shrink(0).Padding(0, tk.SpaceL).
		AlignItems(ui.Center).Background(tk.Surface).
		BorderWidth(0, 0, tk.Hairline, 0).BorderColor(tk.Border).
		Label(msgs.Toolbar(d.Title)).Children(func() {
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(func() {
			brand(c, tk, d)
		})
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Justify(ui.Center).
			Children(func() {
				if d.PluginTitle != "" {
					ui.Text(c, d.PluginTitle).FontSize(tk.TypeUI).FontWeight(600).SingleLine()
					return
				}
				w, _ := c.Size()
				if w <= design.BreakpointNarrow || len(d.Areas) > maxAreaTabs {
					areaMenu(c, tk, d)
				} else {
					areaTabs(c, tk, d)
				}
			})
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Justify(ui.End).
			Gap(tk.SpaceS).Children(func() {
			if d.OnPalette != nil {
				iconButton(c, tk, msgs.SearchActions(), "search", d.OnPalette)
			}
			if d.Overflow != nil {
				overflow(c, tk, msgs, d)
			}
		})
	})
}

// brand is the quiet identity at the head of the bar: a mark whose colour is
// the product's accent, then the wordmark. It is a control because it goes
// home to Today.
func brand(c *ui.Context, tk design.Tokens, d Deps) {
	msgs := locales.In(c.Locale())
	button := ui.Button(c, "").Label(d.Title).Tooltip(msgs.AreaToday()).
		Height(tk.Control).Padding(0, tk.SpaceS).Radius(tk.RadiusControl).
		Justify(ui.Start)
	button.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(tk.SpaceS).Children(func() {
			ui.Box(c).Size(tk.SpaceXL+2, tk.SpaceXL+2).Radius(tk.RadiusControl).
				Background(tk.Accent).Center().Children(func() {
				tk.Icon(c, "notebook-pen", design.IconSmall).TextColor(tk.AccentText)
			})
			ui.Text(c, "Remit").FontSize(tk.TypeUI).FontWeight(650).
				LetterSpacing(-0.15).SingleLine()
		})
	})
	button.OnClick(func() {
		if d.OnSelect != nil {
			d.OnSelect(Today)
		}
	})
}

// maxAreaTabs is how many areas stay as tabs. A seventh area is one too many
// for a centered row at the smallest window: the bar becomes a menu that names
// the current area, so adding an area never breaks the layout.
const maxAreaTabs = 6

// areaTabs is the areas as one tab list: a click or an arrow chooses an area,
// and the group is centered between the brand and the utilities.
func areaTabs(c *ui.Context, tk design.Tokens, d Deps) {
	msgs := locales.In(c.Locale())
	chosen := 0
	for i, item := range d.Areas {
		if item.ID == d.Current {
			chosen = i
			break
		}
	}
	tabs := ui.TabsBase(c, &chosen, len(d.Areas))
	list := tabs.List.Gap(tk.SpaceXS).AlignItems(ui.Stretch).Shrink(0).
		Label(msgs.AreaNav())
	clicked := ""
	list.Children(func() {
		for i, item := range d.Areas {
			tab := tabs.Tab(i)
			if tab.Clicked() {
				clicked = string(item.ID)
			}
			areaTab(c, tk, tab, item, i == chosen)
		}
	})
	if clicked != "" {
		// A click on the area already chosen still means "take me to its first
		// page": the document is a detail of the write area, and its tab is how
		// the user leaves it.
		if d.OnSelect != nil {
			d.OnSelect(Area(clicked))
		}
	} else if list.Changed() && chosen >= 0 && chosen < len(d.Areas) && d.OnSelect != nil {
		d.OnSelect(d.Areas[chosen].ID)
	}
}

// areaMenu is the bar when there are more areas than tabs: one control naming
// the current area, opening every area with its count. It is a menu, not a
// second row, so the bar stays one band.
func areaMenu(c *ui.Context, tk design.Tokens, d Deps) {
	msgs := locales.In(c.Locale())
	current := ""
	for _, item := range d.Areas {
		if item.ID == d.Current {
			current = item.Label
			break
		}
	}
	if current == "" && len(d.Areas) > 0 {
		current = d.Areas[0].Label
	}
	button := ui.PopoverMenuButton(c, current, func(m *ui.Menu) {
		for _, item := range d.Areas {
			row := m.Item(item.Label)
			if item.Count > 0 {
				row.Trailing(badgeText(item.Count))
			}
			if row.Chosen() && d.OnSelect != nil {
				d.OnSelect(item.ID)
			}
		}
	}).Label(msgs.AreaNav()).MinHeight(tk.Control)
	button.Shrink(1)
}

// areaTab is one area: its word and its count. The chosen one keeps the accent
// wash and ink; the others are quiet until hovered.
func areaTab(c *ui.Context, tk design.Tokens, tab ui.Element, item Item, chosen bool) ui.Element {
	tab = kit.HoverFace(c, tab.Height(tk.Control).Padding(0, tk.SpaceM).
		Radius(tk.RadiusControl).Justify(ui.Center).Label(item.Label))
	if chosen {
		tab.Background(tk.Accent.Alpha(0.10)).TextColor(tk.Accent)
	} else if tab.Hovered() {
		tab.Background(tk.SurfaceHover)
	}
	colour := tk.TextMuted
	if chosen {
		colour = tk.Accent
	}
	tab.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(tk.SpaceXS).Children(func() {
			ui.Text(c, item.Label).FontSize(tk.TypeUI).
				FontWeight(weight(chosen)).TextColor(colour).SingleLine()
			if item.Count > 0 {
				ui.Badge(c, badgeText(item.Count))
			}
		})
	})
	return tab
}

// badgeText is a count as a badge reads it.
func badgeText(n int) string { return strconv.Itoa(n) }

// weight is the weight the chosen area's word takes, so the wash is not the
// only thing saying which area is up.
func weight(chosen bool) int {
	if chosen {
		return 600
	}
	return 400
}

// overflow is the bar's ⋯: the actions that are not worth a button here, and
// whatever the page's plugins contributed to it.
func overflow(c *ui.Context, tk design.Tokens, msgs locales.Messages, d Deps) {
	iconButton(c, tk, msgs.More(), "ellipsis", nil).Menu(d.Overflow)
}

// iconButton is the bar's icon-only action: a named hit area, a quiet face, and
// nothing but the icon until the pointer rests on it.
func iconButton(c *ui.Context, tk design.Tokens, label, icon string, click func()) ui.Element {
	button := ui.Button(c, "").Label(label).Tooltip(label).
		MinWidth(tk.Hit).MinHeight(tk.Hit).Justify(ui.Center).
		Radius(tk.RadiusControl).TextColor(tk.TextMuted)
	button.Children(func() { tk.Icon(c, icon, design.IconSmall) })
	if click != nil {
		button.OnClick(click)
	}
	return button
}
