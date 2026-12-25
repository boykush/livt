package automation

import "testing"

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-08/example/EX-01
func TestAMarkedLineCanClaimADesignRule(t *testing.T) {
	claimed, warning := Read("// " + Marker + " livt://design-rule/gui/filter-keeps-its-state-in-the-url")
	if warning != "" || claimed != "livt://design-rule/gui/filter-keeps-its-state-in-the-url" {
		t.Errorf("claimed = %q, warning = %q, want the design rule's uri", claimed, warning)
	}
	// A design rule is under exactly one interface, so this names nothing.
	if claimed, warning := Read("// " + Marker + " livt://design-rule/filter-keeps-its-state-in-the-url"); claimed != "" || warning == "" {
		t.Errorf("claimed = %q, warning = %q, want a warning and no claim", claimed, warning)
	}
}
