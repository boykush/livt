package mcp

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-11/example/EX-04
func TestReadingADomainRuleReturnsWhatItsLinesSay(t *testing.T) {
	s := newTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "app.json"), `{
  "repo": "acme/app", "rev": "abc1", "citations": [],
  "domain_rules": [
    {"key": "price-includes-tax", "name": "価格は税込みで持つ", "terms": ["livt://ubiquitous/story"], "file": "price.go", "line": 4},
    {"key": "price-is-never-negative", "name": "価格は負にならない", "terms": ["livt://ubiquitous/undefined"], "file": "price.go", "line": 9}
  ]
}`)

	res, err := s.read(uri.DomainRule("price-includes-tax"), uri.KindDomainRule)
	if err != nil {
		t.Fatal(err)
	}
	var out domainRuleResult
	if err := json.Unmarshal([]byte(res.Contents[0].Text), &out); err != nil {
		t.Fatal(err)
	}
	rule := out.DomainRule
	if rule.Key != "price-includes-tax" || rule.URI != "livt://domain-rule/price-includes-tax" || len(rule.Names) != 1 || rule.Names[0] != "価格は税込みで持つ" {
		t.Errorf("rule = %+v, want its key, uri and name", rule)
	}
	if len(rule.Terms) != 1 || rule.Terms[0] != "livt://ubiquitous/story" {
		t.Errorf("terms = %v, want the term it points at", rule.Terms)
	}
	if len(rule.Places) != 1 || rule.Places[0].File != "price.go" || rule.Places[0].Line != 4 || !rule.Places[0].Named {
		t.Errorf("places = %+v, want the line that names it", rule.Places)
	}

	if listed, _ := callListDomainRules(t, s); listed.DomainRules[0].URI != rule.URI {
		t.Errorf("listed uri = %q, want %q", listed.DomainRules[0].URI, rule.URI)
	}

	if _, err := s.Resolve(uri.Parsed{Kind: uri.KindDomainRule, DomainRuleKey: "not-reported"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a key in no report: %v, want not found", err)
	}
	// It is readable, but a URL to it would lead to no page.
	untermed := uri.Parsed{Kind: uri.KindDomainRule, DomainRuleKey: "price-is-never-negative"}
	if _, err := s.Resolve(untermed); err != nil {
		t.Errorf("a rule with no term defined is not readable: %v", err)
	}
	if err := s.cfg.Verify(untermed); !errors.Is(err, ErrNotFound) {
		t.Errorf("verify = %v, want it to say there is no page", err)
	}
}
