package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/locales"
)

// The six areas are one key each, in bar order, and each key lands on that
// area's page: its own first page, with its own name in the path.
func TestAreaShortcutsSwitchAreas(t *testing.T) {
	msgs := locales.In("en")
	areas := []struct {
		key  ui.Key
		area string
		page string
		// want is what the area's first page shows.
		want string
	}{
		{ui.Key1, msgs.AreaToday(), "", msgs.TodayBudget()},
		{ui.Key2, msgs.AreaWrite(), msgs.ModeNotes(), msgs.NewNote()},
		{ui.Key3, msgs.AreaRead(), msgs.QueuePage(), msgs.ReadQueueEmpty()},
		{ui.Key4, msgs.AreaRecall(), msgs.QueuePage(), msgs.RecallStart()},
		{ui.Key5, msgs.AreaStats(), msgs.OverviewPage(), msgs.StatsTitle()},
		{ui.Key6, msgs.AreaSettings(), msgs.AppearancePage(), msgs.SettingsAppearanceLead()},
	}
	for _, size := range windowSizes {
		t.Run(size.name, func(t *testing.T) {
			a, _ := newTestApp(t)
			tt := ui.NewTester(a.View, size.w, size.h)
			settle(tt)

			// A library opens on today, which is a page of its own.
			if !tt.HasText(msgs.TodayBudget()) {
				t.Fatalf("the window did not open on today; texts %q", tt.Texts())
			}

			for _, area := range areas {
				tt.Key(ui.Cmd, area.key)
				tt.Advance(320 * time.Millisecond) // the page's entrance
				if !tt.HasText(area.want) {
					t.Fatalf("Cmd+%v did not show %s: missing %q; texts %q", area.key, area.area, area.want, tt.Texts())
				}
				if got := a.areaChoice(); string(got) != snake(area.area) && area.area != msgs.AreaToday() {
					t.Fatalf("the bar is on %q after Cmd+%v, want %q", got, area.key, area.area)
				}
				if area.page != "" && !tt.HasText(area.page) {
					t.Errorf("%s did not open on its %q page; texts %q", area.area, area.page, tt.Texts())
				}
			}
			if tt.FramePending() {
				t.Error("view still requests frames after it should settle")
			}
		})
	}
}

// snake is the id the rail holds for an area, from the label it shows: the
// mapping is the app's, and this is the test's own reading of it.
func snake(label string) string {
	return map[string]string{
		"Today": "today", "Write": "write", "Read": "read",
		"Recall": "recall", "Stats": "stats", "Settings": "settings",
	}[label]
}

// At the smallest window every control is on screen and clickable, not only
// present as text.
func TestMinimumSizeControls(t *testing.T) {
	a, _ := newTestApp(t)
	tt := ui.NewTester(a.View, 720, 520)
	settle(tt)

	// The frame fits: the area menu and the page's own controls.
	msgs := locales.In("en")
	for _, label := range []string{msgs.AreaNav(), "Search actions", "More"} {
		assertControl(t, tt, 720, 520, label)
	}

	// The recall queue the window opens on its key is usable at the smallest
	// size.
	recallQueue(tt)
	tt.Advance(320 * time.Millisecond)
	assertControl(t, tt, 720, 520, "Show answer")

	tt.Key(ui.Cmd, ui.Key2)
	tt.Advance(320 * time.Millisecond) // the card's exit
	for _, label := range []string{"New note", "A daily habit"} {
		assertControl(t, tt, 720, 520, label)
	}
	// A note is opened from the list; the document it opens is where a card is
	// made from.
	openNote(t, tt, "A daily habit")
	assertControl(t, tt, 720, 520, "Note title")

	// Making a card is a command now, reachable at the smallest window too. A
	// note opens with the caret at its end, so the paragraph it is in is the
	// last one.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("make card")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Card made from block 2") {
		t.Fatalf("Make card did not run at the minimum; texts %q", tt.Texts())
	}
	tt.Advance(5 * time.Second) // let the toast go

	recallQueue(tt)
	assertControl(t, tt, 720, 520, "Show answer")
	if err := tt.Click("Show answer"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Again", "Hard", "Good", "Easy", "Undo (U)", "Suspend (S)", "Edit note (E)"} {
		assertControl(t, tt, 720, 520, label)
	}
	if err := tt.Click("Good"); err != nil {
		t.Fatal(err)
	}
	assertControl(t, tt, 720, 520, "Show answer")

	tt.Key(ui.Cmd, ui.KeyK)
	assertControl(t, tt, 720, 520, locales.In("en").PaletteSearch())
	assertControl(t, tt, 720, 520, "Edit notes")
	tt.Advance(320 * time.Millisecond) // the palette's arrival
	if err := tt.Click("Edit notes"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(320 * time.Millisecond) // the screen's change
	if tt.HasText("Review cards") {
		t.Error("the palette stayed open after its row was clicked")
	}
	if !tt.HasText("Note title") {
		t.Error("the palette's action did not run")
	}
	tt.Advance(320 * time.Millisecond) // the card's transition

	if tt.FramePending() {
		t.Error("view still requests frames after it should settle")
	}
}

// The frame fits the smallest window: the bar's areas and controls, and the
// page's; the area tabs still switch by pointer.
func TestAppBarAtMinimumSize(t *testing.T) {
	a, _ := newTestApp(t)
	tt := ui.NewTester(a.View, 720, 520)
	settle(tt)

	msgs := locales.In("en")
	for _, label := range []string{Name, msgs.AreaNav(), msgs.More()} {
		assertControl(t, tt, 720, 520, label)
	}

	// The narrow bar is one area menu; every area is in it, and choosing one
	// still switches the page.
	for _, area := range []struct {
		name string
		want string
	}{
		{msgs.AreaRecall(), msgs.RecallStart()},
		{msgs.AreaStats(), msgs.StatsTitle()},
		{msgs.AreaSettings(), msgs.SettingsAppearanceLead()},
		{msgs.AreaWrite(), msgs.NewNote()},
	} {
		if err := tt.Click(msgs.AreaNav()); err != nil {
			t.Fatalf("the area menu is not clickable: %v", err)
		}
		if err := tt.ChooseMenuItem(area.name); err != nil {
			t.Fatalf("the area menu has no %q: %v", area.name, err)
		}
		tt.Advance(320 * time.Millisecond) // the page's entrance
		if !tt.HasText(area.want) {
			t.Fatalf("the bar did not switch to %s: missing %q; texts %q", area.name, area.want, tt.Texts())
		}
	}

	// The document's own controls are in the bar once a note is open: the area's
	// first page is the list, which has none of them.
	if _, ok := tt.Find(msgs.ViewEdit()); ok {
		t.Errorf("the notes list offers the document's controls; texts %q", tt.Texts())
	}
	openNote(t, tt, "Memory and recall")
	for _, label := range []string{msgs.ViewEdit(), msgs.ViewSplit(), msgs.ViewRead(), msgs.PanelTitle(), msgs.More()} {
		assertControl(t, tt, 720, 520, label)
	}
	if tt.FramePending() {
		t.Error("view still requests frames after it should settle")
	}
}

// One page in the dark: the same views draw from the dark theme.
func TestDark(t *testing.T) {
	a, _ := newTestApp(t)
	tt := ui.NewTester(a.View, 1024, 720)
	tt.SetDark(true)
	tt.Frame()
	recallQueue(tt)
	if !tt.HasText("Show answer") {
		t.Fatalf("dark review mode is incomplete; texts %q", tt.Texts())
	}

	tt.Key(ui.Cmd, ui.Key2)
	tt.Advance(320 * time.Millisecond) // the card's exit
	if !tt.HasText("New note") {
		t.Fatalf("the dark notes page is incomplete; texts %q", tt.Texts())
	}
	openNote(t, tt, "Writing cards")
	if !tt.HasText("Note title") {
		t.Fatalf("the dark document is incomplete; texts %q", tt.Texts())
	}

	recallQueue(tt)
	tt.Key(0, ui.KeySpace)
	if !tt.HasText("reviewing just before you forget strengthens recall.") {
		t.Fatalf("dark review mode lost its content; texts %q", tt.Texts())
	}
	tt.Advance(320 * time.Millisecond)
	if tt.FramePending() {
		t.Error("view still requests frames after it should settle")
	}
}

// A library that cannot be opened is one line and one action, not a crash;
// the action opens it once the problem is gone.
func TestCorruptLibrary(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "remit.json")
	if err := os.WriteFile(config, []byte(`{"format": "remit/9"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	msgs := locales.In("en")
	a := NewApp(Options{LibraryDir: dir})
	tt := ui.NewTester(a.View, 1024, 720)
	settle(tt)
	if !tt.HasText("Remit could not open its library") || !tt.HasText("remit/9") {
		t.Fatalf("the error state does not say what happened; texts %q", tt.Texts())
	}
	if tt.HasText("Notebook") {
		t.Error("the window drew a library it could not open")
	}
	assertControl(t, tt, 1024, 720, "Try again")

	if err := os.WriteFile(config, []byte(`{"format": "remit/2"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Try again"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(msgs.TodayBudget()) || tt.HasText("Remit could not open its library") {
		t.Fatalf("trying again did not open the repaired library; texts %q", tt.Texts())
	}
	tt.Advance(320 * time.Millisecond) // the screen's entrance
	if tt.FramePending() {
		t.Error("view still requests frames after it should settle")
	}
}

// Packaging reads mygo.json's version and the About page shows Version: the
// two must not drift apart.
func TestVersionMatchesConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "mygo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("mygo.json: %v", err)
	}
	if cfg.Version != Version {
		t.Errorf("mygo.json version %q, package Version %q", cfg.Version, Version)
	}
}

// Every message comes from a catalog, so switching the language switches what
// the view says, without a restart and without a second code path.
func TestLocaleSwitchesTheLanguage(t *testing.T) {
	a, _ := newTestApp(t)
	tt := ui.NewTester(a.View, 1024, 720)

	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Key(ui.Cmd, ui.Key4)
	tt.Advance(320 * time.Millisecond) // the page's entrance
	for _, want := range []string{"开始复习", "今天的复习量", "筛选队列"} {
		if !tt.HasText(want) {
			t.Errorf("missing Chinese text %q; texts %q", want, tt.Texts())
		}
	}

	tt.Key(ui.Cmd, ui.Key2)
	tt.Advance(320 * time.Millisecond) // the review card's exit
	for _, want := range []string{"写", "新建笔记"} {
		if !tt.HasText(want) {
			t.Errorf("missing Chinese text %q in the notes; texts %q", want, tt.Texts())
		}
	}

	tt.SetLocale("en")
	tt.Frame()
	for _, want := range []string{"Write", "New note"} {
		if !tt.HasText(want) {
			t.Errorf("missing English text %q after switching back; texts %q", want, tt.Texts())
		}
	}
	tt.Advance(320 * time.Millisecond) // the screen's entrance
	if tt.FramePending() {
		t.Error("view still requests frames after a locale switch")
	}
}
