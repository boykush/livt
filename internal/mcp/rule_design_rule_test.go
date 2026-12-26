package mcp

import (
	"path/filepath"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

// A rule named by a design rule comes back with that design rule's name, and
// with the key and URI to read the design rule itself from.
func TestReadRuleTakesItsNameFromTheDesignRuleItPointsAt(t *testing.T) {
	s := newTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "design-rules", "lists-narrow.yaml"), `interfaces: [gui]
name: 一覧は絞り込みできる
purpose: 読みたい分だけを読めるようにする。
`)
	writeFile(t, filepath.Join(s.cfg.Root, "discoveries", "example-mappings", "tasks.yaml"), `rules:
  - id: R-01
    design_rule: lists-narrow
    examples:
      - id: EX-01
        name: 選んだ分だけが残る
  - id: R-02
    design_rule: not-written-yet
  - id: R-03
    name: ストーリーならではのルール
`)

	named := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("tasks", "R-01")).Rule
	if named.Name != "一覧は絞り込みできる" {
		t.Errorf("name = %q, want the design rule's", named.Name)
	}
	if named.DesignRule == nil || named.DesignRule.Key != "lists-narrow" || !named.DesignRule.Found || named.DesignRule.URI != uri.DesignRule("lists-narrow") {
		t.Errorf("design rule = %+v, want the key, its URI and found", named.DesignRule)
	}
	if len(named.Examples) != 1 {
		t.Errorf("examples = %+v, want the story's own example kept", named.Examples)
	}

	// Nothing holds this key, so the rule reads as it was written.
	unwritten := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("tasks", "R-02")).Rule
	if unwritten.Name != "not-written-yet" || unwritten.DesignRule == nil || unwritten.DesignRule.Found {
		t.Errorf("rule = %+v with %+v, want the key as its name and not found", unwritten.Name, unwritten.DesignRule)
	}

	if own := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("tasks", "R-03")).Rule; own.DesignRule != nil {
		t.Errorf("design rule = %+v, want none on a rule with its own name", own.DesignRule)
	}
}
