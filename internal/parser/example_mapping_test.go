package parser

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/boykush/livt/internal/domain"
)

func TestParseExampleMappingReadsRuleIssues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 記録されたルール\n" +
		"    issues:\n" +
		"      - https://github.com/boykush/livt/issues/25\n" +
		"      - https://github.com/boykush/other/issues/7\n" +
		"  - id: R-02\n" +
		"    name: 素のルール\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	recorded := em.Rules[0]
	if len(recorded.Issues) != 2 || recorded.Issues[0] != "https://github.com/boykush/livt/issues/25" {
		t.Fatalf("got issues %v, want the two recorded URLs", recorded.Issues)
	}

	bare := em.Rules[1]
	if len(bare.Issues) != 0 {
		t.Fatalf("bare rule should default to unlinked, got issues=%v", bare.Issues)
	}
}

// livt:automates livt://mapping/derive-automation-status/rule/R-05/example/EX-08
// The flag is no longer a rule field, so the line says nothing about whether
// the rule is automated: a mapping still carrying it parses, and the rule
// reads as one written without it until a test cites it.
func TestParseExampleMappingIgnoresAutomated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 旧来のフラグを付けたままのルール\n" +
		"    automated: true\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	if em.Rules[0].Automated() {
		t.Error("automation is collected from the tests, not read from the mapping")
	}
}

// livt:automates livt://mapping/trace-test-to-rule/rule/R-05/example/EX-04
// Retirement is a field on the item, so a structural edit of the YAML cannot
// lose it the way it would lose a commented-out block — and the retired body
// stays readable (EX-03).
func TestParseExampleMappingReadsRetired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 現役のルール\n" +
		"    examples:\n" +
		"      - id: EX-01\n" +
		"        name: 現役の実例\n" +
		"      - id: EX-02\n" +
		"        name: 退役した実例\n" +
		"        retired: true\n" +
		"  - id: R-02\n" +
		"    name: 退役したルール\n" +
		"    status: retired\n" +
		"questions:\n" +
		"  - id: Q-01\n" +
		"    text: 現役の疑問\n" +
		"  - id: Q-02\n" +
		"    text: 退役した疑問\n" +
		"    retired: true\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	if !em.Rules[0].Status.Active() || em.Rules[0].Examples[0].Retired || em.Questions[0].Retired {
		t.Error("items without the field should default to live")
	}
	if em.Rules[1].Status != domain.RuleRetired || em.Rules[1].Name != "退役したルール" {
		t.Errorf("rule = %+v, want R-02 retired with its text kept", em.Rules[1])
	}
	if !em.Rules[0].Examples[1].Retired {
		t.Errorf("example = %+v, want EX-02 retired", em.Rules[0].Examples[1])
	}
	if !em.Questions[1].Retired || em.Questions[1].Text != "退役した疑問" {
		t.Errorf("question = %+v, want Q-02 retired with its text kept", em.Questions[1])
	}
}

// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-01
// The one axis carries all four, and a rule written without it is accepted,
// as every rule was before the field existed (EX-01, EX-02).
func TestParseExampleMappingReadsStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 仮ルール\n" +
		"    status: proposed\n" +
		"  - id: R-02\n" +
		"    name: 合意されたルール\n" +
		"    status: accepted\n" +
		"  - id: R-03\n" +
		"    name: statusのないルール\n" +
		"  - id: R-04\n" +
		"    name: 却下された提案\n" +
		"    status: rejected\n" +
		"  - id: R-05\n" +
		"    name: 退役したルール\n" +
		"    status: retired\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	if !em.Rules[0].Proposed() {
		t.Errorf("rule = %+v, want R-01 proposed", em.Rules[0])
	}
	for _, r := range em.Rules[1:3] {
		if r.Proposed() {
			t.Errorf("rule = %+v, want %s accepted", r, r.ID)
		}
	}
	for i, want := range map[int]domain.RuleStatus{3: domain.RuleRejected, 4: domain.RuleRetired} {
		if got := em.Rules[i].Status; got != want {
			t.Errorf("rule %s status = %q, want %q", em.Rules[i].ID, got, want)
		}
	}
}

// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-01/example/EX-06
// The old spelling is no longer a rule field, so the line says nothing about
// where the rule stands — status is the whole of that, and a rule still
// carrying retired reads as one written without a status.
func TestParseExampleMappingIgnoresRuleRetired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 旧来の綴りで閉じたルール\n" +
		"    retired: true\n" +
		"  - id: R-02\n" +
		"    name: 旧来の綴りで閉じた提案\n" +
		"    status: proposed\n" +
		"    retired: true\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	if got := em.Rules[0].Status; got != domain.RuleAccepted {
		t.Errorf("rule R-01 status = %q, want %q", got, domain.RuleAccepted)
	}
	if got := em.Rules[1].Status; got != domain.RuleProposed {
		t.Errorf("rule R-02 status = %q, want %q", got, domain.RuleProposed)
	}
}

// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-01/example/EX-03
// A status livt does not know fails the parse. Read as accepted, a mistyped
// "proposed" would put an unagreed rule on the board as agreed.
func TestParseExampleMappingRejectsAnUnknownStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 打ち間違えたルール\n" +
		"    status: propsed\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := ParseExampleMapping(path)
	if err == nil {
		t.Fatal("expected an unknown status to fail the parse")
	}
	if want := `rule "R-01": unknown status "propsed" (supported: proposed, accepted, rejected, retired)`; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestParseExampleMappingReadsReferencedTerms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules: []\nubiquitous:\n  - story-map\n  - story\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(em.Ubiquitous) != 2 || em.Ubiquitous[0] != "story-map" || em.Ubiquitous[1] != "story" {
		t.Fatalf("got ubiquitous %v, want [story-map story]", em.Ubiquitous)
	}
}

// livt:automates livt://mapping/trace-test-to-rule/rule/R-09/example/EX-01
// livt:automates livt://mapping/trace-test-to-rule/rule/R-09/example/EX-03
// A retired rule, example, or question names what replaced it, as a list
// so an item that split into two can name both successors.
func TestParseExampleMappingReadsSupersededBy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 分割されて退役したルール\n" +
		"    retired: true\n" +
		"    superseded_by:\n" +
		"      - livt://mapping/story/rule/R-02\n" +
		"      - livt://mapping/other-story/rule/R-07\n" +
		"  - id: R-02\n" +
		"    name: 現役のルール\n" +
		"    examples:\n" +
		"      - id: EX-01\n" +
		"        name: 差し替えられた実例\n" +
		"        retired: true\n" +
		"        superseded_by:\n" +
		"          - livt://mapping/story/rule/R-02/example/EX-02\n" +
		"      - id: EX-02\n" +
		"        name: 現役の実例\n" +
		"questions:\n" +
		"  - id: Q-01\n" +
		"    text: ルール化されて閉じた疑問\n" +
		"    retired: true\n" +
		"    superseded_by:\n" +
		"      - livt://mapping/story/rule/R-02\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	split := em.Rules[0].SupersededBy
	if len(split) != 2 || split[0] != "livt://mapping/story/rule/R-02" || split[1] != "livt://mapping/other-story/rule/R-07" {
		t.Errorf("rule superseded_by = %v, want both successors, the second in another mapping", split)
	}
	if got := em.Rules[1].Examples[0].SupersededBy; len(got) != 1 || got[0] != "livt://mapping/story/rule/R-02/example/EX-02" {
		t.Errorf("example superseded_by = %v, want the example that replaced it", got)
	}
	if got := em.Questions[0].SupersededBy; len(got) != 1 || got[0] != "livt://mapping/story/rule/R-02" {
		t.Errorf("question superseded_by = %v, want the rule that settled it", got)
	}
	if len(em.Rules[1].SupersededBy) != 0 || len(em.Rules[1].Examples[1].SupersededBy) != 0 {
		t.Error("items without the field should carry no successor")
	}
}

// livt:automates livt://mapping/name-example-mapping-itself/rule/R-01
// A file without a name reads as nameless rather than as its key: falling back
// is for the surfaces, which know whether a story is there to fall back to.
func TestParseExampleMappingReadsItsOwnName(t *testing.T) {
	dir := t.TempDir()
	named := filepath.Join(dir, "fix-login.yaml")
	unnamed := filepath.Join(dir, "checkout.yaml")
	for path, data := range map[string]string{
		named:   "name: 全角スペースでログインできない\nrules: []\n",
		unnamed: "rules: []\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for path, want := range map[string]string{named: "全角スペースでログインできない", unnamed: ""} {
		em, err := ParseExampleMapping(path)
		if err != nil {
			t.Fatal(err)
		}
		if em.Name != want {
			t.Errorf("%s: name = %q, want %q", filepath.Base(path), em.Name, want)
		}
	}
}

// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-01/example/EX-01
// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-01/example/EX-02
// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-01/example/EX-03
// A rule names the people whose agreement it needs as forge mentions, and the
// parser carries them as written whatever the rule's status: nobody here knows
// whether @ghost exists, and it is not the parser's to find out.
func TestParseExampleMappingReadsDecisionMakers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 仮ルール\n" +
		"    status: proposed\n" +
		"    decision_makers: [\"@alice\", \"@acme/design\"]\n" +
		"  - id: R-02\n" +
		"    name: 合意されたルール\n" +
		"    decision_makers:\n" +
		"      - \"@ghost\"\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := em.Rules[0].DecisionMakers, []string{"@alice", "@acme/design"}; !slices.Equal(got, want) {
		t.Errorf("provisional rule decision makers = %v, want %v as written", got, want)
	}
	if got, want := em.Rules[1].DecisionMakers, []string{"@ghost"}; !slices.Equal(got, want) {
		t.Errorf("accepted rule decision makers = %v, want %v carried unchecked", got, want)
	}
}

// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-02
// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-02/example/EX-01
// livt:automates livt://mapping/name-decision-makers-per-rule/rule/R-02/example/EX-02
// The field is optional. A mapping written before it existed reads as it
// always has, and a provisional rule may go without it.
func TestParseExampleMappingReadsRulesWithoutDecisionMakers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: 合意されたルール\n" +
		"  - id: R-02\n" +
		"    name: 仮ルール\n" +
		"    status: proposed\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range em.Rules {
		if len(r.DecisionMakers) != 0 {
			t.Errorf("rule %s decision makers = %v, want none", r.ID, r.DecisionMakers)
		}
	}
	if em.Rules[0].Proposed() || !em.Rules[1].Proposed() {
		t.Errorf("rules = %+v, want R-01 accepted and R-02 proposed as before", em.Rules)
	}
}

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-01/example/EX-01
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-01/example/EX-03
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-01/example/EX-04
func TestParseExampleMappingReadsTheDomainRulesARuleNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	data := []byte("rules:\n" +
		"  - id: R-01\n" +
		"    name: オポチュニティのページに、残りのルールの数を出す\n" +
		"    domain_rules:\n" +
		"      - closed-rule-is-not-unfinished\n" +
		"      - rule-without-status-is-agreed\n" +
		"      - closed-rule-is-not-unfinished\n" +
		"    examples:\n" +
		"      - id: EX-01\n" +
		"        name: 5つのうち1つが退役なら「4件中」と出る\n" +
		"  - id: R-02\n" +
		"    name: 素のルール\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	em, err := ParseExampleMapping(path)
	if err != nil {
		t.Fatal(err)
	}

	named := em.Rules[0]
	if len(named.DomainRules) != 2 || named.DomainRules[0].Key != "closed-rule-is-not-unfinished" || named.DomainRules[1].Key != "rule-without-status-is-agreed" {
		t.Fatalf("domain rules = %+v, want the two keys, each once, in the order written", named.DomainRules)
	}
	// Naming a domain rule takes nothing from the rule itself.
	if named.ID != "R-01" || len(named.Examples) != 1 {
		t.Errorf("rule = %+v, want its own id and example kept", named)
	}
	if bare := em.Rules[1]; len(bare.DomainRules) != 0 {
		t.Errorf("domain rules = %+v, want none on a rule that names none", bare.DomainRules)
	}
}
