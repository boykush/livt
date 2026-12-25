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
	writeFile(t, filepath.Join(b.DesignRulesDir, "gui.yaml"),
		"- key: no-color-alone\n  name: 色だけに頼らない\n  purpose: 色の見分けがつかなくても読めるようにする\n  promises:\n    - 状態は言葉でも示す\n")
	writeFile(t, filepath.Join(b.DesignRulesDir, "mcp.yaml"),
		"- key: reading-an-unknown-key-is-not-found\n  name: 存在しなければ not found を返す\n")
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
		// What the interface keeps true is listed under the purpose.
		"<li>状態は言葉でも示す</li>",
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

	writeFile(t, filepath.Join(b.DesignRulesDir, "gui.yaml"), "- key: no-color-alone\n  name: 色だけに頼らない\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readPage(t, b, "index.html"), `href="design-rules.html"`) {
		t.Error("the sidebar does not lead to the design rules")
	}
}
