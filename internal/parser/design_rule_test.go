package parser

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/boykush/livt/internal/domain"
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
func TestParseAllDesignRulesReadsOneFromEachFile(t *testing.T) {
	dir := t.TempDir()
	writeDesignRule(t, dir, "newest-first.yaml", "interfaces: [gui, mcp]\nname: 新しい順に並ぶ\n")
	writeDesignRule(t, dir, "lists-narrow-by-opportunity.yaml", `interfaces:
  - gui
name: 一覧はオポチュニティで絞り込みできる
purpose: 取り組んでいるオポチュニティの分だけを読めるようにする。
behaviors:
  - 絞り込み状態をURLで共有できる
`)
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-12
	// A file below the directory is not read.
	writeDesignRule(t, dir, "gui/nested.yaml", "interfaces: [gui]\nname: 深すぎる\n")

	rules, err := ParseAllDesignRules(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []*domain.DesignRule{
		// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-10
		// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-11
		{
			Key: "lists-narrow-by-opportunity", Interfaces: []string{"gui"},
			Name:      "一覧はオポチュニティで絞り込みできる",
			Purpose:   "取り組んでいるオポチュニティの分だけを読めるようにする。",
			Behaviors: []string{"絞り込み状態をURLで共有できる"},
		},
		// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-10
		{Key: "newest-first", Interfaces: []string{"gui", "mcp"}, Name: "新しい順に並ぶ"},
	}
	if !reflect.DeepEqual(rules, want) {
		t.Errorf("rules = %+v, want %+v", rules, want)
	}
}

func TestParseAllDesignRulesReadsNothingFromAnUnsetDirectory(t *testing.T) {
	// An unset directory must not read the working directory in its place.
	rules, err := ParseAllDesignRules("")
	if err != nil || len(rules) != 0 {
		t.Errorf("rules = %v, err = %v, want none", rules, err)
	}
}

func TestParseDesignRuleRefusesAKeyThatLeavesTheDirectory(t *testing.T) {
	dir := t.TempDir()
	writeDesignRule(t, dir, "no-color-alone.yaml", "name: 色だけに頼らない\n")
	for _, key := range []string{"..", "../no-color-alone", "gui/no-color-alone"} {
		if _, err := ParseDesignRule(filepath.Join(dir, "design-rules"), key); err == nil || errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: err = %v, want the key refused", key, err)
		}
	}
}
