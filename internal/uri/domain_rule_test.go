package uri

import "testing"

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-10/example/EX-01
func TestADomainRuleHasNoLivtURI(t *testing.T) {
	const raw = "livt://domain-rule/closed-rule-is-not-unfinished"
	if p, ok := Parse(raw); ok {
		t.Errorf("%s parsed as %+v, want it refused", raw, p)
	}
}
