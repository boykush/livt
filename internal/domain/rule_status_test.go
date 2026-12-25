package domain

import "testing"

// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-01/example/EX-02
func TestRuleWithoutStatusIsAgreed(t *testing.T) {
	var unwritten RuleStatus

	if got := unwritten.OrDefault(); got != RuleAccepted {
		t.Errorf("a rule with no status written reads as %q, want %q", got, RuleAccepted)
	}
	if (Rule{ID: "R-01"}).Proposed() {
		t.Error("a rule with no status written is not waiting for agreement")
	}
	if got := RuleProposed.OrDefault(); got != RuleProposed {
		t.Errorf("a written status reads as %q, want it kept", got)
	}
}

// livt:automates livt://mapping/propose-rule-before-agreement/rule/R-01/example/EX-04
func TestRejectedAndRetiredRulesAreNotUnfinished(t *testing.T) {
	for status, want := range map[RuleStatus]bool{
		"":           true,
		RuleProposed: true,
		RuleAccepted: true,
		RuleRejected: false,
		RuleRetired:  false,
	} {
		if got := status.Active(); got != want {
			t.Errorf("status %q: active = %v, want %v", status, got, want)
		}
	}

	em := &ExampleMapping{Rules: []Rule{
		{ID: "R-01"},
		{ID: "R-02", Status: RuleRejected},
		{ID: "R-03", Status: RuleRetired},
		{ID: "R-04", Status: RuleProposed},
	}}
	var left []string
	for _, r := range em.Active().Rules {
		left = append(left, r.ID)
	}
	if len(left) != 2 || left[0] != "R-01" || left[1] != "R-04" {
		t.Errorf("rules still asked about = %v, want R-01 and R-04", left)
	}
}

// A status livt does not know yet stays off the boards until it is let on.
func TestUnknownStatusIsNotActive(t *testing.T) {
	if RuleStatus("parked").Active() {
		t.Error("a status nobody let on reads as active")
	}
}
