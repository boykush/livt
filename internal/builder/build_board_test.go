package builder

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/i18n"
)

// storyMapYAML is a story map with one step holding a card per story key.
func storyMapYAML(name string, stories ...string) string {
	var out strings.Builder
	if name != "" {
		out.WriteString("name: " + name + "\n")
	}
	out.WriteString("activities:\n  - key: a\n    name: A\n    steps:\n      - key: s\n        name: S\n        stories:\n")
	for _, key := range stories {
		out.WriteString("          - key: " + key + "\n            name: story " + key + "\n")
	}
	return out.String()
}

// boardsBuilder holds one opportunity with a canvas and a map of three stories,
// the last of them with no example mapping, and one mapping on no map.
func boardsBuilder(t *testing.T) Builder {
	t.Helper()
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.OpportunitiesDir, "demo.md"), "---\nname: 揮発する会話\n---\n\n会話が残らない。\n")
	writeFile(t, filepath.Join(b.CanvasesDir, "demo.yaml"), demoCanvasYAML)
	writeFile(t, filepath.Join(b.USMDir, "demo.yaml"), storyMapYAML("協働する", "z-first", "a-second", "unmapped"))
	for _, key := range []string{"z-first", "a-second", "loose"} {
		writeFile(t, filepath.Join(b.MappingsDir, key+".yaml"),
			"name: mapping "+key+"\nrules:\n  - id: R-01\n    name: ルール\n    examples:\n      - id: EX-01\n        name: 具体例\n")
	}
	return b
}

// framesOf lists the frames of a board in the order they lie on it.
func framesOf(html string) []string {
	var frames []string
	for _, m := range regexp.MustCompile(`<section id="frame-([^"]+)"`).FindAllStringSubmatch(html, -1) {
		frames = append(frames, m[1])
	}
	return frames
}

const sharedBoard = "other-board/index.html"

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-01
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-03/example/EX-01
func TestBoardHoldsWhatBelongsToItsOpportunity(t *testing.T) {
	b := boardsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	for page, want := range map[string][]string{
		"board/demo.html": {"canvas-demo", "map-demo", "mapping-z-first", "mapping-a-second"},
		sharedBoard:       {"mapping-loose"},
	} {
		if got := framesOf(readPage(t, b, page)); !slices.Equal(got, want) {
			t.Errorf("%s holds %v, want %v", page, got, want)
		}
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-02
func TestBoardIsCalledByItsStoryMap(t *testing.T) {
	for name, c := range map[string]struct{ storyMap, want string }{
		"named map":   {storyMapYAML("協働する"), "協働する"},
		"unnamed map": {storyMapYAML(""), "demo"},
		"canvas only": {"", "揮発する会話"},
	} {
		t.Run(name, func(t *testing.T) {
			b := emptyDirsBuilder(t)
			writeFile(t, filepath.Join(b.OpportunitiesDir, "demo.md"), "---\nname: 揮発する会話\n---\n\n一文\n")
			writeFile(t, filepath.Join(b.CanvasesDir, "demo.yaml"), demoCanvasYAML)
			if c.storyMap != "" {
				writeFile(t, filepath.Join(b.USMDir, "demo.yaml"), c.storyMap)
			}
			if err := b.Build(); err != nil {
				t.Fatal(err)
			}
			if html := readPage(t, b, "board/demo.html"); !strings.Contains(html, "<title>"+c.want+" - livt</title>") {
				t.Errorf("the board is not called %q", c.want)
			}
		})
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-04/example/EX-01
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-04/example/EX-02
func TestListOfBoardsShowsEachAsAPictureAndItsName(t *testing.T) {
	b := boardsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "boards.html")
	for page, name := range map[string]string{"board/demo.html": "協働する", sharedBoard: i18n.Of(i18n.En).Msg("board.other")} {
		if !strings.Contains(html, `<iframe src="`+page+`"`) {
			t.Errorf("no picture of %s", page)
		}
		if tile, _ := linkText(html, page); !strings.Contains(tile, ">"+name+"</span>") {
			t.Errorf("the tile leading to %s does not say %q", page, name)
		}
	}
	for _, text := range []string{"揮発する会話", "会話が残らない。"} {
		if strings.Contains(html, text) {
			t.Errorf("the list of boards says %q, which is the opportunities list's to say", text)
		}
	}
}

func TestListOfBoardsSaysWhenThereIsNone(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	if html := readPage(t, b, "boards.html"); !strings.Contains(html, i18n.Of(i18n.En).Msg("empty.boards")) {
		t.Error("an empty list of boards does not say so")
	}
	// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-03/example/EX-05
	if _, err := os.Stat(filepath.Join(b.OutDir, sharedBoard)); !os.IsNotExist(err) {
		t.Errorf("a shared board with nothing on it was written (stat error: %v)", err)
	}
}

// The list of story maps is gone, and its address still leads somewhere.
func TestStoryMapsListLeadsToTheBoards(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	if html := readPage(t, b, "story-maps.html"); !strings.Contains(html, `content="0; url=boards.html"`) || !strings.Contains(html, `<a href="boards.html">`) {
		t.Error("story-maps.html does not lead to the list of boards")
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-06
func TestStoryAndItsMappingLeadToEachOtherOnTheBoard(t *testing.T) {
	b := boardsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "board/demo.html")
	_, afterCard, ok := strings.Cut(html, `id="story-z-first"`)
	if !ok {
		t.Fatal("the map on the board has no card for the story")
	}
	card, _, _ := strings.Cut(afterCard, `id="story-a-second"`)
	if !strings.Contains(card, `href="#frame-mapping-z-first"`) {
		t.Error("the story's card does not lead to its example mapping")
	}
	_, frame, _ := strings.Cut(html, `<section id="frame-mapping-z-first"`)
	frame, _, _ = strings.Cut(frame, "</section>")
	title, wall, _ := strings.Cut(frame, `<div class="board-frame">`)
	if !strings.Contains(wall, `href="#story-z-first"`) {
		t.Error("the example mapping does not lead back to its story on the map")
	}
	if strings.Contains(title, `href="#story-z-first"`) {
		t.Error("the way back is in the frame's title, which cuts it off when the frame is narrow")
	}
	if strings.Contains(html, `href="#frame-mapping-unmapped"`) {
		t.Error("a story with no example mapping leads to a frame")
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-10
// The canvas and the story map each have a sticky that leads to the other, and a map with no canvas beside it leads to none.
func TestOpportunityLeadsBetweenItsCanvasAndItsMap(t *testing.T) {
	b := boardsBuilder(t)
	writeFile(t, filepath.Join(b.StoriesDir, "z-first.md"), "---\nname: 最初\n---\n\n本文\n")
	writeFile(t, filepath.Join(b.OpportunitiesDir, "bare.md"), "---\nname: 裸の機会\n---\n\n本文\n")
	writeFile(t, filepath.Join(b.USMDir, "bare.yaml"), storyMapYAML("裸のマップ", "bare-story"))
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "board/demo.html")
	canvas, storyMap, ok := strings.Cut(html, `<section id="frame-map-demo"`)
	if !ok {
		t.Fatal("the board has no frame for the map")
	}
	if !strings.Contains(canvas, `<a href="#frame-map-demo" class="sticky-link `) {
		t.Error("the canvas does not lead to the map")
	}
	if !strings.Contains(storyMap, `<a href="#frame-canvas-demo" class="sticky-link `) {
		t.Error("the map does not lead to the canvas")
	}
	bare := readPage(t, b, "board/bare.html")
	if !strings.Contains(bare, `href="../opportunity/bare.html"`) {
		t.Error("the opportunity's own sticky does not lead to its page")
	}
	if strings.Contains(bare, `href="#frame-canvas-`) {
		t.Error("a map with no canvas beside it leads to one")
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-11
// A canvas and a map may be written before their opportunity. They are joined to it
// by the file name alone, so its sticky appears once it is written, with neither changed.
func TestCanvasOpensItsOpportunityOnceThatIsWritten(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.CanvasesDir, "demo.yaml"), demoCanvasYAML)
	writeFile(t, filepath.Join(b.USMDir, "demo.yaml"), storyMapYAML("協働する", "z-first"))
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	before := readPage(t, b, sharedBoard)
	if !strings.Contains(before, `href="#frame-map-demo"`) || !strings.Contains(before, `href="#frame-canvas-demo"`) {
		t.Error("a canvas and a map with no opportunity do not lead to each other")
	}
	if strings.Contains(before, `<div class="resource-sticky border-l-4 rounded shadow p-3 font-bold`) {
		t.Error("an opportunity nobody has written has a sticky")
	}

	writeFile(t, filepath.Join(b.OpportunitiesDir, "demo.md"), "---\nname: 揮発する会話\n---\n\n会話が残らない。\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	canvas, storyMap, ok := strings.Cut(readPage(t, b, "board/demo.html"), `<section id="frame-map-demo"`)
	if !ok {
		t.Fatal("the board has no frame for the map")
	}
	for frame, html := range map[string]string{"canvas": canvas, "map": storyMap} {
		if !strings.Contains(html, `href="../opportunity/demo.html"`) {
			t.Errorf("the %s does not open its opportunity's page", frame)
		}
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-06/example/EX-04
// A map with no opportunity lies on the shared board, and its mappings lead back to
// it there. A mapping whose story is on no map has nowhere to lead.
func TestMappingOnTheSharedBoardLeadsToItsMap(t *testing.T) {
	b := boardsBuilder(t)
	writeFile(t, filepath.Join(b.USMDir, "stray.yaml"), storyMapYAML("迷子", "strayed"))
	writeFile(t, filepath.Join(b.MappingsDir, "strayed.yaml"), "rules:\n  - id: R-01\n    name: ルール\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, sharedBoard)
	for key, want := range map[string]bool{"strayed": true, "loose": false} {
		_, frame, ok := strings.Cut(html, `<section id="frame-mapping-`+key+`"`)
		if !ok {
			t.Fatalf("the shared board has no frame for %s", key)
		}
		frame, _, _ = strings.Cut(frame, "</section>")
		if got := strings.Contains(frame, `href="#story-`+key+`"`); got != want {
			t.Errorf("%s leads to a card on a map = %v, want %v", key, got, want)
		}
	}
}

// Several frames share the page, and two mappings may each have an R-01. An anchor
// belongs to the page the livt URI resolves to, and the board repeats none.
func TestBoardRepeatsNoAnchor(t *testing.T) {
	b := boardsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(readPage(t, b, "board/demo.html"), -1) {
		if seen[m[1]] {
			t.Errorf("id %q is on the board twice", m[1])
		}
		seen[m[1]] = true
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-09/example/EX-04
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-09/example/EX-05
// A diff build keeps the single pages, for the marks they carry.
func TestSinglePagesLeadBackToTheirBoard(t *testing.T) {
	b := boardsBuilder(t)
	b.singlePages = true
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	for page, back := range map[string]string{
		"mapping/z-first.html":         "../board/demo.html#frame-mapping-z-first",
		"mapping/loose.html":           "../" + sharedBoard + "#frame-mapping-loose",
		"story-map/demo.html":          "../board/demo.html#frame-map-demo",
		"opportunity-canvas/demo.html": "../opportunity/demo.html",
	} {
		if _, ok := linkText(readPage(t, b, page), back); !ok {
			t.Errorf("%s does not lead back to %s", page, back)
		}
	}
}

var movedTo = regexp.MustCompile(`var to = "([^"#]+)#([^"]+)", on = "([^"]*)"`)

// follow is where a link to a page and a place on it ends up, as the script of
// a page that moved takes it there.
func follow(t *testing.T, b Builder, page, anchor string) (string, string) {
	t.Helper()
	m := movedTo.FindStringSubmatch(readPage(t, b, page))
	if m == nil {
		return page, anchor
	}
	to := path.Join(path.Dir(page), m[1])
	if anchor == "" {
		return to, m[2]
	}
	return to, m[3] + anchor
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-09/example/EX-01
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-09/example/EX-02
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-09/example/EX-03
// Every place on a single page that a livt resource's URL can name is walked
// from the pages as they were drawn, so none that was shared leads nowhere.
func TestEverySharedURLLandsOnTheBoard(t *testing.T) {
	drawn := filledBuilder(t)
	drawn.singlePages = true
	if err := drawn.Build(); err != nil {
		t.Fatal(err)
	}
	b := drawn
	b.singlePages, b.OutDir = false, t.TempDir()
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	place := regexp.MustCompile(` id="((?:rule|question|story)-[^"]+)"`)
	kinds := map[string]bool{}
	for _, page := range []string{"mapping/checkout.html", "story-map/shopping.html", "opportunity-canvas/shopping.html"} {
		anchors := []string{""}
		for _, m := range place.FindAllStringSubmatch(readPage(t, drawn, page), -1) {
			anchors = append(anchors, m[1])
			kind, _, _ := strings.Cut(m[1], "-")
			kinds[kind] = true
		}
		for _, anchor := range anchors {
			to, at := follow(t, b, page, anchor)
			if to == page {
				t.Fatalf("%s does not lead to a board", page)
			}
			if !strings.Contains(readPage(t, b, to), ` id="`+at+`"`) {
				t.Errorf("%s#%s lands on %s#%s, which is not there", page, anchor, to, at)
			}
		}
		if !strings.Contains(readPage(t, b, page), `<noscript><meta http-equiv="refresh"`) {
			t.Errorf("%s leads nowhere without a script", page)
		}
	}
	for _, kind := range []string{"rule", "question", "story"} {
		if !kinds[kind] {
			t.Errorf("no %s was walked", kind)
		}
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-08/example/EX-01
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-08/example/EX-02
// Every link lands on an id its board has: one that misses opens the board on
// the whole of it, which looks like a link that works.
func TestLinksFromOtherPagesLandOnTheirPlaceOnTheBoard(t *testing.T) {
	b := boardsBuilder(t)
	writeAutomations(t, b)
	writeFile(t, filepath.Join(b.StoriesDir, "z-first.md"), "---\nname: 最初\n---\n\n[EX](livt://mapping/a-second/rule/R-01/example/EX-01)\n")
	writeFile(t, filepath.Join(b.MappingsDir, "a-second.yaml"),
		"name: 二つめ\nrules:\n  - id: R-01\n    name: ルール\n    examples:\n      - id: EX-01\n        name: 具体例\nquestions:\n  - id: Q-01\n    text: 疑問\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	board := readPage(t, b, "board/demo.html")
	for _, c := range []struct{ page, up, anchor string }{
		{"opportunities.html", "", "frame-canvas-demo"},
		{"opportunities.html", "", "frame-map-demo"},
		{"opportunity/demo.html", "../", "frame-canvas-demo"},
		{"opportunity/demo.html", "../", "frame-map-demo"},
		{"opportunity-progress/demo.html", "../", "frame-mapping-a-second"},
		{"story/z-first.html", "../", "frame-mapping-z-first"},
		{"story/z-first.html", "../", "story-z-first"},
		{"story/z-first.html", "../", "frame-mapping-a-second-rule-R-01-example-EX-01"},
		{"tasks.html", "", "frame-mapping-a-second-rule-R-01"},
		// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-08/example/EX-03
		{"tasks.html", "", "frame-mapping-a-second-question-Q-01"},
	} {
		if _, ok := linkText(readPage(t, b, c.page), c.up+"board/demo.html#"+c.anchor); !ok {
			t.Errorf("%s does not lead to %s on the board", c.page, c.anchor)
		}
		if !strings.Contains(board, `id="`+c.anchor+`"`) {
			t.Errorf("the board has no %s to land on", c.anchor)
		}
	}
	// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-08/example/EX-06
	if !strings.Contains(readPage(t, b, "tasks.html"), `<a href="mapping/a-second.html#question-Q-01" data-copy-link`) {
		t.Error("the URL copied from a task is not the sticky's own")
	}
}
