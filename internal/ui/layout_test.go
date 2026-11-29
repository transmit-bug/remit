package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/transmit-bug/remit/internal/core/store"
	"github.com/transmit-bug/remit/internal/ui/design"
	"github.com/transmit-bug/remit/locales"
)

// The paper keeps its measure however wide the window gets: a document is read
// in a column of its own, not spread across the stage, and its room beside the
// text is the design's gutter.
func TestThePaperKeepsItsMeasure(t *testing.T) {
	msgs := locales.In("en")
	a, _ := newTestApp(t)
	tt := ui.NewTester(a.View, 1920, 1080)
	settle(tt)
	notesMode(t, a, tt)
	openNote(t, tt, "Memory and recall")

	body, ok := tt.Find(msgs.NoteBody())
	if !ok {
		t.Fatalf("the paper is missing; texts %q", tt.Texts())
	}
	if want := design.PaperWidth - 2*design.Gutter; body.W > want+1 || body.W < want-1 {
		t.Errorf("the paper's text is %v wide, want the measure's %v", body.W, want)
	}
	title, ok := tt.Find(msgs.NoteTitle())
	if !ok {
		t.Fatalf("the note's title is missing; texts %q", tt.Texts())
	}
	if title.X != body.X {
		t.Errorf("the title starts at %v and the text at %v: the paper's edge is not shared", title.X, body.X)
	}
}

// The document's status is its own caption, inside the paper under the title:
// what the note holds, where the reader is and that it is stored. The frame
// draws no line under the stage.
func TestTheDocumentCaptionCarriesItsStatus(t *testing.T) {
	msgs := locales.In("en")
	for _, size := range windowSizes {
		t.Run(size.name, func(t *testing.T) {
			a, _ := newTestApp(t)
			tt := ui.NewTester(a.View, size.w, size.h)
			settle(tt)
			notesMode(t, a, tt)
			openNote(t, tt, "Memory and recall")

			body, ok := tt.Find(msgs.NoteBody())
			if !ok {
				t.Fatalf("the paper is missing; texts %q", tt.Texts())
			}
			for _, want := range []string{msgs.ParagraphCount(3), msgs.CardCount(2), msgs.Saved()} {
				part, ok := tt.Find(want)
				if !ok {
					t.Fatalf("the paper's caption lost %q; texts %q", want, tt.Texts())
				}
				if part.Y+part.H > body.Y+1 {
					t.Errorf("%q is at %v, below the paper's first line at %v", want, part.Y, body.Y)
				}
				if part.X < body.X-1 || part.X+part.W > body.X+body.W+1 {
					t.Errorf("%q is outside the paper: %+v in %+v", want, part, body)
				}
			}
			if _, ok := tt.Find(msgs.StatusLine()); ok {
				t.Errorf("the frame still draws a status band; texts %q", tt.Texts())
			}
		})
	}
}

// No page has a status band: a document's words live in its caption, and every
// other page leaves that row unbuilt rather than drawn empty.
func TestNoStatusBandAnywhere(t *testing.T) {
	msgs := locales.In("en")
	a, _ := newTestApp(t)
	tt := ui.NewTester(a.View, 1024, 720)
	settle(tt)
	for _, area := range []areaID{areaToday, areaWrite, areaRead, areaRecall, areaStats, areaSettings} {
		a.setArea(area, defaultSub(area))
		settle(tt)
		if _, ok := tt.Find(msgs.StatusLine()); ok {
			t.Errorf("%v draws a status band", area)
		}
	}
}

// The card table is read in the room it has: a window too narrow for every
// column folds the secondary ones away rather than cutting the prompt to a
// word, and a wide window shows them again.
func TestTheCardTableFoldsItsColumns(t *testing.T) {
	msgs := locales.In("en")
	at := func(t *testing.T, w, h int) *ui.Tester {
		t.Helper()
		a, _ := seedRecallLibrary(t)
		tt := ui.NewTester(a.View, w, h)
		settle(tt)
		recallSubPage(t, tt, "en", msgs.CardsPage())
		tt.Advance(320 * time.Millisecond)
		return tt
	}

	wide := at(t, 1440, 900)
	for _, want := range []string{msgs.RecallColumnPrompt(), msgs.RecallColumnNote(), msgs.RecallColumnDue()} {
		if !wide.HasText(want) {
			t.Errorf("the wide table does not show %q; texts %q", want, wide.Texts())
		}
	}
	narrow := at(t, 720, 520)
	for _, want := range []string{msgs.RecallColumnPrompt(), msgs.RecallColumnDue()} {
		if !narrow.HasText(want) {
			t.Errorf("the narrow table does not show %q; texts %q", want, narrow.Texts())
		}
	}
	if narrow.HasText(msgs.RecallColumnNote()) {
		t.Errorf("the narrow table still shows %q, over a prompt cut to a word", msgs.RecallColumnNote())
	}
}

// A library with no review yet opens its history on the empty state: the page
// draws, with the sentence and the line that says what fills it.
func TestTheHistoryOfAnEmptyLibraryDraws(t *testing.T) {
	msgs := locales.In("en")
	dir := t.TempDir()
	lib, err := store.Create(dir, store.Options{Now: time.Now})
	if err != nil {
		t.Fatalf("create library: %v", err)
	}
	lib.Close()

	a := NewApp(Options{LibraryDir: dir})
	tt := ui.NewTester(a.View, 1024, 720)
	settle(tt)
	a.setArea(areaRecall, subRecallHistory)
	settle(tt)

	for _, want := range []string{msgs.RecallHistoryEmpty(), msgs.RecallHistoryEmptyBody()} {
		if !tt.HasText(want) {
			t.Errorf("the empty history does not draw %q; texts %q", want, tt.Texts())
		}
	}
}

// The caption follows the document: a word typed into the paper is counted
// there on the next frame, without waiting for a page change.
func TestTheDocumentCaptionFollowsTheDocument(t *testing.T) {
	msgs := locales.In("en")
	a, _, tt := openApp(t)
	notesMode(t, a, tt)
	openNote(t, tt, "Memory and recall")
	if err := tt.Click(msgs.NoteBody()); err != nil {
		t.Fatalf("the paper is not typeable: %v", err)
	}
	tt.Type(" alpha beta")
	settle(tt)
	words := len(strings.Fields(a.notes.Doc.Text().String()))
	if !tt.HasText(msgs.WordCount(words)) {
		t.Errorf("the caption does not count the paper's %d words; texts %q", words, tt.Texts())
	}
}
