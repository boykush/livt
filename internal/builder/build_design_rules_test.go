package builder

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/designref"
)

func designRulesBuilder(t *testing.T) Builder {
	t.Helper()
	b := emptyDirsBuilder(t)
	b.DesignRulesDir = t.TempDir()
	return b
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-06
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-10/example/EX-01
func TestDesignRulesPageListsThemWithTheirInterfaces(t *testing.T) {
	b := designRulesBuilder(t)
	writeFile(t, filepath.Join(b.DesignRulesDir, "no-color-alone.yaml"),
		"interfaces: [gui]\nname: 色だけに頼らない\npurpose: 色の見分けがつかなくても読めるようにする\nbehaviors:\n  - 状態は言葉でも示す\n")
	writeFile(t, filepath.Join(b.DesignRulesDir, "newest-first.yaml"),
		"interfaces: [mcp, gui]\nname: 新しい順に並ぶ\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "design-rules.html")

	for _, want := range []string{
		// Each rule has its place, which is where its livt URI lands.
		`id="no-color-alone"`,
		`id="newest-first"`,
		"色だけに頼らない",
		"色の見分けがつかなくても読めるようにする",
		// Its behaviors are listed under it.
		"<li>状態は言葉でも示す</li>",
		"livt://design-rule/no-color-alone",
		// The list narrows by interface with the filter the other lists use,
		// and a rule with two interfaces stays under either.
		`data-filter-param="interface"`,
		`data-filter-values="[&#34;gui&#34;]"`,
		`data-filter-values="[&#34;mcp&#34;,&#34;gui&#34;]"`,
		// It stacks under the sidebar on a narrow screen, as the other lists do.
		`<div class="md:flex `,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("design-rules.html lacks %s", want)
		}
	}
	// The filter offers an interface once, however many rules are kept at it.
	for _, iface := range []string{"gui", "mcp"} {
		if n := strings.Count(html, `data-filter-value="`+iface+`"`); n != 1 {
			t.Errorf("the filter offers %s %d times, want once", iface, n)
		}
	}
	// A rule says each of its interfaces in words, not by colour alone.
	if n := strings.Count(html, `class="design-rule-interface `); n != 3 {
		t.Errorf("%d interfaces are said on the rules, want one and two", n)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09/example/EX-02
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09/example/EX-03
// The places that point at a design rule are collected with the reports and
// listed under it. They claim nothing about the rule being kept, so the page
// carries none of a board's marks of automation, on a rule with references
// or without.
func TestDesignRulesPageListsThePlacesThatPointAtARule(t *testing.T) {
	b := designRulesBuilder(t)
	writeFile(t, filepath.Join(b.DesignRulesDir, "no-color-alone.yaml"), "interfaces: [gui]\nname: 色だけに頼らない\n")
	writeFile(t, filepath.Join(b.DesignRulesDir, "another.yaml"), "interfaces: [gui]\nname: もう1つ\n")
	data, err := json.Marshal(collect.Report{Repo: "acme/web", Rev: "abc", Citations: []automation.Citation{}, DesignRuleReferences: []designref.Reference{
		{URI: "livt://design-rule/no-color-alone", File: "src/Badge.stories.js", Line: 3, URL: "https://example.com/Badge.stories.js#L3"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.AutomationsDir, "acme-web.json"), string(data))
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	html := readPage(t, b, "design-rules.html")

	for _, want := range []string{"web: Badge.stories.js:3", `href="https://example.com/Badge.stories.js#L3"`} {
		if !strings.Contains(html, want) {
			t.Errorf("design-rules.html lacks %s", want)
		}
	}
	if n := strings.Count(html, `class="design-rule-references`); n != 1 {
		t.Errorf("%d rules list references, want only the one pointed at", n)
	}
	for _, unwanted := range []string{"test-chip", "unautomated", "automated"} {
		if strings.Contains(html, unwanted) {
			t.Errorf("design-rules.html says %q, which is a board's word for automation", unwanted)
		}
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11/example/EX-01
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11/example/EX-05
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11/example/EX-06
// A rule of an example mapping that points at a design rule keeps its own name
// on the board, which names the design rule and leads to it, and the design
// rule's place lists the rule back.
func TestBoardNamesTheDesignRuleARulePointsAtAndTheDesignRuleListsItBack(t *testing.T) {
	b := designRulesBuilder(t)
	writeFile(t, filepath.Join(b.DesignRulesDir, "lists-narrow.yaml"), "interfaces: [gui]\nname: 一覧は絞り込みできる\n")
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"),
		"rules:\n  - id: R-01\n    name: 注文は絞り込める\n    design_rules:\n      - lists-narrow\n    examples:\n      - id: EX-01\n        name: 選ぶと絞り込まれる\n"+
			"  - id: R-02\n    name: まだ書かれていないものを指す\n    design_rules:\n      - not-written\n")
	b.singlePages = true
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	board := readPage(t, b, "mapping/checkout.html")
	for _, want := range []string{
		"注文は絞り込める",
		"一覧は絞り込みできる",
		`href="../design-rules.html#lists-narrow"`,
		"選ぶと絞り込まれる",
		// One the repository does not hold is shown by its key and marked.
		"not-written",
		"design-rule-unknown",
	} {
		if !strings.Contains(board, want) {
			t.Errorf("the board lacks %q", want)
		}
	}

	rules := readPage(t, b, "design-rules.html")
	if !strings.Contains(rules, `href="other-board/index.html#frame-mapping-checkout-rule-R-01"`) {
		t.Error("the design rule does not list the rule that points at it")
	}
}
