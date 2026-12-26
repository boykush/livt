package lint

import (
	"os"
	"path/filepath"
	"testing"
)

// A live rule pointing at a design rule nobody wrote is reported; one that is
// written, and a retired rule, are not.
func TestDesignRuleRefsReportsOnlyLiveRulesWhoseDesignRuleIsNotWritten(t *testing.T) {
	root := t.TempDir()
	mappings := filepath.Join(root, "mappings")
	designRules := filepath.Join(root, "design-rules")
	for _, dir := range []string{mappings, designRules} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(designRules, "lists-narrow.yaml"), "interfaces: [gui]\nname: Lists narrow\npurpose: Read less.\n")
	write(filepath.Join(mappings, "tasks.yaml"), `rules:
  - id: R-01
    name: 何かのルール
    design_rules:
      - lists-narrow
  - id: R-02
    name: 何かのルール
    design_rules:
      - mistyped
  - id: R-03
    name: 何かのルール
    design_rules:
      - gone
    status: retired
`)

	got, err := DesignRuleRefs(mappings, designRules)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != (UnwrittenDesignRule{Mapping: "tasks.yaml", RuleID: "R-02", Key: "mistyped"}) {
		t.Errorf("unwritten = %+v, want only R-02 of tasks.yaml", got)
	}
}
