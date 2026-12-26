package mcp

import (
	"path/filepath"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

// A rule that points at design rules comes back with its own name, and with
// each design rule's key, name and URI to read the design rule itself from.
func TestReadRuleNamesTheDesignRulesItPointsAt(t *testing.T) {
	s := newTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "design-rules", "lists-narrow.yaml"), `interfaces: [gui]
name: 一覧は絞り込みできる
purpose: 読みたい分だけを読めるようにする。
`)
	writeFile(t, filepath.Join(s.cfg.Root, "discoveries", "example-mappings", "tasks.yaml"), `rules:
  - id: R-01
    name: タスクは絞り込める
    design_rules:
      - lists-narrow
      - not-written-yet
    examples:
      - id: EX-01
        name: 選んだ分だけが残る
  - id: R-02
    name: ストーリーならではのルール
`)

	rule := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("tasks", "R-01")).Rule
	if rule.Name != "タスクは絞り込める" || len(rule.Examples) != 1 {
		t.Errorf("rule = %+v, want its own name and example kept", rule)
	}
	if len(rule.DesignRules) != 2 {
		t.Fatalf("design rules = %+v, want two", rule.DesignRules)
	}
	if got := rule.DesignRules[0]; got.Key != "lists-narrow" || got.Name != "一覧は絞り込みできる" || !got.Found || got.URI != uri.DesignRule("lists-narrow") {
		t.Errorf("design rule = %+v, want the key, its name, its URI and found", got)
	}
	// Nothing holds this key, so it reads as it was written.
	if got := rule.DesignRules[1]; got.Key != "not-written-yet" || got.Name != "" || got.Found {
		t.Errorf("design rule = %+v, want the key alone and not found", got)
	}

	if own := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("tasks", "R-02")).Rule; own.DesignRules != nil {
		t.Errorf("design rules = %+v, want none on a rule that points at none", own.DesignRules)
	}
}
