package uri

import "testing"

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-01
func TestDesignRuleURICarriesItsInterface(t *testing.T) {
	raw := DesignRule("gui", "no-color-alone")
	if raw != "livt://design-rule/gui/no-color-alone" {
		t.Fatalf("uri = %q", raw)
	}
	p, ok := Parse(raw)
	if !ok || p.Kind != KindDesignRule || p.Interface != "gui" || p.DesignRuleKey != "no-color-alone" {
		t.Fatalf("parsed = %+v, %v", p, ok)
	}
	if p.String() != raw {
		t.Errorf("rebuilt = %q, want %q", p.String(), raw)
	}
	if got, want := p.Page(), "design-rules.html#gui/no-color-alone"; got != want {
		t.Errorf("page = %q, want %q", got, want)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-03
func TestDesignRuleURINeedsExactlyOneInterface(t *testing.T) {
	for _, raw := range []string{
		"livt://design-rule/no-color-alone",
		"livt://design-rule/gui/forms/no-color-alone",
		"livt://design-rule/gui/",
		"livt://design-rule//no-color-alone",
	} {
		if p, ok := Parse(raw); ok {
			t.Errorf("%s parsed as %+v, want it refused", raw, p)
		}
	}
}
