package mcp

import (
	"path/filepath"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-06/example/EX-01
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-06/example/EX-02
func TestReadRuleReturnsTheDomainRulesItNamesWithTheirNames(t *testing.T) {
	s := newTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "discoveries", "example-mappings", "progress.yaml"), `rules:
  - id: R-01
    name: オポチュニティのページに、残りのルールの数を出す
    domain_rules:
      - closed-rule-is-not-unfinished
      - not-reported-yet
  - id: R-02
    name: 何も参照しないルール
`)
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "app.json"), `{
  "repo": "acme/app", "rev": "abc1", "citations": [],
  "domain_rules": [
    {"key": "closed-rule-is-not-unfinished", "name": "却下されたルールと退役したルールは、もう未完了に数えない",
     "terms": ["livt://ubiquitous/bdd/rule"], "file": "internal/domain/rule_status.go", "line": 40}
  ]
}`)

	rule := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("progress", "R-01")).Rule

	if len(rule.DomainRules) != 2 {
		t.Fatalf("domain rules = %+v, want the two the rule names", rule.DomainRules)
	}
	known := rule.DomainRules[0]
	if known.Key != "closed-rule-is-not-unfinished" || len(known.Names) != 1 || known.Names[0] != "却下されたルールと退役したルールは、もう未完了に数えない" {
		t.Errorf("first = %+v, want the key with the name the implementation gives it", known)
	}
	// No report holds this key, so the reference comes back as written.
	if unknown := rule.DomainRules[1]; unknown.Key != "not-reported-yet" || len(unknown.Names) != 0 {
		t.Errorf("second = %+v, want the key with no name", unknown)
	}

	bare := readResource[ruleResult](t, s.reader(uri.KindRule), uri.Rule("progress", "R-02")).Rule
	if len(bare.DomainRules) != 0 {
		t.Errorf("domain rules = %+v, want none on a rule that names none", bare.DomainRules)
	}
}
