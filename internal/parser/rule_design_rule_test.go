package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeMapping(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "checkout.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-03
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-06
// A rule may point at a design rule in place of a name. Its name is then the
// design rule's, read from where it is written; the id and the examples stay
// the mapping's.
func TestRuleTakesItsNameFromTheDesignRuleItPointsAt(t *testing.T) {
	rules := t.TempDir()
	if err := os.WriteFile(filepath.Join(rules, "lists-narrow.yaml"), []byte("interfaces: [gui]\nname: 一覧は絞り込みできる\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	em, err := ParseExampleMapping(writeMapping(t, "rules:\n  - id: R-01\n    design_rule: lists-narrow\n    examples:\n      - id: EX-01\n        name: 選ぶと絞り込まれる\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Until it is looked up, the rule goes by the key as written.
	if r := em.Rules[0]; r.Name != "lists-narrow" || r.DesignRule == nil || r.DesignRule.Found {
		t.Fatalf("before resolving: %+v %+v", r, r.DesignRule)
	}
	ResolveDesignRules(em, rules)
	r := em.Rules[0]
	if r.Name != "一覧は絞り込みできる" || !r.DesignRule.Found || r.ID != "R-01" || len(r.Examples) != 1 {
		t.Errorf("got %+v %+v", r, r.DesignRule)
	}
}

// A design rule the repository does not hold is no error: the rule keeps the
// key as its name and stays marked, as a file that may arrive in the next
// commit.
func TestRuleKeepsTheKeyWhenItsDesignRuleIsNotWritten(t *testing.T) {
	em, err := ParseExampleMapping(writeMapping(t, "rules:\n  - id: R-01\n    design_rule: not-written\n"))
	if err != nil {
		t.Fatal(err)
	}
	ResolveDesignRules(em, t.TempDir())
	if r := em.Rules[0]; r.Name != "not-written" || r.DesignRule.Found {
		t.Errorf("got %+v %+v", r, r.DesignRule)
	}
}

// The name is written once, on the design rule. A rule with both is refused
// rather than one of the two being dropped in silence.
func TestRuleWithBothANameAndADesignRuleIsRefused(t *testing.T) {
	_, err := ParseExampleMapping(writeMapping(t, "rules:\n  - id: R-01\n    name: 一覧は絞り込める\n    design_rule: lists-narrow\n"))
	if err == nil || !strings.Contains(err.Error(), "both name and design_rule") {
		t.Fatalf("got %v", err)
	}
}

// A rule says what it is with a name or a design rule; one with neither is
// refused instead of standing on the board as an empty sticky.
func TestRuleWithNeitherNameNorDesignRuleIsRefused(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "story.yaml")
	if err := os.WriteFile(path, []byte("rules:\n  - id: R-01\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseExampleMapping(path); err == nil || !strings.Contains(err.Error(), "neither name nor design_rule") {
		t.Errorf("err = %v, want the rule refused for having neither", err)
	}
}
