package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func writeDesignRule(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01
func TestParseAllDesignRulesReadsThemByInterface(t *testing.T) {
	dir := t.TempDir()
	writeDesignRule(t, dir, "gui/no-color-alone.md", "---\nname: 色だけに頼らない\n---\n\n色の見分けがつかなくても読めるようにする\n")
	writeDesignRule(t, dir, "mcp/reading-an-unknown-key-is-not-found.md", "---\nname: 存在しなければ not found を返す\n---\n")
	writeDesignRule(t, dir, "admin-gui/no-color-alone.md", "---\nname: 色だけに頼らない\n---\n")
	// Neither of these is under exactly one interface.
	writeDesignRule(t, dir, "stray.md", "---\nname: インターフェースなし\n---\n")
	writeDesignRule(t, dir, "gui/forms/nested.md", "---\nname: 深すぎる\n---\n")

	rules, err := ParseAllDesignRules(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rules {
		got = append(got, r.Interface+"/"+r.Key)
	}
	want := []string{"admin-gui/no-color-alone", "gui/no-color-alone", "mcp/reading-an-unknown-key-is-not-found"}
	if len(got) != len(want) {
		t.Fatalf("rules = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rules = %v, want %v", got, want)
		}
	}
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-01
	if r := rules[1]; r.Name != "色だけに頼らない" || r.Body != "色の見分けがつかなくても読めるようにする" {
		t.Errorf("gui/no-color-alone = %+v, want its name and the reason beside it", r)
	}

	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-03
	stray, err := DesignRulesWithoutInterface(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(stray) != 1 || stray[0] != "stray.md" {
		t.Errorf("files without an interface = %v, want [stray.md]", stray)
	}
}

func TestParseAllDesignRulesReadsNothingFromAnUnsetDirectory(t *testing.T) {
	// The working directory has subdirectories holding Markdown; an unset
	// directory must not read them as interfaces.
	rules, err := ParseAllDesignRules("")
	if err != nil || len(rules) != 0 {
		t.Errorf("rules = %v, err = %v, want none", rules, err)
	}
}

func TestParseDesignRuleRefusesAReferenceThatLeavesTheDirectory(t *testing.T) {
	dir := t.TempDir()
	writeDesignRule(t, dir, "gui/no-color-alone.md", "---\nname: 色だけに頼らない\n---\n")
	if _, err := ParseDesignRule(dir, "..", "no-color-alone"); err == nil {
		t.Error("an interface of .. was read")
	}
	if _, err := ParseDesignRule(dir, "gui", "../gui/no-color-alone"); err == nil {
		t.Error("a key holding a path was read")
	}
}
