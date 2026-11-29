// Package notes is the write area: the document — the note written in, read
// beside its own source or read whole, with the metrics of its blocks in the
// gutter and its panel beside it — and the five pages that answer what the
// library holds: the notes list with its search, filters and order (S05), the
// search over notes and cards (S06), the tags (S07), the assets (S08), the
// templates (S09) and the excerpt tree (S10).
//
// The document is the paper and the panel, nothing else: the notes list is its
// own page, and a note opens from it into the document, which Back leaves (S11–S13).
//
// Every one of them reads its rows through Deps and reports what the user chose;
// the app derives the rows from the store, so a frame asks it for nothing.
//
// The screen keeps the session: which note is open, its draft, the one document
// editor the note is written in, the split widths and the panel's tab. What the
// store owns — the notes, their cards, the backlinks — arrives through Deps, and
// every write goes back through it to the app, which owns the store, the reload
// and the card gestures.
package notes

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/transmit-bug/remit/internal/core"
	"github.com/transmit-bug/remit/internal/ui/design"
	"github.com/transmit-bug/remit/internal/ui/kit"
	"github.com/transmit-bug/remit/locales"
)

const (
	// defaultReadShare is the document's percentage when read beside its own
	// source: half of the note, so two places can be compared.
	defaultReadShare float32 = 50
	// defaultPanelShare is the paper's percentage of the document when its
	// panel is a column: three quarters of the room, so the panel is a margin
	// beside the writing rather than a second page.
	defaultPanelShare float32 = 75
	// panelMinWidth is the narrowest the panel floats at over the paper: a
	// share of a narrow stage would leave its rows no room.
	panelMinWidth float32 = 288
)

// ViewMode is how the notebook shows the note: written in, written beside the
// same note as it reads, or read whole.
type ViewMode uint8

const (
	Edit ViewMode = iota
	Split
	Read
)

// Note is one note as the document holds it: the note itself and how many cards
// it feeds.
type Note struct {
	core.Note
	Cards int
}

// Backlink is a note that points at the note open now, the paragraph that
// names it, and what that paragraph holds beside its link.
type Backlink struct {
	Note      core.ID
	NoteTitle string
	Block     core.ID
	Paragraph int // counted from one, as the user counts paragraphs
	Text      string
	// Cards is how many cards the linking paragraph feeds, and Excerptable
	// whether it has no excerpt yet: what the row says of the note it names.
	Cards       int
	Excerptable bool
}

// Mark is what read mode says beside one paragraph of the note: the cards it
// feeds, whether something quotes it already, and whether a reading session
// stopped there (S12).
type Mark struct {
	Cards     int
	Excerpted bool
	LastStop  bool
}

// BadgeState is the shape a paragraph's card badge draws, as the prototype's
// four shapes read: a card due now, a card never answered, one that comes
// later, and one that stopped following the paragraph.
type BadgeState uint8

const (
	// BadgeDue is held by a paragraph at least one card of which is due now.
	BadgeDue BadgeState = iota
	// BadgeNew is held while every card of the paragraph is new.
	BadgeNew
	// BadgeLater is held while the paragraph's cards are all scheduled ahead.
	BadgeLater
	// BadgeLost is held when a card stopped following the paragraph, so the
	// words on the paper are no longer the words on the card.
	BadgeLost
)

// Badge is one paragraph's card badge: how many cards read it and the state
// its shape draws. It takes the place the badge strip above the document had.
type Badge struct {
	Paragraph int // counted from one, as the user counts paragraphs
	Cards     int
	State     BadgeState
}

// BlockItem is one action a plugin contributed to the block menu and the block
// inspector: what it says, already in the window's language, and what it runs.
type BlockItem struct {
	Label string
	Run   func(*ui.Context)
}

// Inspector is what the block inspector shows of one paragraph (S20): the
// paragraph itself, the cards that read it, the excerpts taken from it, whether
// a reading session stopped at it, and whether a board places it.
type Inspector struct {
	Block    core.Block
	Cards    []InspectorCard
	Excerpts []InspectorExcerpt
	// ReadingPosition says a reading session stopped at this paragraph.
	ReadingPosition bool
	// OnBoard says a contributed board places this paragraph, so the footer
	// offers the way to it.
	OnBoard bool
}

// InspectorCard is one card of the paragraph: the card, what it asks, and
// where its text comes from now — a card that stopped following the paragraph
// shows the words it was frozen at.
type InspectorCard struct {
	Card  core.Card
	Title string // the card's prompt on one line
	State core.LinkState
}

// InspectorExcerpt is one note taken out of the paragraph.
type InspectorExcerpt struct {
	Note  core.ID
	Title string
	Text  string // the excerpt's first line
}

// CardGroup is one paragraph of the note that feeds cards: the paragraph's place
// in the document, and the cards that point at it.
type CardGroup struct {
	Paragraph int // counted from one, as the user counts paragraphs
	Cards     []core.Card
}

// PanelTab is which of the panel's two views is showing.
type PanelTab uint8

const (
	PanelOutline PanelTab = iota
	PanelBacklinks
)

// panelMode is what the user said about the note's panel, when they said
// anything: a narrow window closes it until they ask for it.
type panelMode uint8

const (
	panelAuto panelMode = iota
	panelOpen
	panelClosed
)

// State is the notebook's session: the note open now, its draft, and the one
// document editor the note is written in. A note is a document whose paragraphs
// are addressable; the per-block form is gone.
type State struct {
	// Selected is the note the list chose.
	Selected string
	// Draft is the note as the editor holds it, blocks and all.
	Draft core.Note
	// Loaded is the note the draft holds.
	Loaded string
	// View is how the note shows: written in, beside its source, or read whole.
	View ViewMode
	// FindOpen is the in-document find bar.
	FindOpen bool
	// TagFilter is the tag the notes are filtered by, empty for none.
	TagFilter string
	// Query is what the notes lists search for: the notebook's column, and the
	// notes page the page tabs show.
	Query string
	// Filter is which notes the notes page keeps besides the query and the tag.
	Filter Filter
	// Sort is the order the notes page shows the notes in.
	Sort Sort
	// SearchQuery is what the search page looks for.
	SearchQuery string
	// Doc is the note as one document, markers and all.
	Doc *richtext.Document
	// PanelToggle is the top bar's panel button, which takes the focus back
	// when the panel closes.
	PanelToggle ui.Handle
	// readOptions is the reading views' Markdown options. Keeping one lets
	// their image cache survive a frame; the asset URLs are content-addressed.
	readOptions *markdown.Options
	// OutlineCurrent is the heading the caret is under, -1 for none.
	OutlineCurrent int

	// The list pages' rows, choices and scrolls: the state a reload must not
	// lose, which is each list's own.
	list         ui.ListState      // the notes page's rows
	tagList      ui.ListState      // the tags page's rows
	assetList    ui.ListState      // the assets page's rows
	templateList ui.ListState      // the templates page's rows
	searchNotes  ui.ListState      // the search page's note hits
	searchCards  ui.ListState      // the search page's card hits
	search       ui.Handle         // the search page's field, for a link or ⌘F
	treeOpen     map[core.ID]*bool // which excerpt-tree nodes are open

	docNote        core.ID // the note the document holds
	docText        string  // the text the document was last built from
	deps           *Deps   // the screen's seams, for work a build pass hands to the next
	title          ui.Handle
	body           ui.Handle
	linkOpen       bool    // the popover a link's address is typed in is up
	linkURL        string  // what that popover holds
	findQuery      string  // what the find bar looks for
	findCurrent    int     // which match is shown
	findJumped     string  // the query the selection was last put on
	saveFailed     bool    // the last write did not reach the store
	jumpTo         int     // a paragraph of the note to put the caret in, 1-based; 0 for none
	focus          bool    // the title takes the caret in the next pass
	readShare      float32 // the document's percentage when written beside its source
	panelShare     float32 // the paper's percentage of the room when the panel is a column
	panel          panelMode
	panelTab       PanelTab
	panelFocus     ui.Handle            // the panel itself, which takes the focus as it opens
	panelWant      bool                 // the panel was just asked for: it takes the focus next pass
	backlinks      ui.ListState         // the panel's backlink rows
	backlinkChose  int                  // the backlink row chosen, -1 for none
	outline        ui.OutlineState[int] // the note's headings, as the panel lists them
	outlineChosen  int                  // the row the user chose in the outline, -1 for none
	outlineFor     core.ID              // the note the outline was opened for
	outlineShape   int                  // how many headings that note had
	pendingJump    int                  // where a panel row asks the caret to go, -1 for none
	blockHover     int                  // the visible paragraph under the pointer, -1 for none
	selectOpen     bool                 // the selection's action bar is up
	selectRange    [2]int               // the selection the bar acts on
	selectBlock    core.ID              // the paragraph that selection is in
	selectSkipped  [2]int               // the selection whose bar was dismissed
	inspect        *Inspector           // the paragraph the block inspector shows, nil while closed
	inspectOpen    bool                 // the block inspector dialog is up
	readBlock      int                  // the paragraph read mode is on, -1 before one is chosen
	blockMenus     map[int]bool         // the visible paragraphs whose block menu is open
	blockRowHandle ui.Handle            // the compact block row, whose place the menu reads
	blockRowDrawn  bool                 // the compact row was built this pass
	blockDelete    int                  // the paragraph a delete awaits confirmation for, -1 for none
	blockLost      int                  // the cards that delete would leave without a source
	renameNote     core.ID              // the note a rename is typed for, "" for none
	renameText     string               // the title the rename holds
	renameField    ui.Handle            // the field the rename types in
	deleteNote     core.ID              // the note a delete awaits confirmation for, "" for none
	deleteCards    int                  // the cards that delete would leave without a source
	slashOpen      bool                 // the block insertion menu is up
	slashSeen      bool                 // the current slash query already opened its menu
	slashQuery     string               // what filters the slash menu
	slashStart     int                  // where the slash query starts in the document
	slashEnd       int                  // where it ends, at the caret that chose a command
	slashChoice    int                  // the chosen slash command, -1 until one is taken
	slashTake      bool                 // Enter or a click took the chosen command
	slashMatches   []slashCommand       // the commands the query leaves
	tables         map[string]string    // table source by the attachment reference that stands for it
	tableWord      string               // the localized name a table placeholder shows
}

// FocusSearch puts the caret in the search page's field. A link from outside
// the window may ask before the field was ever built: the request waits for it.
func (s *State) FocusSearch() { s.search.Focus() }

// ClearFilters puts the whole notebook back on the notes page: no query, no
// tag, none of the three filters.
func (s *State) ClearFilters() { s.Query, s.TagFilter, s.Filter = "", "", Filter{} }

// New returns the notebook's state with the widths and rows the window opens
// with.
func New() State {
	return State{
		readShare:      defaultReadShare,
		panelShare:     defaultPanelShare,
		outlineChosen:  -1,
		backlinkChose:  -1,
		OutlineCurrent: -1,
		pendingJump:    -1,
		blockHover:     -1,
		blockDelete:    -1,
		slashChoice:    -1,
		readBlock:      -1,
	}
}

// Deps is what the notebook asks of the app: the notes and cards it reads, and
// one function per thing the user can do. Each runs on the UI thread; the app
// derives the rows, writes the store and reloads.
type Deps struct {
	// Notes are the library's notes, newest first, as the list shows them.
	Notes func() []Note
	// Stage is the room the document has this frame: the window the frame gave it
	// the frame keeps beside the stage. The panel rule is computed from it, so
	// the paper never gives up its measure to keep a second column. Nil means
	// the screen was handed the whole window, as a document drawn without a
	// frame is.
	Stage func() float32
	// Backlinks are the notes that point at the note open now.
	Backlinks func() []Backlink
	// Cards lists the note's card-bearing paragraphs, as the block menu's
	// delete warning counts them.
	Cards func(core.Note) []CardGroup
	// Badges are the paragraph gutter's card badges: how many cards each
	// paragraph feeds and the state its shape draws.
	Badges func(core.Note) []Badge
	// Marks are what read mode says beside each paragraph of the note.
	Marks func(core.Note) map[core.ID]Mark
	// Inspector is what the block inspector shows of one paragraph, false when
	// the note no longer holds it.
	Inspector func(core.ID) (Inspector, bool)
	// Due is how many cards today's queue holds.
	Due func() int
	// Actions draws the document's own controls — the view switch and the
	// panel — in the page's header. Nil leaves them out.
	Actions func(*ui.Context, design.Tokens)
	// Status is the document's caption: what the note holds, where the reader
	// is and that it is stored. Nil draws no caption.
	Status func() []string
	// SavePanelShare remembers the paper's share after the divider moved.
	SavePanelShare func(float32)
	// Pages are the write area's pages as this page draws them under its head.
	// The document, a detail of the area rather than a page beside it, never
	// draws them.
	Pages kit.PageNav

	// Reload retakes the snapshot, so the note open now is read again.
	Reload func()
	// OpenReview shows the queue.
	OpenReview func()
	// NewNote writes an empty note and opens it.
	NewNote func(*ui.Context)
	// Templates are the library's note templates, newest first; the list
	// hides them, and a new note can start from one. Empty when the library
	// holds none, which is when the entry is not shown.
	Templates func() []core.Note
	// NewFromTemplate starts a note from the template named.
	NewFromTemplate func(*ui.Context, core.ID)
	// SaveNote stores the note and returns it as the store holds it.
	SaveNote func(*ui.Context, core.Note) (core.Note, bool)
	// SaveDocument stores the note and reconciles the cards its paragraphs ask
	// for.
	SaveDocument func(*ui.Context, core.Note) (core.Note, bool)
	// PutAsset stores a picture in the library and answers the relative
	// path a note references it by.
	PutAsset func(data []byte, ext string) (string, error)
	// GetAsset reads a stored asset's bytes, false when the library holds
	// no such file.
	GetAsset func(rel string) ([]byte, bool)
	// ChooseImage asks the system for one picture file to insert, and answers
	// its path: empty when the user cancels. nil leaves the image command out.
	ChooseImage func() (string, error)
	// OpenCardEdit opens the field editor on a card.
	OpenCardEdit func(*ui.Context, core.ID)
	// OpenCardEditor opens the field editor on a block: the card it feeds, or
	// the empty fields a card of the chosen type starts with.
	OpenCardEditor func(*ui.Context, core.ID)
	// OpenCardDetail shows a card's source and its schedule history.
	OpenCardDetail func(*ui.Context, core.ID)
	// ClozeSelection rewrites the selected words of a paragraph into a cloze
	// blank and makes the cards the paragraph then asks for, answering whether
	// the note was written (S15).
	ClozeSelection func(*ui.Context, core.ID, core.ID, string) bool
	// Excerpt takes one paragraph out into a note of its own.
	Excerpt func(*ui.Context, core.ID, core.ID)
	// LocateOnBoard opens the board page on a paragraph's node, when a board
	// places it.
	LocateOnBoard func(*ui.Context, core.ID)
	// OnBoard reports whether a board the window holds places that paragraph. It
	// reads the pages' cached data, so the entry a paragraph's menu offers is one
	// that has somewhere to go.
	OnBoard func(core.ID) bool
	// BlockItems are the actions plugins contributed to the block menu and the
	// block inspector, in drawing order.
	BlockItems func(*ui.Context) []BlockItem
	// SlashItems are the actions plugins contributed to the `/` insert menu. They
	// follow the host's own commands at its foot, and the query filters them as
	// it filters those.
	SlashItems func(*ui.Context) []BlockItem
	// RowItems are the actions plugins contributed to a note row's menu.
	RowItems func(*ui.Context) []BlockItem
	// RenameNote writes a note's new title from its row, and answers whether it
	// was written.
	RenameNote func(*ui.Context, core.ID, string) bool
	// DeleteNote removes a note from the library, leaving the cards its
	// paragraphs fed lost, and answers whether it was removed.
	DeleteNote func(*ui.Context, core.ID) bool

	// Rows is the notes page's rows — the query, tag, filters and order the
	// state holds, answered by the store — and how many notes match in all.
	Rows func() (rows []Row, total int)
	// TagRows are the tags page's rows.
	TagRows func() []TagRow
	// AssetRows are the assets page's rows.
	AssetRows func() []AssetRow
	// ImportAssets asks the system for files and stores them in the library.
	ImportAssets func(*ui.Context)
	// SearchResults is the search page's answer: the notes and the cards the
	// state's query found, and how many results there are in all.
	SearchResults func() (notes, cards []Hit, total int)
	// Excerpts is the excerpt tree: the notes excerpts were taken from, and
	// the excerpts under each.
	Excerpts func() []TreeNode
	// Now is the clock the lists' "today" is measured against, so that a
	// frame reads no clock of its own.
	Now func() time.Time

	// OpenNote shows a note in the notebook.
	OpenNote func(core.ID)
	// OpenNoteRead shows a note read whole.
	OpenNoteRead func(core.ID)
	// QueueReading puts a note in the reading queue.
	QueueReading func(*ui.Context, core.ID)
	// OpenTag opens the notes page narrowed to one tag.
	OpenTag func(string)
	// OpenReadingQueue shows the reading queue.
	OpenReadingQueue func()
	// OpenCard shows a card's detail. Until that page is built it opens the
	// note the card renders from, read whole: a hit always goes somewhere that
	// shows the card's own text.
	OpenCard func(core.ID)
}

// View draws the document: the paper, and beside it the panel when the stage
// has room — the outline or the notes that point at the note. The stage holds
// nothing else: the notes list is a page of its own (S05), and the panel is a
// column only when the paper keeps its measure beside it, floating over the
// paper on a stage too narrow for both.
func View(c *ui.Context, s *State, d Deps) {
	tk := design.NewTokens(c.Theme())
	s.deps = &d
	s.blockRowDrawn = false
	w, _ := c.Size()
	stage := stageOf(d, w)
	ui.Column(c).Grow(1).MinWidth(0).Children(func() {
		if d.Actions != nil {
			ui.Row(c).FillWidth().Shrink(0).Padding(tk.SpaceS, tk.SpaceXL).
				Justify(ui.End).Gap(tk.SpaceS).Children(func() {
				d.Actions(c, tk)
			})
		}
		switch s.View {
		case Read:
			s.readView(c, tk, d)
		case Split:
			// The note written beside the same note read: half the room each,
			// so two places can be compared.
			ui.SplitPercent(c, &s.readShare, func() {
				s.editorView(c, tk, d)
			}, func() {
				s.secondPane(c, tk, d)
			}).SplitReset(defaultReadShare).Fill()
		default:
			s.writeArea(c, tk, d, stage)
		}
	})

	// A row chosen in the panel moves the caret after the pass: the editor above
	// keeps its own view state, and a jump made inside the build is written back
	// over by it in the next frame.
	if s.pendingJump >= 0 {
		s.jumpInDocument(c, s.pendingJump)
		s.pendingJump = -1
	}
	// The inspector is a dialog over everything else, so it is built last.
	s.inspectorView(c, tk, d)
}

// stageOf is the room the document was given: the stage the frame reports, and
// the window's own width for a screen drawn without a frame around it.
func stageOf(d Deps, w float32) float32 {
	if d.Stage != nil {
		return d.Stage()
	}
	return w
}

// panelFits reports whether the stage this wide holds the paper at its measure
// and the panel beside it, each keeping the room beside the text. It is computed
// from the share the user chose and the room, not from a breakpoint: a share too
// small to hold the paper's measure makes the panel float over it instead.
func (s *State) panelFits(tk design.Tokens, stage float32) bool {
	share := s.panelShare
	if share <= 0 {
		share = defaultPanelShare
	}
	return stage*share/100 >= tk.PaperWidth+2*tk.Gutter
}

// panelWidth is the panel's width where it floats over the paper: its share of
// the stage, but never so narrow that its rows cannot be read.
func (s *State) panelWidth(stage float32) float32 {
	share := s.panelShare
	if share <= 0 {
		share = defaultPanelShare
	}
	return min(stage, max(panelMinWidth, stage*(100-share)/100))
}

// writeArea is the note written in, with its panel beside it when the stage has
// room for both. The paper and the panel divide the stage in proportion — the
// divider moves the share and a double click puts it back — only while the
// paper's share holds its measure and its gutters; a narrower share shows the
// panel floating over the paper, the same rows drawn by the same panelBody.
func (s *State) writeArea(c *ui.Context, tk design.Tokens, d Deps, stage float32) {
	fits := s.panelFits(tk, stage)
	if !s.panelShown(fits) {
		s.editorView(c, tk, d)
		return
	}
	if !fits {
		s.editorView(c, tk, d)
		s.panelOverlay(c, tk, d, stage)
		return
	}
	// The two panes keep the stage's whole width, and the paper keeps its
	// measure centred in the share it was given.
	split := ui.SplitPercent(c, &s.panelShare, func() {
		s.editorView(c, tk, d)
	}, func() {
		s.notePanel(c, tk, d)
	}).SplitReset(defaultPanelShare).Fill()
	if split.Changed() && d.SavePanelShare != nil {
		d.SavePanelShare(s.panelShare)
	}
}

// panelOverlay shows the note's panel over the paper on a stage too narrow for
// a second column: a drawer at the window's edge, dismissed with Escape or a
// press beside it. The focus goes into it as it opens and back to the top bar's
// button as it closes. It is the same panelBody the column draws, so the two
// places the panel can be are one panel.
func (s *State) panelOverlay(c *ui.Context, tk design.Tokens, d Deps, stage float32) {
	msgs := locales.In(c.Locale())
	ui.Overlay(c, func() {
		back := ui.Row(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Justify(ui.End).Background(tk.Scrim).Modal()
		back.Children(func() {
			panel := ui.Column(c).Width(s.panelWidth(stage)).FillHeight().Shrink(0).
				Background(tk.Surface).BorderWidth(0, 0, 0, tk.Hairline).
				BorderColor(tk.Border).Role(ui.RoleDialog).Label(msgs.PanelTitle())
			panel.Children(func() { s.panelBody(c, tk, d) })
			// The drawer takes the window's keyboard while it shows, so the key
			// that opened it is declared again on the panel itself: the same key
			// closes what it opened.
			panel.OnShortcut(ui.Cmd|ui.Shift, ui.KeyP, func() { s.closePanel(c) })
			if panel.PressedOutside() || back.OverlayShortcut(0, ui.KeyEscape) {
				s.closePanel(c)
			}
		})
	})
}

// Follow points the draft at the note the list chose, before that note is
// built, so a choice made in this frame shows in it.
func (s *State) Follow(library []Note) {
	if s.Loaded == s.Selected && s.Draft.ID != "" {
		return
	}
	s.Draft = core.Note{}
	for _, note := range library {
		if string(note.ID) == s.Selected {
			s.hold(note.Note)
			return
		}
	}
	// Nothing chosen, or the choice is gone: the first note stands in.
	if len(library) == 0 {
		s.Loaded, s.Selected = "", ""
		s.Draft = core.Note{}
		return
	}
	s.hold(library[0].Note)
}

// hold takes a copy of a note as the draft, blocks and all, so that editing
// never reaches into the snapshot the next reload replaces.
func (s *State) hold(note core.Note) {
	note.Blocks = append([]core.Block(nil), note.Blocks...)
	s.Draft = note
	s.Loaded = string(note.ID)
	s.Selected = string(note.ID)
	s.Doc, s.docNote, s.docText = nil, "", ""
	s.blockHover, s.blockMenus = -1, nil
	s.blockDelete, s.blockLost = -1, 0
	s.readBlock, s.selectOpen, s.inspectOpen = -1, false, false
	s.inspect = nil
	s.resetSlash()
}

// Forget drops the note the notebook holds open, which deleting it from the
// list leaves behind: the next frame that draws the editor must not save a note
// that is gone back into the library.
func (s *State) Forget() { s.hold(core.Note{}) }

// Keep takes the note the store returned as the draft: the ids it minted are
// what the next save names. The document is kept, so the caret stays where it
// was typed.
func (s *State) Keep(note core.Note) { s.Draft = note }

// ensureDocument gives the note its editor document: built when the note
// changes, kept otherwise, so typing never loses its caret to a rebuild.
func (s *State) ensureDocument() {
	if s.Doc != nil && s.docNote == s.Draft.ID {
		return
	}
	text := DocumentText(s.Draft)
	s.Doc = richtext.NewDocument(s.noteDocument())
	s.docNote, s.docText = s.Draft.ID, text
	s.blockHover, s.blockMenus = -1, nil
	s.blockDelete, s.blockLost = -1, 0
	s.resetSlash()
	s.rehydrate(s.deps)
}

// rehydrate decodes the pictures a stored note carries: ParseMarkdown keeps
// an image as its reference — the text is the truth, and the pixels are a
// note's to show — so a document is built with name boxes where the pictures
// go, and this puts the bytes of the library's assets behind them. A picture
// that cannot be read or decoded stays its reference: the note file still
// says exactly what it is. deps carries the reader; nil leaves the boxes.
func (s *State) rehydrate(deps *Deps) {
	if s.Doc == nil || deps == nil || deps.GetAsset == nil {
		return
	}
	text := s.Doc.Text()
	// Each attachment is one object-replacement character; its offset is
	// where the picture's attributes live.
	type pending struct {
		at  int
		rel string
	}
	var todo []pending
	for start, p := range text.Paragraphs() {
		off := start
		for _, run := range p.Runs {
			if at := run.Attributes.Attachment; at != nil && isAssetRef(at.URL) && at.Image == nil {
				todo = append(todo, pending{at: off, rel: at.URL})
			}
			off += len([]rune(run.Text))
		}
	}
	if len(todo) == 0 {
		return
	}
	s.Doc.Edit(func(e *richtext.Edit) {
		for _, item := range todo {
			data, ok := deps.GetAsset(item.rel)
			if !ok {
				continue
			}
			img, err := decodeAssetImage(item.rel, data)
			if err != nil {
				continue
			}
			e.Format(item.at, item.at+1, func(a *richtext.Attributes) {
				if at := a.Attachment; at != nil && at.URL == item.rel {
					at.Image = img
				}
			})
		}
	})
}

// isAssetRef says whether a reference is the library's own assets form.
func isAssetRef(url string) bool {
	return strings.HasPrefix(url, "assets/") && !strings.Contains(url, "..")
}

// ParagraphAtCaret is the paragraph the caret is in, counted from zero as the
// note's blocks are; false when the notebook holds no note or the caret is past
// its last paragraph.
func (s *State) ParagraphAtCaret() (int, bool) {
	if s.Doc == nil || s.Draft.ID == "" {
		return 0, false
	}
	_, caret := s.Doc.Selection()
	at := s.paragraphAt(caret)
	return at, at >= 0 && at < len(s.Draft.Blocks)
}

// paragraphAt is the paragraph of the editor's own text an offset falls in,
// counted from zero as the note's blocks are. The paragraphs are the document's
// structure, not a split on characters: a blank line the user types is part of
// the paragraph it is in until the editor starts another, and each paragraph's
// newline belongs to it.
func (s *State) paragraphAt(offset int) int {
	if s.Doc == nil {
		return -1
	}
	index, at := 0, 0
	for _, paragraph := range s.Doc.Text().Paragraphs() {
		length := 0
		for _, run := range paragraph.Runs {
			length += len([]rune(run.Text))
		}
		if offset <= at+length {
			return index
		}
		at += length + 1
		index++
	}
	return max(0, index-1)
}

// panelShown reports whether the note's panel shows this frame: when the user
// asked for it, or — unless they closed it — when the stage has room for the
// paper and the panel side by side. A stage too narrow opens it as an overlay
// when it is asked for, so the paper keeps its measure either way.
func (s *State) panelShown(fits bool) bool {
	switch s.panel {
	case panelOpen:
		return true
	case panelClosed:
		return false
	}
	return fits
}

// TogglePanel opens or closes the note's panel, wherever the stage puts it: a
// column when it fits, an overlay over the paper when it does not. The panel
// takes the focus as it opens; closing it gives the focus back to the top bar's
// button, which is what opened it from the keyboard.
func (s *State) TogglePanel(c *ui.Context, tk design.Tokens, stage float32) {
	if s.panelShown(s.panelFits(tk, stage)) {
		s.closePanel(c)
		return
	}
	s.ShowPanel(s.panelTab)
}

// closePanel puts the panel away and hands the focus back to the control that
// opens it, so the keyboard goes on from where it was.
func (s *State) closePanel(c *ui.Context) {
	s.panel, s.panelWant = panelClosed, false
	s.PanelToggle.Focus(c)
}

// ShowPanel opens the note's panel on one of its views, from the keyboard.
func (s *State) ShowPanel(tab PanelTab) { s.panel, s.panelTab, s.panelWant = panelOpen, tab, true }

// FocusTitle puts the caret in the note's title in the next pass, which is what
// a note just written wants.
func (s *State) FocusTitle() { s.focus = true }

// PanelVisible reports whether the note's panel shows on a stage this wide, so
// the top bar's button can say so.
func (s *State) PanelVisible(tk design.Tokens, stage float32) bool {
	return s.panelShown(s.panelFits(tk, stage))
}

// SetPanelShare loads the paper's share from the app's preferences; a value
// outside the split's range or none at all keeps the default.
func (s *State) SetPanelShare(share float32) {
	if share < 30 || share > 90 {
		share = defaultPanelShare
	}
	s.panelShare = share
}

// PanelShare is the paper's share of the document, in percent.
func (s *State) PanelShare() float32 { return s.panelShare }
