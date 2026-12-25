package builder

import (
	"path/filepath"
	"strings"
	"testing"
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
	// The interface is said in words on each rule, not by colour alone.
	if !strings.Contains(html, `design-rule-interface`) {
		t.Error("a rule does not say its interface")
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
