package parser

import (
	"os"
	"path/filepath"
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

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11/example/EX-02
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11/example/EX-03
// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-11/example/EX-04
// A rule points at the design rules it rests on by key. It keeps its own name,
// id and examples; each design rule's name is read from where it is written.
func TestRulePointsAtTheDesignRulesItRestsOn(t *testing.T) {
	rules := t.TempDir()
	if err := os.WriteFile(filepath.Join(rules, "lists-narrow.yaml"), []byte("interfaces: [gui]\nname: 一覧は絞り込みできる\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	em, err := ParseExampleMapping(writeMapping(t, "rules:\n  - id: R-01\n    name: タスクは絞り込める\n    design_rules:\n      - lists-narrow\n      - not-written\n      - lists-narrow\n    examples:\n      - id: EX-01\n        name: 選ぶと絞り込まれる\n"))
	if err != nil {
		t.Fatal(err)
	}
	ResolveDesignRules(em, rules)
	r := em.Rules[0]
	if r.Name != "タスクは絞り込める" || r.ID != "R-01" || len(r.Examples) != 1 {
		t.Errorf("the rule lost what is its own: %+v", r)
	}
	// Each key once, in the order written.
	if len(r.DesignRules) != 2 {
		t.Fatalf("design rules = %+v, want two", r.DesignRules)
	}
	if got := r.DesignRules[0]; got.Key != "lists-narrow" || got.Name != "一覧は絞り込みできる" || !got.Found {
		t.Errorf("got %+v, want the design rule's name read from its file", got)
	}
	// A design rule the repository does not hold is no error: it stays marked,
	// as a file that may arrive in the next commit.
	if got := r.DesignRules[1]; got.Key != "not-written" || got.Name != "" || got.Found {
		t.Errorf("got %+v, want the key alone and not found", got)
	}
}
