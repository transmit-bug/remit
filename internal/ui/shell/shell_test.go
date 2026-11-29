package shell_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/ui/shell"
)

// frame is a window with the shell around an empty stage.
func frame(d shell.Deps) func(*ui.Context) {
	return func(c *ui.Context) {
		ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
			shell.View(c, d, func() {})
		})
	}
}

// areas are the six areas with the counts of the stores they lead to.
func areas() []shell.Item {
	return []shell.Item{
		{ID: shell.Today, Label: "Today", Icon: "inbox", Count: 6},
		{ID: shell.Write, Label: "Write", Icon: "notebook-pen", Count: 3},
		{ID: shell.Read, Label: "Read", Icon: "book-open"},
		{ID: shell.Recall, Label: "Recall", Icon: "layers", Count: 4},
		{ID: shell.Stats, Label: "Stats", Icon: "chart-column"},
		{ID: shell.Settings, Label: "Settings", Icon: "settings"},
	}
}

// The areas are tabs on the one bar: a click names the area, and the arrows
// move the choice within the tab list.
func TestAreaTabsChooseAnArea(t *testing.T) {
	var picked []shell.Area
	d := shell.Deps{
		Title: "Remit", Areas: areas(), Current: shell.Today,
		OnSelect: func(a shell.Area) { picked = append(picked, a) },
	}
	tt := ui.NewTester(frame(d), 1024, 720)
	tt.Frame()

	if err := tt.Click("Recall"); err != nil {
		t.Fatalf("the area tab is not clickable: %v", err)
	}
	if len(picked) != 1 || picked[0] != shell.Recall {
		t.Fatalf("the tab reported %v, want recall", picked)
	}

	// The tab list is one tab stop, and the arrows choose within it.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if len(picked) < 2 {
		t.Fatalf("the arrow keys chose nothing: %v", picked)
	}
	if last := picked[len(picked)-1]; last == shell.Recall {
		t.Errorf("the arrow key kept the same area")
	}
}

// Each area's count is its queue's: a zero count has no badge at all.
func TestAreaTabsCarryCounts(t *testing.T) {
	tt := ui.NewTester(frame(shell.Deps{Title: "Remit", Areas: areas(), Current: shell.Today}), 1024, 720)
	tt.Frame()
	for _, want := range []string{"6", "3", "4"} {
		if !tt.HasText(want) {
			t.Errorf("the bar has no count %q; texts %q", want, tt.Texts())
		}
	}
	if tt.HasText("0") {
		t.Errorf("an empty area shows a zero; texts %q", tt.Texts())
	}
}

// The areas are a group centered in the window: the left and right zones take
// equal shares, so the first and last tab are symmetric about the center.
func TestAreaTabsSitInTheMiddle(t *testing.T) {
	for _, width := range []int{1024, 1440} {
		tt := ui.NewTester(frame(shell.Deps{Title: "Remit", Areas: areas(), Current: shell.Today}), width, 720)
		tt.Frame()
		first, ok := tt.Access("Today")
		if !ok {
			t.Fatalf("the first tab is missing; texts %q", tt.Texts())
		}
		last, ok := tt.Access("Settings")
		if !ok {
			t.Fatalf("the last tab is missing; texts %q", tt.Texts())
		}
		left := first.Bounds.X
		right := last.Bounds.X + last.Bounds.W
		if mid := (left + right) / 2; mid < float32(width)/2-48 || mid > float32(width)/2+48 {
			t.Errorf("the areas are centered at %v, want about %v", mid, float32(width)/2)
		}
	}
}

// More areas than the bar holds become a menu naming the current one: adding
// an area never breaks the row or pushes a control out of the window.
func TestAreaMenuWhenTheBarCannotHoldThem(t *testing.T) {
	var many []shell.Item
	for i := 1; i <= 12; i++ {
		many = append(many, shell.Item{ID: shell.Area(fmt.Sprintf("area%d", i)), Label: fmt.Sprintf("Area%d", i)})
	}
	var picked []shell.Area
	tt := ui.NewTester(frame(shell.Deps{
		Title: "Remit", Areas: many, Current: many[0].ID,
		OnSelect: func(a shell.Area) { picked = append(picked, a) },
	}), 720, 520)
	tt.Frame()
	if err := tt.Click("Area1"); err != nil {
		t.Fatalf("the area menu is not clickable: %v", err)
	}
	if err := tt.ChooseMenuItem("Area12"); err != nil {
		t.Fatalf("the last area is not in the menu: %v", err)
	}
	if len(picked) != 1 || picked[0] != many[11].ID {
		t.Fatalf("the menu reported %v, want the last area", picked)
	}
}

// A plugin page has no area of its own: its title takes the middle of the bar
// and the area tabs go, so the page is still named without a breadcrumb.
func TestPluginTitleReplacesTheAreaTabs(t *testing.T) {
	tt := ui.NewTester(frame(shell.Deps{
		Title: "Remit", Areas: areas(), Current: shell.Recall, PluginTitle: "Board",
	}), 1024, 720)
	tt.Frame()
	if !tt.HasText("Board") {
		t.Fatalf("the plugin page is not named; texts %q", tt.Texts())
	}
	if tt.HasText("Today") || tt.HasText("Settings") {
		t.Errorf("the area tabs are still drawn on a plugin page; texts %q", tt.Texts())
	}
}
