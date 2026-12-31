package builder

// livt:automates livt://mapping/automate-from-master-in-impl-repos/rule/R-09
// livt:automates livt://mapping/trace-test-to-rule/rule/R-03

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
)

func TestStoryMapViewRendersKeylessStoriesAsUnscopedPlainCards(t *testing.T) {
	storiesDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(storiesDir, "detailed-card.md"), []byte("---\nname: Detailed card\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{StoriesDir: storiesDir}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:  "activity",
				Name: "Activity",
				Steps: []domain.Step{
					{
						Key:  "step",
						Name: "Step",
						Stories: []domain.StoryCard{
							{Name: "Lightweight card"},
							{Key: domain.StoryKey{Value: "detailed-card"}, Name: "Detailed card", Release: "first-release"},
						},
					},
				},
			},
		},
		Releases: []domain.Release{
			{
				ID:   "first-release",
				Name: "First release",
			},
		},
	}, nil)

	releaseStories := view.StoryMap.ReleaseRows[0].Activities[0].StepStories[0]
	if len(releaseStories) != 1 {
		t.Fatalf("got %d release stories, want 1", len(releaseStories))
	}
	if releaseStories[0].Path != "../story/detailed-card.html" {
		t.Fatalf("got path %q, want a keyed story with a markdown file to lead to its page", releaseStories[0].Path)
	}

	if view.StoryMap.UnscopedStories == nil {
		t.Fatal("expected keyless story to appear in unscoped stories")
	}
	unscopedStories := view.StoryMap.UnscopedStories.Activities[0].StepStories[0]
	if len(unscopedStories) != 1 {
		t.Fatalf("got %d unscoped stories, want 1", len(unscopedStories))
	}
	if unscopedStories[0].Key != "" {
		t.Fatalf("got keyless story key %q", unscopedStories[0].Key)
	}
	if unscopedStories[0].Path != "" {
		t.Fatal("expected keyless story to render as a plain card")
	}
}

func TestStoryMapViewUsesStoryReleaseForReleaseRows(t *testing.T) {
	b := Builder{}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:  "activity",
				Name: "Activity",
				Steps: []domain.Step{
					{
						Key:  "step",
						Name: "Step",
						Stories: []domain.StoryCard{
							{Name: "Keyless release card", Release: "first-release"},
							{Key: domain.StoryKey{Value: "later-card"}, Name: "Later card"},
						},
					},
				},
			},
		},
		Releases: []domain.Release{
			{
				ID:   "first-release",
				Name: "First release",
			},
		},
	}, nil)

	releaseStories := view.StoryMap.ReleaseRows[0].Activities[0].StepStories[0]
	if len(releaseStories) != 1 {
		t.Fatalf("got %d release stories, want 1", len(releaseStories))
	}
	if releaseStories[0].Name != "Keyless release card" {
		t.Fatalf("got release story name %q", releaseStories[0].Name)
	}
	if releaseStories[0].Path != "" {
		t.Fatal("expected keyless release story to render as a plain card")
	}

	if view.StoryMap.UnscopedStories == nil {
		t.Fatal("expected unscoped story row")
	}
	unscopedStories := view.StoryMap.UnscopedStories.Activities[0].StepStories[0]
	if len(unscopedStories) != 1 {
		t.Fatalf("got %d unscoped stories, want 1", len(unscopedStories))
	}
	if unscopedStories[0].Name != "Later card" {
		t.Fatalf("got unscoped story name %q", unscopedStories[0].Name)
	}
}

func TestStoryMapViewWithoutReleasesHasNoReleaseRows(t *testing.T) {
	b := Builder{}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:  "activity",
				Name: "Activity",
				Steps: []domain.Step{
					{
						Key:  "step",
						Name: "Step",
						Stories: []domain.StoryCard{
							{Name: "Lightweight card"},
						},
					},
				},
			},
		},
	}, nil)

	if len(view.StoryMap.ReleaseRows) != 0 {
		t.Fatalf("got %d release rows, want 0", len(view.StoryMap.ReleaseRows))
	}
	if view.StoryMap.UnscopedStories == nil {
		t.Fatal("expected stories to render without release dividers")
	}
}

func TestStoryMapRendersActivitiesInARowWithStepsBeneath(t *testing.T) {
	b := Builder{}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:  "browse",
				Name: "Browse catalog",
				Steps: []domain.Step{
					{Key: "search", Name: "Search products"},
					{Key: "view", Name: "View product"},
				},
			},
			{
				Key:  "checkout",
				Name: "Check out",
				Steps: []domain.Step{
					{Key: "pay", Name: "Pay for order"},
				},
			},
		},
	}, nil)

	var buf bytes.Buffer
	if err := renderStoryMap(&buf, i18n.En, view); err != nil {
		t.Fatal(err)
	}
	html := buf.String()

	const activitiesRow = `<div class="flex gap-8 items-start">`
	if got := strings.Count(html, activitiesRow); got != 1 {
		t.Fatalf("activities row container rendered %d times, want a single shared row", got)
	}
	rowStart := strings.Index(html, activitiesRow)
	rowEnd := matchingDivEnd(t, html, rowStart)

	browse := indexOf(t, html, "Browse catalog")
	checkout := indexOf(t, html, "Check out")
	if browse < rowStart || rowEnd < browse || checkout < rowStart || rowEnd < checkout {
		t.Fatal("expected every activity card inside the single row container")
	}
	if checkout < browse {
		t.Fatal("expected activity cards to keep declaration order")
	}

	search := indexOf(t, html, "Search products")
	viewProduct := indexOf(t, html, "View product")
	pay := indexOf(t, html, "Pay for order")
	if browse >= search || search >= viewProduct || viewProduct >= checkout {
		t.Fatal("expected the first activity's steps beneath its card, before the next activity")
	}
	if checkout >= pay || pay >= rowEnd {
		t.Fatal("expected the second activity's steps beneath its card, inside the row")
	}
}

func TestRenderStoryMapKeyedCardCarriesIDAnchorAndCopyLink(t *testing.T) {
	storiesDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(storiesDir, "detailed-card.md"), []byte("---\nname: Detailed card\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{StoriesDir: storiesDir}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:  "activity",
				Name: "Activity",
				Steps: []domain.Step{
					{
						Key:  "step",
						Name: "Step",
						Stories: []domain.StoryCard{
							{Key: domain.StoryKey{Value: "detailed-card"}, Name: "Detailed card", Release: "first-release"},
							{Key: domain.StoryKey{Value: "planned-card"}, Name: "Planned card"},
						},
					},
				},
			},
		},
		Releases: []domain.Release{
			{
				ID:   "first-release",
				Name: "First release",
			},
		},
	}, nil)

	var buf bytes.Buffer
	if err := renderStoryMap(&buf, i18n.En, view); err != nil {
		t.Fatal(err)
	}
	html := buf.String()

	// detailed-card sits in a release row as a story-page link, planned-card in
	// the unscoped row as a plain card; both keyed shapes carry the same anchor
	// and one-click copy-link trigger.
	for _, key := range []string{"detailed-card", "planned-card"} {
		if !strings.Contains(html, `id="story-`+key+`"`) {
			t.Fatalf("expected story card %s to carry an id anchor", key)
		}
		if !strings.Contains(html, `href="#story-`+key+`" data-copy-link`) {
			t.Fatalf("expected a one-click copy-link trigger on story card %s", key)
		}
	}
	// livt:automates livt://mapping/trace-test-to-rule/rule/R-03/example/EX-03
	// The same badge the mapping board carries, labelled with the card's story
	// key, so one expression covers every sticky on every board.
	if !strings.Contains(html, ">detailed-card</span>") {
		t.Fatal("expected the story card to show its key as the copyable badge")
	}
	if strings.Contains(html, "🔗") {
		t.Fatal("expected the copy-link badge to carry no emoji")
	}
	if !strings.Contains(html, `class="story-card opened-by-url opened-story relative scroll-mt-24"`) {
		t.Fatal("expected anchored story cards to keep a scroll margin so deep links land on the card")
	}
}

func TestRenderStoryMapKeylessCardHasNoCopyLink(t *testing.T) {
	b := Builder{}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:  "activity",
				Name: "Activity",
				Steps: []domain.Step{
					{
						Key:  "step",
						Name: "Step",
						Stories: []domain.StoryCard{
							{Name: "Lightweight card"},
						},
					},
				},
			},
		},
	}, nil)

	var buf bytes.Buffer
	if err := renderStoryMap(&buf, i18n.En, view); err != nil {
		t.Fatal(err)
	}
	html := buf.String()

	if strings.Contains(html, `href="#story-`) {
		t.Fatal("expected no copy-link trigger on a keyless story candidate")
	}
	if strings.Contains(html, `id="story-`) {
		t.Fatal("expected no id anchor on a keyless story candidate")
	}
}

func TestStoryMapHeaderLinksBackToTheBoards(t *testing.T) {
	b := Builder{}
	view := b.toStoryMapView(&domain.StoryMap{
		Name: "discovery",
		Activities: []domain.Activity{
			{
				Key:   "activity",
				Name:  "Activity",
				Steps: []domain.Step{{Key: "step", Name: "Step"}},
			},
		},
	}, nil)

	var buf bytes.Buffer
	if err := renderStoryMap(&buf, i18n.En, view); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `href="../index.html"`) {
		t.Fatal("expected board header to link back to the boards")
	}
	if text, _ := linkText(buf.String(), "../index.html"); !strings.Contains(text, i18n.Of(i18n.En).Msg("back.boards")) {
		t.Errorf("the way back reads %q, want it to say it is a list", text)
	}
	if name := ">discovery</h1>"; !strings.Contains(buf.String(), name) || strings.Count(buf.String(), "discovery") != 2 {
		t.Error("the bar, and nothing on the board, should say the map's name")
	}
}

// The legend keys what the board is made of, and an opportunity is no part of a
// story map: it is a file of its own that the board links to, and that link says
// what it leads to. A board serving no opportunity mentions none, and one serving
// an opportunity mentions it once, on the link.
func TestStoryMapLegendKeysOnlyTheBoard(t *testing.T) {
	label := i18n.Of(i18n.En).Msg("label.opportunity")
	for served, want := range map[bool]int{false: 0, true: 1} {
		var opportunity *opportunityRef
		if served {
			opportunity = &opportunityRef{Name: "デモ", Path: "../opportunity/demo.html"}
		}
		b := Builder{}
		var buf bytes.Buffer
		if err := renderStoryMap(&buf, i18n.En, b.toStoryMapView(&domain.StoryMap{Name: "デモ"}, opportunity)); err != nil {
			t.Fatal(err)
		}
		// The search window over the page names every kind there is.
		page, _, _ := strings.Cut(buf.String(), "<dialog ")
		if got := strings.Count(page, label); got != want {
			t.Errorf("serving an opportunity: %v; the board says %q %d times, want %d", served, label, got, want)
		}
	}
}

// At the source: a story key that appears on two maps collects an opportunity
// ref per map, so its card can carry a chip for each.
func TestBuildStoryMapsCollectsMultipleOpportunitiesPerStory(t *testing.T) {
	usmDir := t.TempDir()
	mapYAML := func(name string) string {
		return "name: " + name + "\n" +
			"activities:\n" +
			"  - key: act\n" +
			"    name: Act\n" +
			"    steps:\n" +
			"      - key: step\n" +
			"        name: Step\n" +
			"        stories:\n" +
			"          - name: Shared story\n" +
			"            key: shared-story\n"
	}
	if err := os.WriteFile(filepath.Join(usmDir, "map-a.yaml"), []byte(mapYAML("Map A")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usmDir, "map-b.yaml"), []byte(mapYAML("Map B")), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outDir, "story-map"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := Builder{USMDir: usmDir, OutDir: outDir}

	built, err := b.buildStoryMaps(nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	refs := built.StoryOpportunities["shared-story"]
	if len(refs) != 2 {
		t.Fatalf("got %d opportunities for the shared story, want 2", len(refs))
	}
	names := map[string]string{}
	for _, r := range refs {
		names[r.Name] = r.Path
	}
	for name, key := range map[string]string{"Map A": "map-a", "Map B": "map-b"} {
		path, ok := names[name]
		if !ok {
			t.Fatalf("expected the shared story to belong to %q", name)
		}
		if want := "../story-map/" + key + ".html"; path != want {
			t.Fatalf("got path %q for %q, want %q", path, name, want)
		}
	}
}

// livt:automates livt://mapping/preview-story-map-in-browser/rule/R-06/example/EX-01
// At the source: the ref a story page links is the id its card carries on the
// built board, where the :target rule rings whichever card the link names.
func TestBuildStoryMapsPointsEachStoryAtItsCard(t *testing.T) {
	usmDir := t.TempDir()
	mapYAML := "name: Map A\n" +
		"activities:\n" +
		"  - key: act\n" +
		"    name: Act\n" +
		"    steps:\n" +
		"      - key: step\n" +
		"        name: Step\n" +
		"        stories:\n" +
		"          - name: Some story\n" +
		"            key: some-story\n"
	if err := os.WriteFile(filepath.Join(usmDir, "map-a.yaml"), []byte(mapYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outDir, "story-map"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := Builder{USMDir: usmDir, OutDir: outDir}

	built, err := b.buildStoryMaps(nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	cards := built.StoryCards["some-story"]
	if len(cards) != 1 || cards[0].Name != "Map A" {
		t.Fatalf("got cards %+v, want one on Map A", cards)
	}
	page, anchor, _ := strings.Cut(cards[0].Path, "#")
	if page != "../story-map/map-a.html" {
		t.Fatalf("got page %q, want the story's map", page)
	}
	html := readFile(t, filepath.Join(outDir, "story-map", "map-a.html"))
	if anchor == "" || !strings.Contains(html, `id="`+anchor+`"`) {
		t.Fatalf("expected the link's anchor %q to be a card's id on the board", anchor)
	}
	if !strings.Contains(html, ".opened-by-url:target") {
		t.Fatal("expected the board to ring the card a link lands on")
	}
}

func indexOf(t *testing.T, html, substr string) int {
	t.Helper()
	i := strings.Index(html, substr)
	if i == -1 {
		t.Fatalf("expected rendered story map to contain %q", substr)
	}
	return i
}

// matchingDivEnd returns the offset just past the </div> that closes the div
// opening at start, so callers can assert containment by position.
func matchingDivEnd(t *testing.T, html string, start int) int {
	t.Helper()
	depth := 0
	for i := start; i < len(html); {
		open := strings.Index(html[i:], "<div")
		close := strings.Index(html[i:], "</div>")
		if close == -1 {
			break
		}
		if open != -1 && open < close {
			depth++
			i += open + len("<div")
			continue
		}
		depth--
		i += close + len("</div>")
		if depth == 0 {
			return i
		}
	}
	t.Fatal("no matching </div> for the row container")
	return -1
}

// livt:automates livt://mapping/automate-from-master-in-impl-repos/rule/R-09/example/EX-07
// A board is filed under its opportunity's key whatever the map is called, so
// renaming it moves nothing. A map with no name at all is called by that key
// rather than rendering a blank title or a page with no filename.
func TestStoryMapPageIsFiledUnderItsKey(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.USMDir, "discovery.yaml"), "name: 協働ディスカバリー\nactivities: []\n")
	writeFile(t, filepath.Join(b.USMDir, "nameless.yaml"), "activities: []\n")
	b.singlePages = true
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	if html := readFile(t, filepath.Join(b.OutDir, "story-map", "discovery.html")); !strings.Contains(html, "協働ディスカバリー") {
		t.Error("the board filed under its key does not carry the map's name")
	}
	if html := readFile(t, filepath.Join(b.OutDir, "story-map", "nameless.html")); !strings.Contains(html, "<title>nameless - livt</title>") {
		t.Error("a map with no name is not called by its key")
	}
	if _, err := os.Stat(filepath.Join(b.OutDir, "story-map", ".html")); !os.IsNotExist(err) {
		t.Errorf("a nameless map wrote a page with no filename (stat error: %v)", err)
	}
}

// A key on the map names its story whether or not a story file describes it.
// With only an example mapping under that key, the card leads to the mapping,
// and the opportunity's progress row reads as the board does, not as the key.
func TestKeyWithOnlyAMappingLeadsToIt(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.OpportunitiesDir, "fixes.md"), "---\nname: 修正\n---\n\n一文\n")
	writeFile(t, filepath.Join(b.USMDir, "fixes.yaml"),
		"name: 修正マップ\nactivities:\n  - key: a\n    name: A\n    steps:\n      - key: s\n        name: S\n        stories:\n"+
			"          - key: fix-login-with-full-width-space\n            name: 全角スペースでログインできない\n")
	writeFile(t, filepath.Join(b.MappingsDir, "fix-login-with-full-width-space.yaml"),
		"name: 全角スペースを含むパスワードでログインできる\nrules:\n  - id: R-01\n    name: パスワードは入力どおりに比較する\n")
	b.singlePages = true
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	if html := readFile(t, filepath.Join(b.OutDir, "story-map", "fixes.html")); !strings.Contains(html, `href="../board/fixes.html#frame-mapping-fix-login-with-full-width-space"`) {
		t.Error("the card does not lead to the mapping filed under its key")
	}
	progress := readFile(t, filepath.Join(b.OutDir, "opportunity-progress", "fixes.html"))
	if !strings.Contains(progress, "全角スペースを含むパスワードでログインできる") {
		t.Error("the progress row is not named as its board is")
	}
}
