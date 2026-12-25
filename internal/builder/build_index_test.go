package builder

// livt:automates livt://mapping/overview-open-questions/rule/R-02

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/collect"
)

// emptyDirsBuilder returns a Builder whose resource directories are all empty so
// sidebar counts are deterministic and only the passed-in tiles drive output.
func emptyDirsBuilder(t *testing.T) Builder {
	t.Helper()
	return Builder{
		OpportunitiesDir: t.TempDir(),
		CanvasesDir:      t.TempDir(),
		MappingsDir:      t.TempDir(),
		StoriesDir:       t.TempDir(),
		USMDir:           t.TempDir(),
		UbiquitousDir:    t.TempDir(),
		AutomationsDir:   t.TempDir(),
		OutDir:           t.TempDir(),
	}
}

// writeAutomations stands in for what an implementation repository pushes, so
// a test can make a rule automated the only way anything now can: by citing it
// from a test.
func writeAutomations(t *testing.T, b Builder, uris ...string) {
	t.Helper()
	citations := make([]automation.Citation, 0, len(uris))
	for i, u := range uris {
		citations = append(citations, automation.Citation{URI: u, File: "x_test.go", Line: i + 1})
	}
	data, err := json.MarshalIndent(collect.Report{Repo: "acme/impl", Rev: "abc123", Citations: citations}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.AutomationsDir, "impl.json"), string(data))
}

func TestBuildMappingsIndexRendersPreviewCards(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.buildMappingsIndex([]mappingTile{{Key: "checkout", Name: "Checkout flow"}}, nil); err != nil {
		t.Fatal(err)
	}

	out, err := os.ReadFile(filepath.Join(b.OutDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)

	for _, want := range []string{
		"Example Mappings",            // section / sidebar label
		"Checkout flow",               // tile title
		`src="mapping/checkout.html"`, // iframe preview source
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing %q", want)
		}
	}
}

func TestBuildMappingsIndexEmptyState(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.buildMappingsIndex(nil, nil); err != nil {
		t.Fatal(err)
	}

	out, err := os.ReadFile(filepath.Join(b.OutDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "No example mappings yet.") {
		t.Fatal("expected English empty-state message when no mappings exist")
	}
}

// livt:automates livt://mapping/overview-open-questions/rule/R-01/example/EX-01
// livt:automates livt://mapping/overview-open-questions/rule/R-02/example/EX-01
// And R-02/EX-01, and their mirrors in overview-unautomated-rules: the Tasks
// page gathers both flanks in one place, each item carrying the story it came
// from and a link to its sticky.
func TestBuildTasksListsOpenQuestionsAndUnautomatedRules(t *testing.T) {
	b := emptyDirsBuilder(t)
	questions := []taskItem{{
		Kind: "question", ID: "Q-01", Text: "解決した疑問はどう扱うか",
		StoryKey: "overview-open-questions", MappingName: "未解決の疑問を横断で見渡す",
		StoryPath: "story/overview-open-questions.html", MappingPath: "mapping/overview-open-questions.html#question-Q-01",
	}}
	rules := []taskItem{{
		Kind: "rule", ID: "R-01", Text: "未自動化のルールは全実例マッピングを横断して一覧できる",
		StoryKey: "overview-unautomated-rules", MappingName: "未自動化のルールを横断で見渡す",
		StoryPath: "story/overview-unautomated-rules.html", MappingPath: "mapping/overview-unautomated-rules.html#rule-R-01",
	}}
	if err := b.buildTasks(taskSet{Questions: questions, UnautomatedRules: rules}, nil, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	for _, want := range []string{
		"解決した疑問はどう扱うか",                // a question, gathered from its mapping
		"未自動化のルールは全実例マッピングを横断して一覧できる", // an un-automated rule, gathered from another
		"未解決の疑問を横断で見渡す",               // the story a question came from
		"未自動化のルールを横断で見渡す",             // the story a rule came from
		`href="mapping/overview-open-questions.html#question-Q-01"`,
		`href="mapping/overview-unautomated-rules.html#rule-R-01"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("tasks.html missing %q", want)
		}
	}
}

// livt:automates livt://mapping/overview-open-questions/rule/R-01/example/EX-03
// And its mirror in overview-unautomated-rules: each list says so when there
// is nothing left in it — an empty questions list and a fully automated livt
// repository read differently.
func TestBuildTasksEmptyStatesReadPerList(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.buildTasks(taskSet{}, nil, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	for _, want := range []string{"No open questions.", "No proposed rules.", "Every accepted rule is automated."} {
		if !strings.Contains(html, want) {
			t.Fatalf("tasks.html missing empty state %q", want)
		}
	}
}

// livt:automates livt://mapping/derive-automation-status/rule/R-01/example/EX-02
// Nothing collected is not the same answer as collected and found nothing: the
// un-automated list would otherwise print every accepted rule as work to do on
// a livt repository nobody has pointed an implementation at, and its empty
// state would congratulate one that has no rules.
func TestBuildTasksLeavesAutomationOffWhenNothingWasCollected(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.buildTasks(oneOfEachTask(nil), nil, false); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	for _, gone := range []string{"Un-automated Rules", "Every accepted rule is automated.", "A rule"} {
		if strings.Contains(html, gone) {
			t.Fatalf("tasks.html still shows %q with nothing collected", gone)
		}
	}
	// The other two lists close by a conversation and by agreement, and neither
	// waits on a report.
	for _, want := range []string{"Open Questions", "A question", "Proposed Rules", "A proposal"} {
		if !strings.Contains(html, want) {
			t.Fatalf("tasks.html dropped %q, which does not depend on a report", want)
		}
	}
}

// oneOfEachTask is a Tasks page holding one item per list, all on the same
// opportunity, so a filter test exercises every section.
func oneOfEachTask(opp []opportunityRef) taskSet {
	return taskSet{
		Questions:        []taskItem{{Kind: "question", Text: "A question", MappingName: "S", Opportunities: opp}},
		ProposedRules:    []taskItem{{Kind: "proposed-rule", Text: "A proposal", MappingName: "S", Opportunities: opp}},
		UnautomatedRules: []taskItem{{Kind: "rule", Text: "A rule", MappingName: "S", Opportunities: opp}},
	}
}

// livt:automates livt://mapping/overview-open-questions/rule/R-03
// And its mirror in overview-unautomated-rules: one filter bar, one axis,
// driving every card on the page whichever list it sits in.
func TestBuildTasksFilterCoversEveryList(t *testing.T) {
	b := emptyDirsBuilder(t)
	opp := []opportunityRef{{Name: "協働ディスカバリー", Path: "story-map/協働ディスカバリー.html"}}
	if err := b.buildTasks(oneOfEachTask(opp), []string{"協働ディスカバリー"}, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	// The attribute also appears in the script's selector, so match the element.
	if got := strings.Count(html, "data-filter-bar "); got != 1 {
		t.Fatalf("filter bar rendered %d times, want one bar driving every list", got)
	}
	if got := strings.Count(html, `data-filter-values="[&#34;協働ディスカバリー&#34;]"`); got != 3 {
		t.Fatalf("filter hook on %d cards, want the question, the proposal and the rule", got)
	}
	if !strings.Contains(html, `data-filter-value="協働ディスカバリー"`) {
		t.Fatal("expected a filter button carrying the opportunity name")
	}
	// livt:automates livt://mapping/overview-open-questions/rule/R-03/example/EX-03
	// And its mirror in overview-unautomated-rules: the selection rides in the
	// query param, so a filtered Tasks page is shareable and restores on load.
	for _, hook := range []string{"URLSearchParams", `data-filter-param="opportunity"`, "history.replaceState"} {
		if !strings.Contains(html, hook) {
			t.Fatalf("expected the filter to sync the URL, missing %q", hook)
		}
	}
}

// Filtering to an opportunity a section has nothing for must not leave its
// heading claiming the unfiltered count over an empty gap. The section needs
// three things for the shared filter to put that right, and the filter has to
// actually use them — hooks nothing reads would render the same defect.
func TestBuildTasksSectionsStayHonestWhenAFilterEmptiesThem(t *testing.T) {
	b := emptyDirsBuilder(t)
	opp := []opportunityRef{{Name: "協働ディスカバリー", Path: "story-map/協働ディスカバリー.html"}}
	if err := b.buildTasks(oneOfEachTask(opp), []string{"協働ディスカバリー"}, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	// Match the elements, not the bare attribute: the filter script mentions
	// each name again in its own selectors, which the last assertion checks for.
	for _, hook := range []string{
		"data-filter-scope class=", // the countable group
		"<span data-filter-count",  // the number to correct
		"<p data-filter-empty",     // the line explaining the gap
	} {
		if got := strings.Count(html, hook); got != 3 {
			t.Errorf("%s appears %d times, want one per section", hook, got)
		}
	}

	// The filtered-empty line ships hidden, so an unfiltered page does not carry
	// two empty states at once.
	if !strings.Contains(html, `data-filter-empty style="display: none"`) {
		t.Error("expected the filtered-empty line to start hidden")
	}
	// It has to say the filter emptied the section, not that the livt repository is done —
	// "Every accepted rule is automated." would be a lie about the livt repository.
	for _, msg := range []string{
		"No open questions for this opportunity.",
		"No proposed rules for this opportunity.",
		"Every accepted rule for this opportunity is automated.",
	} {
		if !strings.Contains(html, msg) {
			t.Errorf("missing filtered-empty line %q", msg)
		}
	}

	// Without this the hooks are inert decoration and the count never moves.
	for _, selector := range []string{"[data-filter-scope]", "[data-filter-count]", "[data-filter-empty]"} {
		if !strings.Contains(html, selector) {
			t.Errorf("filter script never reads %s, so the section cannot correct itself", selector)
		}
	}
}

// An item whose story has no page still names its story; only the link drops.
func TestBuildTasksItemWithoutStoryPageStillNamesItsStory(t *testing.T) {
	b := emptyDirsBuilder(t)
	questions := []taskItem{{Kind: "question", Text: "A question", MappingName: "orphan-story"}}
	if err := b.buildTasks(taskSet{Questions: questions}, nil, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	if !strings.Contains(html, "orphan-story") {
		t.Fatal("expected the story name even with no page to link to")
	}
	if strings.Contains(html, `href="story/`) {
		t.Fatal("expected no story link when the story has no page")
	}
}

func TestBuildStoryMapsIndexRendersPreviewCards(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.buildStoryMapsIndex([]storyMapTile{{Key: "discovery", Name: "協働ディスカバリー"}}); err != nil {
		t.Fatal(err)
	}

	out, err := os.ReadFile(filepath.Join(b.OutDir, "story-maps.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	// The board is filed under the key; the name is only what the tile shows.
	if !strings.Contains(html, `href="story-map/discovery.html"`) {
		t.Fatal("expected tile to link to the story map board")
	}
	if !strings.Contains(html, "協働ディスカバリー") {
		t.Fatal("expected the tile to show the map's name")
	}
	if !strings.Contains(html, `src="story-map/discovery.html"`) {
		t.Fatal("expected story map preview iframe source")
	}
	if !strings.Contains(html, "Story Maps") {
		t.Fatal("expected Story Maps label")
	}
}

func TestBuildStoriesIndexRendersList(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.buildStoriesIndex([]storyItem{{Key: "first-story", Name: "First story"}}, nil); err != nil {
		t.Fatal(err)
	}

	out, err := os.ReadFile(filepath.Join(b.OutDir, "stories.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	if !strings.Contains(html, "First story") {
		t.Fatal("expected story name in list")
	}
	if !strings.Contains(html, `href="story/first-story.html"`) {
		t.Fatal("expected link to story page")
	}
}

func readRendered(t *testing.T, path string) string {
	t.Helper()
	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// livt:automates livt://mapping/filter-lists-by-opportunity/rule/R-02/example/EX-01
// A story on one map carries a chip named after that opportunity (the map),
// linked to its board, in place of the old generic "Story Map" badge.
func TestBuildStoriesIndexShowsOpportunityChipNamedAfterTheMap(t *testing.T) {
	b := emptyDirsBuilder(t)
	items := []storyItem{{
		Key:  "filter-lists-by-opportunity",
		Name: "Filter lists by opportunity",
		Opportunities: []opportunityRef{
			{Name: "協働ディスカバリー", Path: "story-map/collaborative-discovery.html"},
		},
	}}
	if err := b.buildStoriesIndex(items, nil); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "stories.html"))

	if !strings.Contains(html, "協働ディスカバリー") {
		t.Fatal("expected the opportunity (map) name on the story card")
	}
	if !strings.Contains(html, `href="story-map/collaborative-discovery.html"`) {
		t.Fatal("expected the opportunity chip to link to the map board")
	}
	if strings.Contains(html, `>Story Map</span>`) {
		t.Fatal(`expected the generic "Story Map" badge to be replaced by an opportunity chip`)
	}
}

// livt:automates livt://mapping/filter-lists-by-opportunity/rule/R-02/example/EX-04
// A story on several maps carries one chip per map.
func TestBuildStoriesIndexShowsAChipPerMapForMultiMapStory(t *testing.T) {
	b := emptyDirsBuilder(t)
	items := []storyItem{{
		Key:  "record-rule-automation",
		Name: "Record rule automation",
		Opportunities: []opportunityRef{
			{Name: "協働ディスカバリー", Path: "story-map/collaborative-discovery.html"},
			{Name: "ディスカバリーと開発のギャップ", Path: "story-map/discovery-development-gap.html"},
		},
	}}
	if err := b.buildStoriesIndex(items, nil); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "stories.html"))

	for _, o := range items[0].Opportunities {
		if !strings.Contains(html, o.Name) {
			t.Fatalf("expected a chip for map %q", o.Name)
		}
		if !strings.Contains(html, `href="`+o.Path+`"`) {
			t.Fatalf("expected chip for %q to link to its board", o.Name)
		}
	}
}

// livt:automates livt://mapping/filter-lists-by-opportunity/rule/R-02/example/EX-05
// A story on no map carries no chip and its filter data is empty, so it
// matches no opportunity filter axis.
func TestBuildStoriesIndexStoryOnNoMapHasNoChipAndMatchesNoFilter(t *testing.T) {
	b := emptyDirsBuilder(t)
	items := []storyItem{{
		Key:  "orphan-story",
		Name: "Orphan story",
	}}
	if err := b.buildStoriesIndex(items, nil); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "stories.html"))

	if !strings.Contains(html, `data-filter-values="[]"`) {
		t.Fatal("expected an empty opportunity set so the card matches no filter")
	}
	if strings.Contains(html, "story-map/") {
		t.Fatal("expected no opportunity chip linking to a map board")
	}
}

// livt:automates livt://mapping/filter-lists-by-opportunity/rule/R-01
// The Stories list renders opportunity filter controls, including a reset.
func TestBuildStoriesIndexRendersOpportunityFilterControls(t *testing.T) {
	b := emptyDirsBuilder(t)
	items := []storyItem{{Key: "s", Name: "S", Opportunities: []opportunityRef{{Name: "協働ディスカバリー", Path: "story-map/collaborative-discovery.html"}}}}
	if err := b.buildStoriesIndex(items, []string{"協働ディスカバリー"}); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "stories.html"))

	if !strings.Contains(html, "data-filter-bar") {
		t.Fatal("expected an opportunity filter bar")
	}
	if !strings.Contains(html, `data-filter-value="協働ディスカバリー"`) {
		t.Fatal("expected a filter button carrying the opportunity name")
	}
	if !strings.Contains(html, `data-filter-value=""`) || !strings.Contains(html, ">All<") {
		t.Fatal("expected an All button that clears the filter")
	}
}

// livt:automates livt://mapping/filter-lists-by-opportunity/rule/R-03
// The filter runs client-side (no network) and reflects its state in the
// ?opportunity= query param so a shared URL restores the same view.
func TestBuildStoriesIndexFilterIsClientSideAndSyncsURL(t *testing.T) {
	b := emptyDirsBuilder(t)
	items := []storyItem{{Key: "s", Name: "S"}}
	if err := b.buildStoriesIndex(items, []string{"協働ディスカバリー"}); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "stories.html"))

	for _, hook := range []string{"<script>", "URLSearchParams", `data-filter-param="opportunity"`, "history.replaceState"} {
		if !strings.Contains(html, hook) {
			t.Fatalf("expected client-side filter hook %q", hook)
		}
	}
	for _, network := range []string{"fetch(", "XMLHttpRequest"} {
		if strings.Contains(html, network) {
			t.Fatalf("filter must stay client-side, found %q", network)
		}
	}
}

// livt:automates livt://mapping/filter-lists-by-opportunity/rule/R-01/example/EX-02
// And R-02: the Example Mappings list carries the same opportunity chip and
// filter, resolved through mapping → story → map.
func TestBuildMappingsIndexShowsOpportunityChipsAndFilter(t *testing.T) {
	b := emptyDirsBuilder(t)
	tiles := []mappingTile{{
		Key:  "filter-lists-by-opportunity",
		Name: "Filter lists by opportunity",
		Opportunities: []opportunityRef{
			{Name: "協働ディスカバリー", Path: "story-map/collaborative-discovery.html"},
		},
	}}
	if err := b.buildMappingsIndex(tiles, []string{"協働ディスカバリー"}); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "index.html"))

	if !strings.Contains(html, `data-filter-values="[&#34;協働ディスカバリー&#34;]"`) {
		t.Fatal("expected the tile to carry its opportunity set as the filter hook")
	}
	if !strings.Contains(html, `href="story-map/collaborative-discovery.html"`) {
		t.Fatal("expected the mapping tile's opportunity chip to link to the map board")
	}
	if !strings.Contains(html, "data-filter-bar") {
		t.Fatal("expected an opportunity filter bar on the Example Mappings list")
	}
}

// A mapping tile on no map has an empty filter set, matching no opportunity axis.
func TestBuildMappingsIndexTileOnNoMapHasEmptyFilterData(t *testing.T) {
	b := emptyDirsBuilder(t)
	tiles := []mappingTile{{Key: "orphan", Name: "Orphan"}}
	if err := b.buildMappingsIndex(tiles, nil); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "index.html"))
	if !strings.Contains(html, `data-filter-values="[]"`) {
		t.Fatal("expected an empty opportunity set on a mapping with no map")
	}
}

// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-03
// Proposed rules get a list of their own, closed by agreement rather than by
// a test.
func TestBuildTasksListsProposedRulesApart(t *testing.T) {
	b := emptyDirsBuilder(t)
	proposed := []taskItem{{
		Kind: "proposed-rule", ID: "R-02", Text: "提案中のルール",
		StoryKey: "checkout", MappingName: "Checkout", MappingPath: "mapping/checkout.html#rule-R-02",
	}}
	if err := b.buildTasks(taskSet{ProposedRules: proposed}, nil, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	for _, want := range []string{
		"Proposed Rules",
		"closed by agreement",
		"提案中のルール",
		`href="mapping/checkout.html#rule-R-02"`,
		// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-03/example/EX-03
		// With only a proposal on file, the un-automated list's empty line must not
		// claim every rule is automated.
		"Every accepted rule is automated.",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("tasks.html missing %q", want)
		}
	}
}

// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-03/example/EX-03
// The Tasks page lists who each proposed rule is waiting on beside it.
func TestBuildTasksShowsDecisionMakersOnProposedRules(t *testing.T) {
	b := emptyDirsBuilder(t)
	proposed := []taskItem{{
		Kind: "proposed-rule", ID: "R-02", Text: "提案中のルール",
		StoryKey: "checkout", MappingName: "チェックアウト",
		MappingPath: "mapping/checkout.html#rule-R-02", DecisionMakers: []string{"@alice", "@bob"},
	}}
	if err := b.buildTasks(taskSet{ProposedRules: proposed}, nil, true); err != nil {
		t.Fatal(err)
	}
	html := readRendered(t, filepath.Join(b.OutDir, "tasks.html"))

	for _, who := range []string{">@alice</span>", ">@bob</span>"} {
		if !strings.Contains(html, who) {
			t.Fatalf("tasks.html missing %q beside the proposed rule", who)
		}
	}
}
