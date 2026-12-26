package collect

import (
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/designref"
)

// livt keeps no list of comment syntaxes. A line is a mark when only symbols
// and spaces stand before the marker and after what it carries, so a comment
// that opens and closes on the line reads like any other.
func TestScanReadsAMarkInACommentThatClosesOnItsLine(t *testing.T) {
	rule := "livt://mapping/checkout/rule/R-01"
	root := repo(t, map[string]string{
		"Filter.mdx":     "{/* " + designref.Marker + " " + filterRule + " */}\n",
		"filter.html":    "<!-- " + designref.Marker + " " + filterRule + " -->\n",
		"filter.tmpl":    "{{/* " + designref.Marker + " " + filterRule + " */}}\n",
		"a_test.c":       "/* " + automation.Marker + " " + rule + " */\n",
		"b_test.ml":      "(* " + automation.Marker + " " + rule + " *)\n",
		"domain/price.c": "/* " + codification.Marker + ` price-includes-tax "価格は税込みで持つ"` + term + " */\n",
	})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(report.DesignRuleReferences) != 3 {
		t.Errorf("got %d references, want 3: %+v", len(report.DesignRuleReferences), report.DesignRuleReferences)
	}
	if len(report.Citations) != 2 {
		t.Errorf("got %d citations, want 2: %v", len(report.Citations), uris(report))
	}
	if len(report.DomainRules) != 1 || report.DomainRules[0].Name != "価格は税込みで持つ" {
		t.Errorf("got %+v", report.DomainRules)
	}
}

// What makes a mark is the marker with nothing that reads as text around it.
// A marker a sentence mentions, or one quoted in a string or in backticks, is
// about the mark and is not one, and it is left alone without a warning.
func TestScanLeavesAMarkerInTextOrQuotesAlone(t *testing.T) {
	rule := "livt://mapping/checkout/rule/R-01"
	root := repo(t, map[string]string{
		"README.md": "" +
			"Write `" + automation.Marker + " " + rule + "` above the test.\n" +
			"- `" + designref.Marker + " " + filterRule + "`\n" +
			"マークは " + automation.Marker + " " + rule + "\n",
		"a_test.go": "package p\n\nvar line = \"" + automation.Marker + " " + rule + "\"\n",
	})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 {
		t.Errorf("unexpected warnings: %v", warnings)
	}
	if len(report.Citations) != 0 || len(report.DesignRuleReferences) != 0 {
		t.Errorf("collected %v and %+v", uris(report), report.DesignRuleReferences)
	}
}

// Text after what the marker carries is not a comment closing, so the line is
// reported instead of being read or dropped in silence.
func TestScanWarnsAboutTextAfterAMark(t *testing.T) {
	root := repo(t, map[string]string{
		"a_test.go": "package p\n\n// " + automation.Marker + " livt://mapping/checkout/rule/R-01 and more\n",
	})

	report, warnings := scan(t, root, Options{})

	if len(report.Citations) != 0 || len(warnings) != 1 {
		t.Errorf("got %v, warnings %v", uris(report), warnings)
	}
}
