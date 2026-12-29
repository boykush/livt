package uri

import "testing"

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-09/example/EX-01
func TestDomainRuleURICarriesItsKeyAlone(t *testing.T) {
	raw := DomainRule("closed-rule-is-not-unfinished")
	if raw != "livt://domain-rule/closed-rule-is-not-unfinished" {
		t.Fatalf("uri = %q", raw)
	}
	p, ok := Parse(raw)
	if !ok || p.Kind != KindDomainRule || p.DomainRuleKey != "closed-rule-is-not-unfinished" {
		t.Fatalf("parsed = %+v, %v", p, ok)
	}
	if p.String() != raw {
		t.Errorf("rebuilt = %q, want %q", p.String(), raw)
	}
	for _, raw := range []string{"livt://domain-rule/", "livt://domain-rule/rule/closed"} {
		if p, ok := Parse(raw); ok {
			t.Errorf("%s parsed as %+v, want it refused", raw, p)
		}
	}
}
