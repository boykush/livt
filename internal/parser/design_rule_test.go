package parser

import (
	"os"
	"path/filepath"
	"strings"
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
	writeDesignRule(t, dir, "gui.yaml", `- key: lists-narrow-by-opportunity
  name: 一覧はオポチュニティで絞り込みできる
  purpose: 取り組んでいるオポチュニティの分だけを読めるようにする。
  recommendations:
    - 絞り込み状態をURLで共有できる
- key: back-to-the-sticky
  name: 付箋に戻る
- name: キーなし
- key: lists-narrow-by-opportunity
  name: 同じキー
`)
	writeDesignRule(t, dir, "mcp.yaml", "- key: read-by-livt-uri\n  name: livt URI で読む\n")
	writeDesignRule(t, dir, "admin-gui.yaml", "- key: lists-narrow-by-opportunity\n  name: 一覧はオポチュニティで絞り込みできる\n")
	// A file below an interface is not read: an interface is one file.
	writeDesignRule(t, dir, "gui/nested.yaml", "- key: nested\n  name: 深すぎる\n")

	rules, err := ParseAllDesignRules(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rules {
		got = append(got, r.Interface+"/"+r.Key)
	}
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-09
	// By interface, then in the order the file lists them.
	want := []string{"admin-gui/lists-narrow-by-opportunity", "gui/lists-narrow-by-opportunity", "gui/back-to-the-sticky", "mcp/read-by-livt-uri"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("rules = %v, want %v", got, want)
	}
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-08
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-10
	if r := rules[1]; r.Name != "一覧はオポチュニティで絞り込みできる" || r.Purpose != "取り組んでいるオポチュニティの分だけを読めるようにする。" ||
		len(r.Recommendations) != 1 || r.Recommendations[0] != "絞り込み状態をURLで共有できる" {
		t.Errorf("gui/lists-narrow-by-opportunity = %+v, want its name, purpose and recommendation", r)
	}

	// An entry with no key, or with a key its file already used, is read past
	// and named by its position.
	stray, err := DesignRulesWithoutKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(stray, "|") != "gui.yaml: entry 3|gui.yaml: entry 4" {
		t.Errorf("entries without a key = %v, want the third and fourth of gui.yaml", stray)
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
	writeDesignRule(t, dir, "gui.yaml", "- key: no-color-alone\n  name: 色だけに頼らない\n")
	if _, err := ParseDesignRule(dir, "..", "no-color-alone"); err == nil {
		t.Error("an interface of .. was read")
	}
	if _, err := ParseDesignRule(dir, "gui", "../gui/no-color-alone"); err == nil {
		t.Error("a key holding a path was read")
	}
}
