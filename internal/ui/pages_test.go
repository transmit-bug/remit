package ui

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/ui/design"
	"github.com/transmit-bug/remit/locales"
)

// TestEveryPageIsDeclaredOnce is the table's own contract. A page the enum names
// but the table leaves out has no name and no label: a link that spells it lands
// on the area's first page, and the breadcrumb shows a blank segment. A name
// repeated inside one area sends that link to whichever row the table reaches
// first.
func TestEveryPageIsDeclaredOnce(t *testing.T) {
	if got, want := len(pageTable), 26; got != want {
		t.Fatalf("the table declares %d pages, want %d", got, want)
	}
	type key struct {
		area areaID
		sub  subID
	}
	places := map[key]bool{}
	for _, p := range pageTable {
		if p.name == "" {
			t.Errorf("%v has no stable name", p.sub)
		}
		if p.label == nil {
			t.Errorf("%s has no label", p.name)
		}
		if p.view == nil {
			t.Errorf("%s has no view", p.name)
		}
		switch p.form {
		case formPaper, formWorkspace, formSplit:
		default:
			t.Errorf("%s has form %v, which the stage has no arrangement for", p.name, p.form)
		}
		if places[key{p.area, p.sub}] {
			t.Errorf("%s appears twice in %v", p.name, areaName(p.area))
		}
		places[key{p.area, p.sub}] = true
	}
	// A name is unique inside one area: two areas share "queue" and "review".
	byName := map[areaID]map[string]bool{}
	for _, p := range pageTable {
		if byName[p.area] == nil {
			byName[p.area] = map[string]bool{}
		}
		if byName[p.area][p.name] {
			t.Errorf("%v has two pages named %q", areaName(p.area), p.name)
		}
		byName[p.area][p.name] = true
	}
}

// TestThePageNamesAreTheContract pins the vocabulary a link and a plugin's when
// expression spell: a deep link saved on someone's disk is #/area/sub, and the
// settings area keys its own pages by name. Renaming a page silently breaks both,
// and this is the test that says so.
func TestThePageNamesAreTheContract(t *testing.T) {
	want := map[areaID][]string{
		areaWrite:    {"notes", "list", "search", "tags", "assets", "templates", "tree"},
		areaRead:     {"queue", "archive"},
		areaRecall:   {"queue", "cards", "types", "presets", "history", "relink"},
		areaStats:    {"overview", "heatmap", "forecast"},
		areaSettings: {"appearance", "review", "budget", "keys", "plugins", "agent", "update", "about"},
	}
	for area, names := range want {
		for _, name := range names {
			p, ok := pageOfName(area, name)
			if !ok {
				t.Errorf("%v has no page named %q", areaName(area), name)
				continue
			}
			if got := subOfName(area, name); got != p.sub {
				t.Errorf("%v/%s resolves to %v, want %v", areaName(area), name, got, p.sub)
			}
			if got := p.name; got != name {
				t.Errorf("%v's page %v spells itself %q, want %q", areaName(area), p.sub, got, name)
			}
			if got := p.label(locales.In("en")); got == "" {
				t.Errorf("%v/%s shows no word", areaName(area), name)
			}
		}
	}
	// A name the area does not have lands on its first page rather than nowhere.
	if got := subOfName(areaRecall, "no-such-page"); got != subRecallQueue {
		t.Errorf("an unknown page lands on %v, want the area's first", got)
	}
}

// TestEveryPageIsOneClickAway: each page's own word in the sub-navigation goes
// there, and the area's first page brings the window back — at the size the
// window opens at and at its minimum. A row drawn from a list of its own sends
// the click to the wrong place or nowhere, and a page the row cannot leave
// strands the user in it.
func TestEveryPageIsOneClickAway(t *testing.T) {
	msgs := locales.In("en")
	for _, size := range windowSizes {
		t.Run(size.name, func(t *testing.T) {
			a, _, tt := openApp(t)
			tt.SetSize(size.w, size.h)
			settle(tt)
			for _, area := range []areaID{areaWrite, areaRead, areaRecall, areaStats, areaSettings} {
				pages := pagesOf(area)
				first := pages[0]
				a.setArea(area, first.sub)
				settle(tt)
				for _, p := range pages[1:] {
					if err := tt.Click(p.label(msgs)); err != nil {
						t.Fatalf("%v's row has no %q page: %v", areaName(area), p.name, err)
					}
					settle(tt)
					if a.area != p.area || a.sub != p.sub {
						t.Fatalf("%v's %q page clicked to %v/%v", areaName(area), p.name, a.area, a.sub)
					}
					if err := tt.Click(first.label(msgs)); err != nil {
						t.Fatalf("%v/%s leaves no word to click back: %v", areaName(area), p.name, err)
					}
					settle(tt)
					if a.area != first.area || a.sub != first.sub {
						t.Fatalf("%v/%s was left for %v/%v, want %s", areaName(area), p.name, a.area, a.sub, first.name)
					}
				}
			}
		})
	}
}

// TestEveryPageDrawsAtBothSizes walks the whole table at the two sizes the
// window is judged at (docs/ui-layout-rules.md §8). A page whose view reads what
// no load path derived panics on the way in, and a page that draws nothing at
// 720×520 is one a user cannot use — neither is visible to the tests that visit
// only the pages they open themselves.
func TestEveryPageDrawsAtBothSizes(t *testing.T) {
	for _, size := range []struct {
		name string
		w, h int
	}{{"the size the window opens at", 1024, 720}, {"the minimum", 720, 520}} {
		a, _, tt := openApp(t)
		tt.SetSize(size.w, size.h)
		settle(tt)
		for _, p := range pageTable {
			a.setArea(p.area, p.sub)
			settle(tt)
			if tt.FramePending() {
				t.Errorf("%s never settles at %s", p.name, size.name)
			}
			if p.detail {
				// A document is entered from its list, not offered as a page
				// of the area; the frame still had to draw it.
				continue
			}
			label := p.label(locales.In("en"))
			if label == "" {
				t.Fatalf("%s has no word to show", p.name)
			}
			assertControl(t, tt, size.w, size.h, label)
		}
	}
}

// The write area's six pages move under the page's own head: every page is a
// tab on every other, a click switches in place, and Back returns to the page
// left. The document is a detail of the area rather than a page beside the
// others, so it draws no tabs.
func TestPageTabsSwitchWithinTheArea(t *testing.T) {
	msgs := locales.In("en")
	a, _, tt := openApp(t)
	tt.Key(ui.Cmd, ui.Key2)
	settle(tt)
	if a.area != areaWrite || a.sub != subNoteList {
		t.Fatalf("⌘2 landed on %v/%v, want the notes list", a.area, a.sub)
	}
	for _, p := range pagesOf(areaWrite) {
		if _, ok := tt.AccessByRole(ui.RoleTab, p.label(msgs)); !ok {
			t.Errorf("the list page has no %q tab; texts %q", p.name, tt.Texts())
		}
	}
	if err := tt.Click(msgs.WriteTagsTitle()); err != nil {
		t.Fatalf("the tags tab is not clickable: %v", err)
	}
	settle(tt)
	if a.sub != subTags {
		t.Fatalf("the tags tab landed on %v, want tags", a.sub)
	}
	if err := tt.Click(msgs.WriteAssetsTitle()); err != nil {
		t.Fatalf("the assets tab is not clickable from tags: %v", err)
	}
	settle(tt)
	if a.sub != subAssets {
		t.Fatalf("the assets tab landed on %v, want assets", a.sub)
	}
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.sub != subTags {
		t.Errorf("Back returned to %v, want the tags page it was left from", a.sub)
	}
}

// The tabs stay on the page's axis and inside its measure at every sample, and
// they are one row: a page count is a tab's badge, not a second line. The shell
// contributes no band to the write area, so the only page-tab list on screen is
// the page's own.
func TestPageTabsStayWithinTheMeasure(t *testing.T) {
	msgs := locales.In("en")
	for _, size := range []struct {
		name string
		w, h int
	}{
		{"the size the window opens at", 1024, 720},
		{"the minimum", 720, 520},
		{"wide", 1440, 900},
	} {
		t.Run(size.name, func(t *testing.T) {
			a, _, tt := openApp(t)
			tt.SetSize(size.w, size.h)
			tt.Key(ui.Cmd, ui.Key2)
			settle(tt)

			head, ok := tt.Find(msgs.ModeNotes())
			if !ok {
				t.Fatalf("the notes page has no head; texts %q", tt.Texts())
			}
			tabs, ok := tt.Access(msgs.Subnav())
			if !ok {
				t.Fatalf("the write area draws no page tabs; texts %q", tt.Texts())
			}
			room := min(float32(size.w)-2*design.SpaceXL, design.ListWidth)
			if tabs.Bounds.W > room+1 {
				t.Errorf("the tabs are %v wide in a %v measure", tabs.Bounds.W, room)
			}
			if tabs.Bounds.X < head.X-1 || tabs.Bounds.X+tabs.Bounds.W > head.X+room+1 {
				t.Errorf("the tabs span %v…%v, outside the page's %v…%v",
					tabs.Bounds.X, tabs.Bounds.X+tabs.Bounds.W, head.X, head.X+room)
			}
			if tabs.Bounds.H > design.ControlHeight+1 {
				t.Errorf("the tabs are %v tall: they wrapped or grew a second row", tabs.Bounds.H)
			}
			first, ok := tt.AccessByRole(ui.RoleTab, msgs.ModeNotes())
			if !ok {
				t.Fatalf("the notes tab is missing; texts %q", tt.Texts())
			}
			last, ok := tt.AccessByRole(ui.RoleTab, msgs.WriteTreeTitle())
			if !ok {
				t.Fatalf("the tree tab is missing; texts %q", tt.Texts())
			}
			if mid := first.Bounds.Y + first.Bounds.H/2; mid < last.Bounds.Y || mid > last.Bounds.Y+last.Bounds.H {
				t.Errorf("the tabs are not on one row: first %+v, last %+v", first.Bounds, last.Bounds)
			}

			// The list's count is still on its tab: the badge follows the
			// tab row's name and precedes the next page's.
			count := strconv.Itoa(len(a.data.notes))
			texts := tt.Texts()
			start := -1
			for i, text := range texts {
				if text == msgs.Subnav() {
					start = i
					break
				}
			}
			badge := false
			for _, text := range texts[start+1:] {
				if text == msgs.WriteSearch() {
					break
				}
				if text == count {
					badge = true
					break
				}
			}
			if !badge {
				t.Errorf("the notes tab does not carry the library's %s notes; texts %q", count, texts)
			}
		})
	}
}

// The document keeps no page tabs: it is entered from a page and left by Back,
// so the area's pages do not compete with the note for the row.
func TestDocumentHasNoPageTabs(t *testing.T) {
	msgs := locales.In("en")
	_, _, tt := openApp(t)
	tt.Key(ui.Cmd, ui.Key2)
	settle(tt)
	openNote(t, tt, "Memory and recall")
	if _, ok := tt.Access(msgs.Subnav()); ok {
		t.Errorf("the document draws the area's page tabs; texts %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, msgs.ModeNotes()); ok {
		t.Errorf("the document's page is a tab; texts %q", tt.Texts())
	}
}

// The recall area's six pages move under the page's own head, as the write
// area's do: every page is a tab on every other, a click switches in place, and
// Back returns to the page left. The frame draws no band for the area.
func TestRecallPageTabsSwitchWithinTheArea(t *testing.T) {
	msgs := locales.In("en")
	a, _, tt := openApp(t)
	tt.Key(ui.Cmd, ui.Key4)
	settle(tt)
	if a.area != areaRecall || a.sub != subRecallQueue {
		t.Fatalf("⌘4 landed on %v/%v, want the queue", a.area, a.sub)
	}
	for _, p := range pagesOf(areaRecall) {
		if _, ok := tt.AccessByRole(ui.RoleTab, p.label(msgs)); !ok {
			t.Errorf("the queue page has no %q tab; texts %q", p.name, tt.Texts())
		}
	}
	if err := tt.Click(msgs.CardsPage()); err != nil {
		t.Fatalf("the cards tab is not clickable: %v", err)
	}
	settle(tt)
	if a.sub != subRecallCards {
		t.Fatalf("the cards tab landed on %v, want cards", a.sub)
	}
	if err := tt.Click(msgs.HistoryPage()); err != nil {
		t.Fatalf("the history tab is not clickable from cards: %v", err)
	}
	settle(tt)
	if a.sub != subRecallHistory {
		t.Fatalf("the history tab landed on %v, want history", a.sub)
	}
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.sub != subRecallCards {
		t.Errorf("Back returned to %v, want the cards page it was left from", a.sub)
	}
}

// The recall tabs stay inside each page's measure and move sideways rather than
// wrapping: one row at every sampled window, the counts on the tabs, and the
// last page still reachable at the minimum.
func TestRecallPageTabsStayWithinTheMeasure(t *testing.T) {
	msgs := locales.In("en")
	for _, size := range []struct {
		name string
		w, h int
	}{
		{"the size the window opens at", 1024, 720},
		{"the minimum", 720, 520},
		{"wide", 1440, 900},
	} {
		t.Run(size.name, func(t *testing.T) {
			a, _, tt := openApp(t)
			tt.SetSize(size.w, size.h)
			tt.Key(ui.Cmd, ui.Key4)
			settle(tt)

			for _, p := range pagesOf(areaRecall) {
				a.setArea(areaRecall, p.sub)
				settle(tt)
				tabs, ok := tt.Access(msgs.Subnav())
				if !ok {
					t.Fatalf("%s draws no page tabs; texts %q", p.name, tt.Texts())
				}
				room := float32(size.w) - 2*design.SpaceXL
				if tabs.Bounds.W > room+1 {
					t.Errorf("%s's tabs are %v wide in a %v measure", p.name, tabs.Bounds.W, room)
				}
				if tabs.Bounds.X < design.SpaceXL-1 ||
					tabs.Bounds.X+tabs.Bounds.W > float32(size.w)-design.SpaceXL+1 {
					t.Errorf("%s's tabs span %v…%v, outside the page's measure",
						p.name, tabs.Bounds.X, tabs.Bounds.X+tabs.Bounds.W)
				}
				if tabs.Bounds.H > design.ControlHeight+1 {
					t.Errorf("%s's tabs are %v tall: they wrapped or grew a second row",
						p.name, tabs.Bounds.H)
				}
				first, ok := tt.AccessByRole(ui.RoleTab, pagesOf(areaRecall)[0].label(msgs))
				if !ok {
					t.Fatalf("%s has no first tab; texts %q", p.name, tt.Texts())
				}
				second, ok := tt.AccessByRole(ui.RoleTab, pagesOf(areaRecall)[1].label(msgs))
				if !ok {
					t.Fatalf("%s has no second tab; texts %q", p.name, tt.Texts())
				}
				if first.Bounds.Y != second.Bounds.Y {
					t.Errorf("%s's tabs are not on one row: %+v %+v", p.name, first.Bounds, second.Bounds)
				}
			}

			// The queue holds the day's cards, so its tab carries that count.
			a.setArea(areaRecall, subRecallQueue)
			settle(tt)
			if !tt.HasText(strconv.Itoa(a.queueCounts().Cards)) {
				t.Errorf("the queue tab does not carry the %d cards due; texts %q",
					a.queueCounts().Cards, tt.Texts())
			}
			if size.w > 720 {
				return
			}
			// The minimum window cannot hold six tabs with their counts, so the
			// row scrolls: the last page is still one gesture away.
			tabs, _ := tt.Access(msgs.Subnav())
			tt.Scroll(float32(size.w)/2, tabs.Bounds.Y+tabs.Bounds.H/2, 2000, 0)
			tt.Advance(300 * time.Millisecond)
			if err := tt.Click(msgs.RelinkPage()); err != nil {
				t.Fatalf("the sideways scroll never reached the last page: %v", err)
			}
			settle(tt)
			if a.sub != subRecallRelink {
				t.Errorf("the sideways scroll landed on %v, want the broken links", a.sub)
			}
		})
	}
}

// The recall area draws no sub-navigation band: exactly one page-tab row is on
// screen, and it is the page's own, inside its measure rather than across the
// window.
func TestRecallDrawsNoSubnavBand(t *testing.T) {
	msgs := locales.In("en")
	_, _, tt := openApp(t)
	tt.Key(ui.Cmd, ui.Key4)
	settle(tt)

	rows := 0
	for _, info := range tt.AccessAll() {
		if info.Name == msgs.Subnav() {
			rows++
		}
	}
	if rows != 1 {
		t.Errorf("the recall area draws %d page-tab rows, want the page's one", rows)
	}
}

// Every remaining area draws its own page tabs too: read, stats and settings
// keep one row inside the page's measure at every sampled window, and the last
// page is still reachable when the row must scroll.
func TestAreaPageTabsStayWithinTheMeasure(t *testing.T) {
	msgs := locales.In("en")
	areas := []struct {
		area areaID
		cap  float32
	}{
		{areaRead, design.ListWidth},
		{areaStats, design.PaperWidth},
		{areaSettings, design.SettingsWidth},
	}
	for _, size := range []struct {
		name string
		w, h int
	}{
		{"the size the window opens at", 1024, 720},
		{"the minimum", 720, 520},
		{"wide", 1440, 900},
	} {
		t.Run(size.name, func(t *testing.T) {
			for _, entry := range areas {
				a, _, tt := openApp(t)
				tt.SetSize(size.w, size.h)
				pages := pagesOf(entry.area)
				for _, p := range pages {
					a.setArea(entry.area, p.sub)
					settle(tt)
					tabs, ok := tt.Access(msgs.Subnav())
					if !ok {
						t.Fatalf("%v/%s draws no page tabs; texts %q", areaName(entry.area), p.name, tt.Texts())
					}
					width := min(float32(size.w)-2*design.SpaceXL, entry.cap)
					if tabs.Bounds.W > width+1 {
						t.Errorf("%v/%s's tabs are %v wide in a %v measure",
							areaName(entry.area), p.name, tabs.Bounds.W, width)
					}
					left := (float32(size.w) - width) / 2
					if tabs.Bounds.X < left-1 || tabs.Bounds.X+tabs.Bounds.W > left+width+1 {
						t.Errorf("%v/%s's tabs span %v…%v, outside %v…%v",
							areaName(entry.area), p.name, tabs.Bounds.X, tabs.Bounds.X+tabs.Bounds.W,
							left, left+width)
					}
					if tabs.Bounds.H > design.ControlHeight+1 {
						t.Errorf("%v/%s's tabs are %v tall: they wrapped",
							areaName(entry.area), p.name, tabs.Bounds.H)
					}
					first, ok := tt.AccessByRole(ui.RoleTab, pages[0].label(msgs))
					if !ok {
						t.Fatalf("%v/%s has no first tab; texts %q", areaName(entry.area), p.name, tt.Texts())
					}
					second, ok := tt.AccessByRole(ui.RoleTab, pages[1].label(msgs))
					if !ok {
						t.Fatalf("%v/%s has no second tab; texts %q", areaName(entry.area), p.name, tt.Texts())
					}
					if first.Bounds.Y != second.Bounds.Y {
						t.Errorf("%v/%s's tabs are not on one row: %+v %+v",
							areaName(entry.area), p.name, first.Bounds, second.Bounds)
					}
				}
				// The last page is one gesture away at the minimum window.
				if size.w > 720 {
					continue
				}
				a.setArea(entry.area, defaultSub(entry.area))
				settle(tt)
				tabs, _ := tt.Access(msgs.Subnav())
				tt.Scroll(float32(size.w)/2, tabs.Bounds.Y+tabs.Bounds.H/2, 2000, 0)
				tt.Advance(300 * time.Millisecond)
				last := pages[len(pages)-1]
				if err := tt.Click(last.label(msgs)); err != nil {
					t.Fatalf("%v's last page is not reachable: %v", areaName(entry.area), err)
				}
				settle(tt)
				if a.sub != last.sub {
					t.Errorf("%v scrolled to %v, want %s", areaName(entry.area), a.sub, last.name)
				}
			}
		})
	}
}

// One band's worth of navigation, and only one: an area with pages draws its
// own row, and Today draws none.
func TestEveryAreaDrawsItsOwnPageTabs(t *testing.T) {
	msgs := locales.In("en")
	a, _, tt := openApp(t)
	for _, area := range []areaID{areaToday, areaWrite, areaRead, areaRecall, areaStats, areaSettings} {
		a.setArea(area, defaultSub(area))
		settle(tt)
		rows := 0
		for _, info := range tt.AccessAll() {
			if info.Name == msgs.Subnav() {
				rows++
			}
		}
		want := 1
		if area == areaToday {
			want = 0
		}
		if rows != want {
			t.Errorf("%v draws %d page-tab rows, want %d", areaName(area), rows, want)
		}
	}
}

// Back returns to the page each area's tabs were left from, in read, stats and
// settings as in write and recall.
func TestAreaPageTabsGoBack(t *testing.T) {
	msgs := locales.In("en")
	for _, area := range []areaID{areaRead, areaStats, areaSettings} {
		a, _, tt := openApp(t)
		pages := pagesOf(area)
		a.setArea(area, pages[0].sub)
		settle(tt)
		clickPageTab(t, tt, pages[1].label(msgs))
		settle(tt)
		if a.sub != pages[1].sub {
			t.Fatalf("%v's second tab landed on %v, want %s", areaName(area), a.sub, pages[1].name)
		}
		tt.Key(0, ui.KeyEscape)
		settle(tt)
		if a.sub != pages[0].sub {
			t.Errorf("%v's Back returned to %v, want %s", areaName(area), a.sub, pages[0].name)
		}
	}
}
