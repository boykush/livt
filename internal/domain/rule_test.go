package domain

import "testing"

// livt:automates livt://mapping/derive-automation-status/rule/R-03/example/EX-01
// livt:automates livt://mapping/derive-automation-status/rule/R-03/example/EX-02
func TestRuleIsAutomatedWhenATestCitesIt(t *testing.T) {
	cited := Rule{ID: "R-01", Automations: []Automation{{Repo: "acme/shop", File: "cart_test.go", Line: 3}}}
	if !cited.Automated() {
		t.Error("a rule a test cites is automated")
	}
	if (Rule{ID: "R-02"}).Automated() {
		t.Error("a rule no test cites is not automated")
	}
}

// livt:automates livt://mapping/derive-automation-status/rule/R-02/example/EX-04
func TestRuleIsNotAutomatedByItsExamples(t *testing.T) {
	citation := []Automation{{Repo: "acme/shop", File: "cart_test.go", Line: 3}}
	rule := Rule{ID: "R-01", Examples: []Example{{ID: "EX-01", Automations: citation}, {ID: "EX-02", Automations: citation}}}

	if rule.Automated() {
		t.Error("examples answer for themselves: citing every one of them does not automate the rule")
	}
	if !rule.Examples[0].Automated() {
		t.Error("an example a test cites is automated")
	}
}

func TestOnlyAnAgreedRuleIsToAutomate(t *testing.T) {
	cited := []Automation{{Repo: "acme/shop", File: "cart_test.go", Line: 3}}
	tests := map[string]struct {
		rule Rule
		want bool
	}{
		"no status":                {Rule{}, true},
		"agreed":                   {Rule{Status: RuleAccepted}, true},
		"agreed, with a test":      {Rule{Status: RuleAccepted, Automations: cited}, true},
		"provisional":              {Rule{Status: RuleProposed}, false},
		"provisional, with a test": {Rule{Status: RuleProposed, Automations: cited}, false},
		"rejected":                 {Rule{Status: RuleRejected}, false},
		"retired":                  {Rule{Status: RuleRetired}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tt.rule.ToAutomate(); got != tt.want {
				t.Errorf("ToAutomate() = %v, want %v", got, tt.want)
			}
		})
	}
}
