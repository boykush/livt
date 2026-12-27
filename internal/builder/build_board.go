package builder

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// boardIndex is the site's boards and where each thing on them lies. A board
// holds as frames what also has a page of its own, and every such page leads
// back to its frame.
type boardIndex struct {
	boards []domain.Board
	names  []string
	frames map[string]backLink
	// pages is the board each frame lies on, by the frame's anchor.
	pages map[string]string
}

// deriveBoards reads which boards the livt repository makes.
func (b *Builder) deriveBoards() (*boardIndex, error) {
	opportunities, err := parser.ParseAllOpportunities(b.OpportunitiesDir)
	if err != nil {
		return nil, err
	}
	storyMaps, err := parser.ParseAllStoryMaps(b.USMDir)
	if err != nil {
		return nil, err
	}
	stories, err := parser.ParseAllStories(b.StoriesDir)
	if err != nil {
		return nil, err
	}
	canvases, err := yamlKeys(b.CanvasesDir)
	if err != nil {
		return nil, err
	}
	mappings, err := yamlKeys(b.MappingsDir)
	if err != nil {
		return nil, err
	}
	canvasKeys := make([]domain.OpportunityKey, len(canvases))
	for i, k := range canvases {
		canvasKeys[i] = domain.OpportunityKey{Value: k}
	}
	mappingKeys := make([]domain.StoryKey, len(mappings))
	for i, k := range mappings {
		mappingKeys[i] = domain.StoryKey{Value: k}
	}

	order := domain.NewOpportunityOrder(opportunities)
	index := &boardIndex{
		boards: domain.DeriveBoards(opportunities, canvasKeys, storyMaps, mappingKeys, stories, order),
		frames: map[string]backLink{},
		pages:  map[string]string{},
	}
	for _, bd := range index.boards {
		name := bd.Name()
		if bd.Opportunity == nil {
			name = i18n.Of(b.Lang).Msg("board.other")
		}
		index.names = append(index.names, name)
		text := i18n.Of(b.Lang).Msg("back.board") + name
		lead := func(kind uri.Kind, key string) {
			anchor := uri.FrameAnchor(kind, key)
			if _, seen := index.frames[anchor]; !seen {
				index.pages[anchor] = boardPage(bd)
				index.frames[anchor] = backLink{Href: "../" + boardPage(bd) + "#" + anchor, Text: text}
			}
		}
		for _, g := range bd.Groups {
			if g.Canvas {
				lead(uri.KindOpportunityCanvas, g.Key.Value)
			}
			if g.Map != nil {
				lead(uri.KindStoryMap, g.Key.Value)
			}
		}
		for _, k := range bd.Mappings() {
			lead(uri.KindMapping, k.Value)
		}
	}
	return index, nil
}

// backToFrame is the way back from a page to its frame on a board. The list of
// boards stands in where the page is built with no board derived.
func (b *Builder) backToFrame(kind uri.Kind, key string) backLink {
	if b.boards != nil {
		if back, ok := b.boards.frames[uri.FrameAnchor(kind, key)]; ok {
			return back
		}
	}
	return backLink{Href: "../index.html", Text: i18n.Of(b.Lang).Msg("back.boards")}
}

// onBoard is where the site leads for a point of the livt repository, from the
// output root: its place on the board that frames it, so a reader arrives with what
// is around it in sight. A point on no board has its own page, which is also what a
// copied URL and a livt URI resolve to.
func (b *Builder) onBoard(p uri.Parsed) string {
	frame := uri.BoardAnchor(p)
	switch p.Kind {
	case uri.KindRule, uri.KindExample, uri.KindQuestion:
		frame = uri.FrameAnchor(uri.KindMapping, p.StoryKey)
	}
	if b.boards != nil {
		if page, ok := b.boards.pages[frame]; ok {
			return page + "#" + uri.BoardAnchor(p)
		}
	}
	return p.Page()
}

// moveToBoard writes, at the page of a single canvas, map or mapping, one that leads
// to its frame, so that every link shared to it keeps working. A diff build draws
// the page itself, because a board carries no marks: there it reports false.
func (b *Builder) moveToBoard(p uri.Parsed) (bool, error) {
	if b.boards == nil || b.singlePages {
		return false, nil
	}
	view := movedView{To: "../" + b.onBoard(p)}
	if p.Kind == uri.KindMapping {
		view.On = uri.BoardAnchor(p) + "-"
	}
	return true, b.writePage(p.Page(), func(f *os.File) error { return renderMoved(f, b.Lang, view) })
}

// cardOnBoard is where a story's card lies on the board that frames its map.
func (b *Builder) cardOnBoard(opportunityKey, storyKey string) string {
	page := uri.StoryMapPage(opportunityKey)
	if b.boards != nil {
		if board, ok := b.boards.pages[uri.FrameAnchor(uri.KindStoryMap, opportunityKey)]; ok {
			page = board
		}
	}
	return page + "#" + uri.StoryCardAnchor(storyKey)
}

func mappingPoint(storyKey string) uri.Parsed {
	return uri.Parsed{Kind: uri.KindMapping, StoryKey: storyKey}
}

func boardPage(bd domain.Board) string {
	if bd.Opportunity == nil {
		return uri.SharedBoardPage
	}
	return uri.BoardPage(bd.Opportunity.Key.Value)
}

func yamlKeys(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	keys := make([]string, len(files))
	for i, f := range files {
		keys[i] = strings.TrimSuffix(filepath.Base(f), ".yaml")
	}
	return keys, nil
}

// boardView is one board. Rows are laid from top to bottom: what the work
// starts from, then the example mappings, as many to a row as fit.
type boardView struct {
	Name string
	Rows []boardRow
	// AutomationKnown says whether the legend explains the automation axis.
	AutomationKnown bool
}

// The legend explains only what is on the board.
func (v boardView) HasCanvas() bool {
	return v.any(func(f boardFrame) bool { return f.Canvas != nil })
}
func (v boardView) HasStoryMap() bool {
	return v.any(func(f boardFrame) bool { return f.StoryMap != nil })
}
func (v boardView) HasMapping() bool {
	return v.any(func(f boardFrame) bool { return f.Mapping != nil })
}
func (v boardView) Issued() bool {
	return v.any(func(f boardFrame) bool { return f.Mapping != nil && f.Mapping.Issued() })
}

func (v boardView) any(is func(boardFrame) bool) bool {
	return slices.ContainsFunc(v.Rows, func(r boardRow) bool { return slices.ContainsFunc(r.Frames, is) })
}

type boardRow struct {
	// Wraps says the row breaks into as many lines as the board's shape asks for.
	Wraps  bool
	Frames []boardFrame
}

// boardFrame is one canvas, story map or example mapping on a board: exactly
// one of the three is set. Kind is what the frame is, left out where Name says it.
type boardFrame struct {
	Anchor string
	Kind   string
	Name   string
	Key    string
	// Page is the page the frame's URL is copied as.
	Page string
	// OwnPage says the page draws the frame by itself, as a diff build's does.
	OwnPage  bool
	Canvas   *opportunityCanvasView
	StoryMap *storyMapView
	Mapping  *mappingView
}

// framed is what the pages of single resources were drawn from, kept to be
// drawn again as frames.
type framed struct {
	canvases map[string]opportunityCanvasView
	maps     map[string]storyMapView
	mappings map[string]mappingView
}

// buildBoards renders a page per board.
func (b *Builder) buildBoards(from framed) error {
	for i, bd := range b.boards.boards {
		view := b.toBoardView(bd, b.boards.names[i], from)
		if err := b.writePage(boardPage(bd), func(f *os.File) error { return renderBoard(f, b.Lang, view) }); err != nil {
			return err
		}
	}
	return nil
}

func (b *Builder) toBoardView(bd domain.Board, name string, from framed) boardView {
	msg := i18n.Of(b.Lang).Msg
	view := boardView{Name: name, AutomationKnown: b.automationKnown}
	here := make(map[string]bool)
	for _, k := range bd.Mappings() {
		here[k.Value] = true
	}

	addRow := func(row boardRow) {
		if len(row.Frames) == 0 {
			return
		}
		for i := range row.Frames {
			row.Frames[i].OwnPage = b.singlePages
		}
		view.Rows = append(view.Rows, row)
	}

	mappings := func(keys []domain.StoryKey, storyMap string) {
		row := boardRow{Wraps: true}
		for _, k := range keys {
			mv, ok := from.mappings[k.Value]
			if !ok {
				continue
			}
			mv.Page = "../" + uri.MappingPage(k.Value)
			if storyMap != "" {
				mv.OnMap = storyMapRef{Name: storyMap, Path: "#" + uri.StoryCardAnchor(k.Value)}
			}
			frame := boardFrame{
				Anchor: uri.FrameAnchor(uri.KindMapping, k.Value), Kind: msg("label.example-mapping"),
				Name: mv.Name, Key: k.Value, Page: mv.Page, Mapping: &mv,
			}
			row.Frames = append(row.Frames, frame)
		}
		addRow(row)
	}

	for _, g := range bd.Groups {
		var row boardRow
		key := g.Key.Value
		cv, hasCanvas := from.canvases[key]
		hasCanvas = hasCanvas && g.Canvas
		mv, hasMap := from.maps[key]
		hasMap = hasMap && g.Map != nil
		if hasCanvas {
			if hasMap {
				cv.StoryMap = storyMapRef{Name: mv.StoryMap.Name, Path: "#" + uri.FrameAnchor(uri.KindStoryMap, key)}
			}
			frame := boardFrame{Anchor: uri.FrameAnchor(uri.KindOpportunityCanvas, key), Name: msg("label.opportunity-canvas"),
				Key: key, Page: "../" + uri.OpportunityCanvasPage(key), Canvas: &cv}
			if bd.Opportunity == nil {
				frame.Kind, frame.Name = frame.Name, cv.OpportunityName
			}
			row.Frames = append(row.Frames, frame)
		}
		onMap := make(map[string]bool)
		if hasMap {
			if hasCanvas {
				mv.StoryMap.Canvas = "#" + uri.FrameAnchor(uri.KindOpportunityCanvas, key)
			}
			page := "../" + uri.StoryMapPage(key)
			mv.StoryMap = mv.StoryMap.onBoard(page, here)
			for _, k := range mv.StoryMap.keys() {
				onMap[k] = true
			}
			frame := boardFrame{Anchor: uri.FrameAnchor(uri.KindStoryMap, key), Name: msg("label.story-map"), Key: key, Page: page, StoryMap: &mv}
			if bd.Opportunity == nil {
				frame.Kind, frame.Name = frame.Name, mv.StoryMap.Name
			}
			row.Frames = append(row.Frames, frame)
		}
		addRow(row)
		var drawn, named []domain.StoryKey
		for _, k := range g.Mappings {
			if onMap[k.Value] {
				drawn = append(drawn, k)
			} else {
				named = append(named, k)
			}
		}
		mappings(drawn, mv.StoryMap.Name)
		mappings(named, "")
	}
	mappings(bd.Loose, "")
	return view
}

// onBoard is the map as a frame: a card copies the URL it has on the map's own
// page, and has a sticky under it that leads to its example mapping when that is a
// frame beside it.
func (d storyMapViewData) onBoard(page string, mappings map[string]bool) storyMapViewData {
	row := func(r storyMapViewReleaseRow) storyMapViewReleaseRow {
		r.Activities = slices.Clone(r.Activities)
		for i, a := range r.Activities {
			steps := make([][]storyMapViewStory, len(a.StepStories))
			for j, stories := range a.StepStories {
				steps[j] = slices.Clone(stories)
				for k := range steps[j] {
					s := &steps[j][k]
					s.Page = page
					if mappings[s.Key] {
						s.Frame = "#" + uri.FrameAnchor(uri.KindMapping, s.Key)
					}
				}
			}
			r.Activities[i].StepStories = steps
		}
		return r
	}
	d.ReleaseRows = slices.Clone(d.ReleaseRows)
	for i, r := range d.ReleaseRows {
		d.ReleaseRows[i] = row(r)
	}
	if d.UnscopedStories != nil {
		unscoped := row(*d.UnscopedStories)
		d.UnscopedStories = &unscoped
	}
	return d
}

// keys is every story with a card on the map.
func (d storyMapViewData) keys() []string {
	rows := d.ReleaseRows
	if d.UnscopedStories != nil {
		rows = append(slices.Clone(rows), *d.UnscopedStories)
	}
	var keys []string
	for _, r := range rows {
		for _, a := range r.Activities {
			for _, stories := range a.StepStories {
				for _, s := range stories {
					if s.Key != "" {
						keys = append(keys, s.Key)
					}
				}
			}
		}
	}
	return keys
}

// boardTile is one board in the list of boards: a picture of the whole of it,
// which is the board's own page framed small, and its name.
type boardTile struct {
	Name string
	Page string
}

type boardsIndexView struct {
	// DiffGone is what the diff took off the boards, one per kind of frame.
	DiffGone []*diffGoneView
	Sidebar  Sidebar
	Boards   []boardTile
}

// buildBoardsIndex renders index.html: the list of boards and the site's landing
// page. The list of story maps it took the place of had a page of its own, which
// now leads here, so that a link to it keeps working.
func (b *Builder) buildBoardsIndex() error {
	sb, err := b.sidebar("board", "")
	if err != nil {
		return err
	}
	view := boardsIndexView{Sidebar: sb}
	for _, kind := range []uri.Kind{uri.KindStoryMap, uri.KindMapping} {
		if gone := b.diffGoneFromList(kind); gone != nil {
			view.DiffGone = append(view.DiffGone, gone)
		}
	}
	for i, bd := range b.boards.boards {
		view.Boards = append(view.Boards, boardTile{Name: b.boards.names[i], Page: boardPage(bd)})
	}
	if err := b.writePage("index.html", func(f *os.File) error { return renderBoardsIndex(f, b.Lang, view) }); err != nil {
		return err
	}
	return b.writePage("story-maps.html", func(f *os.File) error { return renderMoved(f, b.Lang, movedView{To: "index.html"}) })
}
