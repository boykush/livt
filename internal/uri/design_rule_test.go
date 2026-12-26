package uri

import "testing"

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-07
func TestDesignRuleURICarriesItsKeyAlone(t *testing.T) {
	raw := DesignRule("no-color-alone")
	if raw != "livt://design-rule/no-color-alone" {
		t.Fatalf("uri = %q", raw)
	}
	p, ok := Parse(raw)
	if !ok || p.Kind != KindDesignRule || p.DesignRuleKey != "no-color-alone" {
		t.Fatalf("parsed = %+v, %v", p, ok)
	}
	if p.String() != raw {
		t.Errorf("rebuilt = %q, want %q", p.String(), raw)
	}
	if got, want := p.Page(), "design-rules.html#no-color-alone"; got != want {
		t.Errorf("page = %q, want %q", got, want)
	}
}

func TestDesignRuleURIHoldsOneSegment(t *testing.T) {
	for _, raw := range []string{
		"livt://design-rule/",
		"livt://design-rule/gui/no-color-alone",
	} {
		if p, ok := Parse(raw); ok {
			t.Errorf("%s parsed as %+v, want it refused", raw, p)
		}
	}
}
