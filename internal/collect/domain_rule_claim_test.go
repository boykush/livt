package collect

import (
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
)

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-02/example/EX-01
// A domain rule has a livt URI, and still no test claims one: the warning names
// the mark to write.
func TestScanLeavesOutAClaimToAutomateADomainRule(t *testing.T) {
	root := repo(t, map[string]string{"price_test.go": "package p\n\n// " + automation.Marker + " livt://domain-rule/price-includes-tax\n"})

	report, warnings := scan(t, root, Options{})

	if len(report.Citations) != 0 || len(report.DomainRules) != 0 {
		t.Errorf("the line was collected: %+v", report)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], codification.Marker+" price-includes-tax") {
		t.Errorf("got warnings %v, want one naming the mark to write", warnings)
	}
}
