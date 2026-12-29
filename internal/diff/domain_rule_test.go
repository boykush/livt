package diff

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/uri"
)

var taxIncluded = codification.Mark{Key: "price-includes-tax", Name: "Prices include tax", Terms: []string{"livt://ubiquitous/price"}, File: "price.go", Line: 12}

// holding is one scan of a repository whose code marks these domain rules.
func holding(repo, rev string, marks ...codification.Mark) collect.Report {
	r := report(repo, rev)
	for _, m := range marks {
		m.URL = "https://github.com/" + repo + "/blob/" + rev + "/" + m.File
		r.DomainRules = append(r.DomainRules, m)
	}
	return r
}

func TestCompareReadsWhatTheReportsSayOfADomainRule(t *testing.T) {
	renamed, moved := taxIncluded, taxIncluded
	renamed.Name = "Prices include sales tax"
	moved.File, moved.Line = "money.go", 40
	pointer := codification.Mark{Key: taxIncluded.Key, File: "cart.ts", Line: 3}
	term, api := LabelTerms+": price", LabelRepository+": acme/api"

	for name, tc := range map[string]struct {
		base, head []collect.Report
		became     Became
		want       []string
	}{
		// livt:automates livt://mapping/review-diff-between-revisions/rule/R-12/example/EX-01
		"added": {
			[]collect.Report{holding("acme/api", "aaaaaaa")}, []collect.Report{holding("acme/api", "bbbbbbb", taxIncluded)},
			BecameAdded, []string{"+Prices include tax", "+" + term, "+" + api},
		},
		// livt:automates livt://mapping/review-diff-between-revisions/rule/R-12/example/EX-02
		"renamed": {
			[]collect.Report{holding("acme/api", "aaaaaaa", taxIncluded)}, []collect.Report{holding("acme/api", "bbbbbbb", renamed)},
			BecameChanged, []string{"-Prices include tax", "+Prices include sales tax", " " + term, " " + api},
		},
		"held by another repository too": {
			[]collect.Report{holding("acme/api", "aaaaaaa", taxIncluded)},
			[]collect.Report{holding("acme/api", "aaaaaaa", taxIncluded), holding("acme/web", "ccccccc", pointer)},
			BecameChanged, []string{" Prices include tax", " " + term, " " + api, "+" + LabelRepository + ": acme/web"},
		},
		// livt:automates livt://mapping/review-diff-between-revisions/rule/R-12/example/EX-03
		"gone": {
			[]collect.Report{holding("acme/api", "aaaaaaa", taxIncluded)}, []collect.Report{holding("acme/api", "bbbbbbb")},
			BecameWithdrawn, []string{"-Prices include tax"},
		},
		// livt:automates livt://mapping/review-diff-between-revisions/rule/R-12/example/EX-04
		"only moved": {
			[]collect.Report{holding("acme/api", "aaaaaaa", taxIncluded)}, []collect.Report{holding("acme/api", "bbbbbbb", moved, moved)},
			"", nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			changes := Compare(scanned(t, "checkout", oneRule, tc.base...), scanned(t, "checkout", oneRule, tc.head...))
			if tc.want == nil {
				if len(changes) != 0 {
					t.Errorf("got %v, want nothing", uris(changes))
				}
				return
			}
			change := only(t, changes)
			if change.URI != uri.DomainRule(taxIncluded.Key) || change.Became != tc.became {
				t.Errorf("got %s %s", change.URI, change.Became)
			}
			if got := lineTexts(change.Lines); !equal(got, tc.want) {
				t.Errorf("lines = %v, want %v", got, tc.want)
			}
		})
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-12/example/EX-05
// The report is rewritten from its first lines by every scan, so its first changed
// line says nothing of the rule.
func TestComputePlacesADomainRuleOnItsNameInTheReport(t *testing.T) {
	root := committedRepo(t)
	path := filepath.Join(root, relDirs.Automations, "acme", "api.json")
	collected := func(r collect.Report) string {
		t.Helper()
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		write(t, path, string(data))
		git(t, root, "add", ".")
		git(t, root, "commit", "-m", "collect")
		return string(data)
	}
	renamed := taxIncluded
	renamed.Name = "Prices include sales tax"
	collected(holding("acme/api", "aaaaaaa", taxIncluded))
	after := collected(holding("acme/api", "bbbbbbb", renamed))

	result, err := Range{Base: "HEAD~1", Head: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	change := only(t, result.Changes)
	if change.Path != "automations/acme/api.json" || !strings.Contains(strings.Split(after, "\n")[change.Line-1], renamed.Name) {
		t.Errorf("placed at %s:%d", change.Path, change.Line)
	}
}
