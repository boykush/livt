package collect

import (
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/designref"
)

// The marker is spelled through the constant, so a fixture is not read as a
// reference of livt's own when livt scans itself.
const filterRule = "livt://design-rule/gui/lists-narrow-by-opportunity"

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09/example/EX-01
// A reference stands wherever suits the rule: a story of a component
// catalogue, a component, a test. The walk reads the line and never the code
// around it, so all three read the same.
func TestScanReadsAReferenceToADesignRuleFromAnyPlace(t *testing.T) {
	root := repo(t, map[string]string{
		"Filter.stories.js": "// " + designref.Marker + " " + filterRule + "\nexport default {}\n",
		"Filter.tsx":        "export function Filter() {}\n// " + designref.Marker + " " + filterRule + "\n",
		"filter_test.go":    "package p\n\n// " + designref.Marker + " " + filterRule + "\n",
	})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(report.DesignRuleReferences) != 3 {
		t.Fatalf("got %d references, want 3: %+v", len(report.DesignRuleReferences), report.DesignRuleReferences)
	}
	for _, ref := range report.DesignRuleReferences {
		if ref.URI != filterRule || ref.Line == 0 || ref.File == "" {
			t.Errorf("got %+v", ref)
		}
	}
	// A reference is no claim of automation.
	if len(report.Citations) != 0 {
		t.Errorf("a reference was read as a citation: %+v", report.Citations)
	}
}

// The mark takes a design rule and nothing else: it was made narrow so that
// it does not become a general way to mention anything.
func TestScanWarnsAboutAReferenceThatIsNotToADesignRule(t *testing.T) {
	root := repo(t, map[string]string{
		"a_test.go": "package p\n\n// " + designref.Marker + " livt://story/some-story\n",
		"b_test.go": "package p\n\n// " + designref.Marker + "\n",
		// A template shows the shape and points at nothing.
		"README.md": "    // " + designref.Marker + " livt://design-rule/{interface}/{design_rule_key}\n",
	})

	report, warnings := scan(t, root, Options{})

	if len(report.DesignRuleReferences) != 0 {
		t.Errorf("got references %+v, want none", report.DesignRuleReferences)
	}
	if len(warnings) != 2 {
		t.Fatalf("got warnings %v, want one for each unreadable line", warnings)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09/example/EX-04
// A design rule is pointed at, not automated, so a claim on one is left out
// and the warning names the mark to write.
func TestScanLeavesOutAClaimToAutomateADesignRule(t *testing.T) {
	root := repo(t, map[string]string{"filter_test.go": "package p\n\n// " + automation.Marker + " " + filterRule + "\n"})

	report, warnings := scan(t, root, Options{})

	if len(report.Citations) != 0 || len(report.DesignRuleReferences) != 0 {
		t.Errorf("the line was collected: %+v", report)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], designref.Marker) {
		t.Errorf("got warnings %v, want one naming %s", warnings, designref.Marker)
	}
}
