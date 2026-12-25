package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
)

// livt:automates livt://mapping/collect-automations/rule/R-07/example/EX-05
func TestReportChangedAnswersTrueWhenTheRangeCannotBeRead(t *testing.T) {
	var out, warn bytes.Buffer
	// Not a git repository, which is the shape a new branch or a force-push
	// also arrives in: the range is unreadable rather than empty.
	reportChanged(&out, &warn, t.TempDir(), "0000000000000000000000000000000000000000", "HEAD")

	if out.String() != "true\n" {
		t.Errorf("stdout was %q, want %q: an unreadable range must not read as no change", out.String(), "true\n")
	}
	if !strings.Contains(warn.String(), "warning:") {
		t.Errorf("the run answered true without saying why on stderr: %q", warn.String())
	}
}

// The collect action stops when this command fails, so failing on a domain rule
// the report holds would drop the rule with everything beside it.
func TestAutomationsFailsOnlyWhenTheReportLacksALine(t *testing.T) {
	// The markers are spelled through their constants so that livt does not read
	// these fixtures as claims of its own when it scans itself.
	noTerm := "// " + codification.Marker + ` price-includes-tax "価格は税込みで持つ"` + "\n"
	twoTerms := "// " + codification.Marker + ` price-is-fixed "価格は変わらない" livt://ubiquitous/price livt://ubiquitous/order` + "\n"
	unreadable := "// " + automation.Marker + " R-01\n"

	for name, tc := range map[string]struct {
		source   string
		warnings int
		failure  string
	}{
		"a rule collected without a term":      {noTerm, 1, ""},
		"a rule collected with the first term": {twoTerms, 1, ""},
		"a citation that cannot be read":       {noTerm + unreadable, 2, "1 marked line(s) could not be read"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeTo(t, filepath.Join(root, "price.go"), tc.source)
			_, warnings, err := collect.Scan(root, collect.Options{})
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			err = reportWarnings(&out, warnings)
			if got := strings.Count(out.String(), "warning: price.go:"); got != tc.warnings {
				t.Errorf("printed %d warning(s), want %d: %q", got, tc.warnings, out.String())
			}
			if tc.failure == "" && err != nil {
				t.Errorf("failed over a line the report holds: %v", err)
			}
			if tc.failure != "" && (err == nil || !strings.Contains(err.Error(), tc.failure)) {
				t.Errorf("error = %v, want %q", err, tc.failure)
			}
		})
	}
}
