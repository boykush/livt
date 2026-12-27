package codification_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/domain"
)

// reports writes each repository's report where the livt repository keeps
// them, and loads the index a site or an MCP server would read.
func reports(t *testing.T, rs ...collect.Report) *codification.Index {
	t.Helper()
	dir := t.TempDir()
	for _, r := range rs {
		path := filepath.Join(dir, r.Repo+".json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := collect.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return loaded.Codification()
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-04/example/EX-02
func TestIndexJoinsAKeyAcrossRepositoriesIntoOneRule(t *testing.T) {
	idx := reports(t,
		collect.Report{Repo: "acme/design", DomainRules: []codification.Mark{
			{Key: "price-includes-tax", Name: "価格は税込みで持つ", File: "domain/price.ts", Line: 4},
		}},
		collect.Report{Repo: "acme/app", DomainRules: []codification.Mark{
			{Key: "price-includes-tax", File: "internal/cart.go", Line: 12},
		}},
	)

	rules := idx.Rules()
	if len(rules) != 1 {
		t.Fatalf("got %d rules, want the one key joined: %+v", len(rules), rules)
	}
	got := rules[0]
	if !slices.Equal(got.Names, []string{"価格は税込みで持つ"}) {
		t.Errorf("got names %v", got.Names)
	}
	if len(got.Places) != 2 {
		t.Fatalf("got places %+v", got.Places)
	}
	// acme/app sorts first, and still the naming line leads: it is where the
	// rule is read.
	if first := got.Places[0]; !first.Named || first.Repo != "acme/design" {
		t.Errorf("want the naming line first, got %+v", first)
	}
	if second := got.Places[1]; second.Named || second.Repo != "acme/app" || second.Line != 12 {
		t.Errorf("got %+v", second)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-06/example/EX-01
func TestIndexGathersDomainRulesFromEveryReport(t *testing.T) {
	idx := reports(t,
		collect.Report{Repo: "acme/app", DomainRules: []codification.Mark{
			{Key: "price-includes-tax", Name: "価格は税込みで持つ", File: "a_test.go", Line: 1},
		}},
		collect.Report{Repo: "acme/api", DomainRules: []codification.Mark{
			{Key: "closed-is-not-unfinished", Name: "閉じたものは未完了に数えない", File: "b_test.go", Line: 2},
		}},
		collect.Report{Repo: "acme/docs"},
	)

	var keys []string
	for _, r := range idx.Rules() {
		keys = append(keys, r.Key)
	}
	if !slices.Equal(keys, []string{"closed-is-not-unfinished", "price-includes-tax"}) {
		t.Errorf("got %v, want every repository's rules in key order", keys)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-08/example/EX-03
func TestIndexAnswersATermWithTheRulesThatPointAtIt(t *testing.T) {
	idx := reports(t, collect.Report{Repo: "acme/app", DomainRules: []codification.Mark{
		{Key: "closed-is-not-unfinished", Name: "閉じたものは未完了に数えない", Terms: []string{"livt://ubiquitous/retirement"}, File: "a_test.go", Line: 1},
		{Key: "price-includes-tax", Name: "価格は税込みで持つ", File: "a_test.go", Line: 5},
	}})

	got := idx.For("livt://ubiquitous/retirement")
	if len(got) != 1 || got[0].Key != "closed-is-not-unfinished" {
		t.Errorf("got %+v", got)
	}
	if other := idx.For("livt://ubiquitous/story-card"); len(other) != 0 {
		t.Errorf("a term no rule points at answered %+v", other)
	}
}

// What to do about a key nobody named, or one named two ways, is still an open
// question; until it is answered the index keeps what the lines say and
// settles nothing.
func TestIndexKeepsAnUnnamedOrTwiceNamedKeyAsItIs(t *testing.T) {
	idx := reports(t,
		collect.Report{Repo: "acme/app", DomainRules: []codification.Mark{
			{Key: "pointed-at-only", File: "a.go", Line: 1},
			{Key: "named-twice", Name: "価格は税込みで持つ", File: "a.go", Line: 2},
		}},
		collect.Report{Repo: "acme/web", DomainRules: []codification.Mark{
			{Key: "named-twice", Name: "価格は税を含めて持つ", File: "b.ts", Line: 3},
		}},
	)

	rules := idx.Rules()
	if len(rules) != 2 {
		t.Fatalf("got %+v", rules)
	}
	if twice := rules[0]; twice.Key != "named-twice" || !slices.Equal(twice.Names, []string{"価格は税込みで持つ", "価格は税を含めて持つ"}) {
		t.Errorf("got %+v", twice)
	}
	if unnamed := rules[1]; unnamed.Key != "pointed-at-only" || len(unnamed.Names) != 0 {
		t.Errorf("got %+v", unnamed)
	}
}

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-01/example/EX-02
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-04/example/EX-01
func TestAttachNamesTheDomainRulesAMappingsRulesPointAt(t *testing.T) {
	index := reports(t, collect.Report{Repo: "acme/app", Rev: "abc1", DomainRules: []codification.Mark{
		{Key: "closed-rule-is-not-unfinished", Name: "却下されたルールと退役したルールは、もう未完了に数えない", File: "rule_status.go", Line: 40},
	}})
	em := &domain.ExampleMapping{Rules: []domain.Rule{{ID: "R-01", DomainRules: []domain.DomainRuleRef{
		{Key: "closed-rule-is-not-unfinished"},
		{Key: "written-before-the-code"},
	}}}}

	index.Attach(em)

	refs := em.Rules[0].DomainRules
	// The mapping wrote the key alone; the name comes from the implementation.
	if !slices.Equal(refs[0].Names, []string{"却下されたルールと退役したルールは、もう未完了に数えない"}) {
		t.Errorf("names = %v, want the name the report holds", refs[0].Names)
	}
	if refs[1].Key != "written-before-the-code" || len(refs[1].Names) != 0 {
		t.Errorf("ref = %+v, want the unknown key kept, with no name", refs[1])
	}
}
