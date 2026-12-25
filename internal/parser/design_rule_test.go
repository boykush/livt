package parser

import (
	"os"
	"path/filepath"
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
func TestParseAllDesignRulesReadsThemByInterface(t *testing.T) {
	dir := t.TempDir()
	writeDesignRule(t, dir, "gui/no-color-alone.md", "---\nname: 色だけに頼らない\n---\n\n色の見分けがつかなくても読めるようにする\n")
	writeDesignRule(t, dir, "mcp/reading-an-unknown-key-is-not-found.md", "---\nname: 存在しなければ not found を返す\n---\n")
	writeDesignRule(t, dir, "admin-gui/no-color-alone.md", "---\nname: 色だけに頼らない\n---\n")
	// Neither of these is under exactly one interface.
	writeDesignRule(t, dir, "stray.md", "---\nname: インターフェースなし\n---\n")
	writeDesignRule(t, dir, "gui/forms/nested.md", "---\nname: 深すぎる\n---\n")

	rules, err := ParseAllDesignRules(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rules {
		got = append(got, r.Interface+"/"+r.Key)
	}
	want := []string{"admin-gui/no-color-alone", "gui/no-color-alone", "mcp/reading-an-unknown-key-is-not-found"}
	if len(got) != len(want) {
		t.Fatalf("rules = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rules = %v, want %v", got, want)
		}
	}
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-01
	if r := rules[1]; r.Name != "色だけに頼らない" || r.Body != "色の見分けがつかなくても読めるようにする" {
		t.Errorf("gui/no-color-alone = %+v, want its name and the reason beside it", r)
	}

	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-03
	stray, err := DesignRulesWithoutInterface(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(stray) != 1 || stray[0] != "stray.md" {
		t.Errorf("files without an interface = %v, want [stray.md]", stray)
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
	writeDesignRule(t, dir, "gui/no-color-alone.md", "---\nname: 色だけに頼らない\n---\n")
	if _, err := ParseDesignRule(dir, "..", "no-color-alone"); err == nil {
		t.Error("an interface of .. was read")
	}
	if _, err := ParseDesignRule(dir, "gui", "../gui/no-color-alone"); err == nil {
		t.Error("a key holding a path was read")
	}
}

func parseMappingWithRules(t *testing.T, rules string) (*domain.ExampleMapping, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "show-status.yaml")
	if err := os.WriteFile(path, []byte("rules:\n"+rules), 0o644); err != nil {
		t.Fatal(err)
	}
	return ParseExampleMapping(path)
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04
func TestARuleCanPutADesignRuleInItsPlace(t *testing.T) {
	designRules := t.TempDir()
	writeDesignRule(t, designRules, "gui/no-color-alone.md", "---\nname: 違いを色だけに頼って示さない\n---\n")

	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-01
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-02
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-03
	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-04
	em, err := parseMappingWithRules(t, ""+
		"  - id: R-01\n"+
		"    name: ルールごとに自動化の状態を出す\n"+
		"  - id: R-02\n"+
		"    design_rule: gui/no-color-alone\n"+
		"    examples:\n"+
		"      - id: EX-01\n"+
		"        name: テストのチップと自動化Issueのチップは、アイコンと形で見分けられる\n"+
		"  - id: R-03\n"+
		"    design_rule: gui/not-written-yet\n")
	if err != nil {
		t.Fatal(err)
	}
	placed := em.Rules[1]
	if placed.ID != "R-02" || placed.DesignRule == nil || placed.DesignRule.Interface != "gui" || placed.DesignRule.Key != "no-color-alone" {
		t.Fatalf("R-02 = %+v, want it to keep its id and name the design rule", placed)
	}
	if len(placed.Examples) != 1 || placed.Examples[0].ID != "EX-01" {
		t.Errorf("R-02's examples = %+v, want the story's own", placed.Examples)
	}
	if em.Rules[0].DesignRule != nil {
		t.Error("a rule the story wrote itself names a design rule")
	}
	if len(em.Rules[2].Examples) != 0 {
		t.Errorf("R-03's examples = %+v, want none", em.Rules[2].Examples)
	}

	// Until it is looked up, the rule goes by the reference as written.
	if placed.Name != "gui/no-color-alone" || placed.DesignRule.Found {
		t.Errorf("before the lookup R-02 = %q found=%v, want the reference, not found", placed.Name, placed.DesignRule.Found)
	}
	ResolveDesignRules(em, designRules)
	if got := em.Rules[1]; got.Name != "違いを色だけに頼って示さない" || !got.DesignRule.Found {
		t.Errorf("after the lookup R-02 = %q found=%v, want the design rule's name", got.Name, got.DesignRule.Found)
	}
	// One the repository does not hold stays as written.
	if got := em.Rules[2]; got.Name != "gui/not-written-yet" || got.DesignRule.Found {
		t.Errorf("R-03 = %q found=%v, want the reference as written, not found", got.Name, got.DesignRule.Found)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-01
func TestARuleWithADesignRuleWritesNoNameOfItsOwn(t *testing.T) {
	_, err := parseMappingWithRules(t, ""+
		"  - id: R-01\n"+
		"    name: 色だけに頼らない\n"+
		"    design_rule: gui/no-color-alone\n")
	if err == nil {
		t.Fatal("a rule with both a name and a design rule was read")
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-03
func TestARuleNamesADesignRuleWithItsInterface(t *testing.T) {
	for _, ref := range []string{"no-color-alone", "gui/forms/no-color-alone", "gui/"} {
		if _, err := parseMappingWithRules(t, "  - id: R-01\n    design_rule: "+ref+"\n"); err == nil {
			t.Errorf("design_rule %q was read, want it refused", ref)
		}
	}
}

// A draft alternative to placing a design rule as a rule: the mapping lists the
// design rules its story keeps, with no rule ID and no examples of its own.
func TestAMappingCanListTheDesignRulesItKeeps(t *testing.T) {
	designRules := t.TempDir()
	writeDesignRule(t, designRules, "mcp/reading-an-unknown-key-is-not-found.md", "---\nname: 存在しなければ not found を返す\n---\n")
	path := filepath.Join(t.TempDir(), "read-terms.yaml")
	body := "rules:\n  - id: R-01\n    name: 用語を読める\n" +
		"design_rules:\n  - mcp/reading-an-unknown-key-is-not-found\n  - mcp/not-written-yet\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}
	ResolveDesignRules(em, designRules)

	if len(em.Rules) != 1 {
		t.Errorf("rules = %d, want the list to add none", len(em.Rules))
	}
	if len(em.DesignRules) != 2 {
		t.Fatalf("design rules kept = %+v, want two", em.DesignRules)
	}
	if k := em.DesignRules[0]; !k.Found || k.Name != "存在しなければ not found を返す" || k.Interface != "mcp" {
		t.Errorf("first = %+v, want it found, with the design rule's name", k)
	}
	if k := em.DesignRules[1]; k.Found || k.Name != "mcp/not-written-yet" {
		t.Errorf("second = %+v, want it kept as written and not found", k)
	}
	if kept := em.Active().DesignRules; len(kept) != 2 {
		t.Errorf("the live mapping keeps %d, want both", len(kept))
	}

	if err := os.WriteFile(path, []byte("design_rules:\n  - not-found\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseExampleMapping(path); err == nil {
		t.Error("a reference with no interface was read, want it refused")
	}
}
