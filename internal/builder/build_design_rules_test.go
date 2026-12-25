package builder

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

func designRulesBuilder(t *testing.T) Builder {
	t.Helper()
	b := emptyDirsBuilder(t)
	b.DesignRulesDir = t.TempDir()
	return b
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-02
func TestDesignRulesPageListsThemByInterface(t *testing.T) {
	b := designRulesBuilder(t)
	writeFile(t, filepath.Join(b.DesignRulesDir, "gui", "no-color-alone.md"),
		"---\nname: 色だけに頼らない\n---\n\n色の見分けがつかなくても読めるようにする\n")
	writeFile(t, filepath.Join(b.DesignRulesDir, "mcp", "reading-an-unknown-key-is-not-found.md"),
		"---\nname: 存在しなければ not found を返す\n---\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "design-rules.html")

	for _, want := range []string{
		// Each rule has its place, which is where its livt URI lands.
		`id="gui/no-color-alone"`,
		`id="mcp/reading-an-unknown-key-is-not-found"`,
		"色だけに頼らない",
		"色の見分けがつかなくても読めるようにする",
		"livt://design-rule/gui/no-color-alone",
		// The list narrows by interface with the filter the other lists use.
		// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09
		// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09/example/EX-01
		`data-filter-param="interface"`,
		`data-filter-value="gui"`,
		`data-filter-value="mcp"`,
		`data-filter-values="[&#34;gui&#34;]"`,
		// It stacks under the sidebar on a narrow screen, as the other lists do.
		`<div class="md:flex `,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("design-rules.html lacks %s", want)
		}
	}
	if gui, mcp := strings.Index(html, `id="gui/no-color-alone"`), strings.Index(html, `id="mcp/reading`); gui > mcp {
		t.Error("gui's rule comes after mcp's, want interface order")
	}
	// The interface is said in words on each rule.
	if !strings.Contains(html, `design-rule-interface text-[11px] text-teal-700 bg-teal-50 border border-teal-200 rounded-full px-2 py-0.5">gui</span>`) {
		t.Error("a rule does not say its interface in words")
	}
}

func TestSidebarLeadsToDesignRulesOnlyWhenThereIsOne(t *testing.T) {
	b := designRulesBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readPage(t, b, "index.html"), `href="design-rules.html"`) {
		t.Error("the sidebar leads to design rules in a repository that has none")
	}

	writeFile(t, filepath.Join(b.DesignRulesDir, "gui", "no-color-alone.md"), "---\nname: 色だけに頼らない\n---\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readPage(t, b, "index.html"), `href="design-rules.html"`) {
		t.Error("the sidebar does not lead to the design rules")
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-05
func TestBoardShowsTheDesignRuleInARulesPlace(t *testing.T) {
	b := designRulesBuilder(t)
	writeFile(t, filepath.Join(b.DesignRulesDir, "gui", "no-color-alone.md"), "---\nname: 違いを色だけに頼って示さない\n---\n")
	writeFile(t, filepath.Join(b.StoriesDir, "show-status.md"), "---\nname: 自動化の状態を出す\n---\n\n本文\n")
	writeFile(t, filepath.Join(b.MappingsDir, "show-status.yaml"),
		"rules:\n"+
			"  - id: R-01\n"+
			"    design_rule: gui/no-color-alone\n"+
			"    examples:\n"+
			"      - id: EX-01\n"+
			"        name: チップはアイコンと形で見分けられる\n"+
			"  - id: R-02\n"+
			"    design_rule: gui/not-written-yet\n"+
			"  - id: R-03\n"+
			"    design_rule: gui/no-color-alone\n"+
			"    status: retired\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	board := readPage(t, b, "mapping/show-status.html")
	for _, want := range []string{
		// The sticky carries the design rule's name and leads to it.
		"違いを色だけに頼って示さない",
		`href="../design-rules.html#gui/no-color-alone"`,
		"チップはアイコンと形で見分けられる",
		// One the repository does not hold is shown as written, and marked.
		"gui/not-written-yet",
		"design-rule-unknown",
	} {
		if !strings.Contains(board, want) {
			t.Errorf("the board lacks %s", want)
		}
	}

	// The design rule says which stories keep it, and a closed rule is not one.
	rules := readPage(t, b, "design-rules.html")
	if !strings.Contains(rules, `href="mapping/show-status.html#rule-R-01"`) {
		t.Error("the design rule does not lead back to the rule standing in for it")
	}
	if strings.Contains(rules, `#rule-R-03"`) {
		t.Error("the design rule lists a retired rule as keeping it")
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-08
func TestDesignRulePageShowsTheTestsThatCiteIt(t *testing.T) {
	b := designRulesBuilder(t)
	writeFile(t, filepath.Join(b.DesignRulesDir, "gui", "filter-keeps-its-state-in-the-url.md"), "---\nname: 絞り込みの状態はURLに残る\n---\n")
	writeFile(t, filepath.Join(b.DesignRulesDir, "gui", "no-color-alone.md"), "---\nname: 違いを色だけに頼って示さない\n---\n")
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-08/example/EX-01
	writeAutomations(t, b, "livt://design-rule/gui/filter-keeps-its-state-in-the-url")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "design-rules.html")

	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-08/example/EX-02
	cited := html[strings.Index(html, `id="gui/filter-keeps-its-state-in-the-url"`):strings.Index(html, `id="gui/no-color-alone"`)]
	if !strings.Contains(cited, "test-chip") || !strings.Contains(cited, "x_test.go:1") {
		t.Error("the cited design rule does not show the test that cites it")
	}

	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-08/example/EX-03
	uncited := html[strings.Index(html, `id="gui/no-color-alone"`):]
	if strings.Contains(uncited, "test-chip") {
		t.Error("a design rule nobody cites shows a test")
	}
	if tasks := readPage(t, b, "tasks.html"); strings.Contains(tasks, "違いを色だけに頼って示さない") {
		t.Error("a design rule nobody cites is listed as a task")
	}
}

// The lists share one filter, so the rule is checked on that part once: every
// page that offers a filter carries the shared bar and the shared script, and
// the script keeps the selection in the bar's own query parameter. No browser
// runs it here.
//
// livt:automates livt://design-rule/gui/filter-keeps-its-state-in-the-url
func TestEveryListThatNarrowsUsesTheSharedFilter(t *testing.T) {
	b := filledBuilder(t)
	b.DesignRulesDir = t.TempDir()
	writeFile(t, filepath.Join(b.DesignRulesDir, "gui", "no-color-alone.md"), "---\nname: 違いを色だけに頼って示さない\n---\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	pages, err := filepath.Glob(filepath.Join(b.OutDir, "*.html"))
	if err != nil {
		t.Fatal(err)
	}
	narrowing := 0
	for _, path := range pages {
		page := filepath.Base(path)
		html := readPage(t, b, page)
		if !strings.Contains(html, "data-filter-bar") {
			continue
		}
		narrowing++
		for _, hook := range []string{
			// The selection is read from the URL when the page opens,
			"new URLSearchParams(location.search).get(PARAM)",
			// written back to it on every choice, and removed when cleared,
			"params.set(PARAM, selected)",
			"params.delete(PARAM)",
			"history.replaceState",
			// and the bar has the button that clears it.
			`data-filter-value=""`,
		} {
			if !strings.Contains(html, hook) {
				t.Errorf("%s offers a filter without the shared one: %s is missing", page, hook)
			}
		}
		if n := strings.Count(html, "new URLSearchParams(location.search).get("); n != 1 {
			t.Errorf("%s reads the URL in %d places, want the shared script alone", page, n)
		}
	}
	if narrowing < 3 {
		t.Errorf("%d page(s) offer a filter, want the lists that narrow among them", narrowing)
	}
}

// Where a list of each kind of thing a livt URI names is found, when an
// opportunity has many of that kind. A kind an opportunity has one of, or none,
// has no list to narrow; an example is read under its rule and has no list.
var listOfManyPerOpportunity = map[uri.Kind]string{
	uri.KindStory:    "stories.html",
	uri.KindMapping:  "index.html",
	uri.KindRule:     "tasks.html",
	uri.KindQuestion: "tasks.html",
	uri.KindExample:  "",

	uri.KindOpportunity:       "",
	uri.KindOpportunityCanvas: "",
	uri.KindStoryMap:          "",
	uri.KindTerm:              "",
	uri.KindDesignRule:        "",
}

// The rule is about every list of what an opportunity has many of, so it is
// held over every kind a livt URI names: a kind added later has to say here
// whether it has such a list, and the list has to narrow.
//
// livt:automates livt://design-rule/gui/lists-narrow-by-opportunity
func TestEveryListOfWhatAnOpportunityHasManyOfNarrowsByOpportunity(t *testing.T) {
	b := filledBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	checked := map[string]bool{}
	for _, shape := range uri.Shapes {
		page, known := listOfManyPerOpportunity[shape.Kind]
		if !known {
			t.Errorf("%s: not said whether an opportunity has many of it, and where they are listed", shape.Kind)
			continue
		}
		if page == "" || checked[page] {
			continue
		}
		checked[page] = true
		if html := readPage(t, b, page); !strings.Contains(html, `data-filter-param="opportunity"`) {
			t.Errorf("%s lists %ss and does not narrow by opportunity", page, shape.Kind)
		}
	}
	if len(checked) == 0 {
		t.Fatal("no list was checked")
	}
}
