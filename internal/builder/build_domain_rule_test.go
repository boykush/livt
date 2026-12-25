package builder

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
)

// glossaryWithRules builds the glossary page of a livt repository holding the
// given terms' definitions and one implementation repository's report.
func glossaryWithRules(t *testing.T, terms []string, rules ...codification.Mark) string {
	t.Helper()
	ubiquitousDir := t.TempDir()
	for _, key := range terms {
		writeGlossaryTerm(t, ubiquitousDir, "", key, strings.ToUpper(key))
	}
	b := Builder{UbiquitousDir: ubiquitousDir, AutomationsDir: t.TempDir(), OutDir: t.TempDir()}
	data, err := json.Marshal(collect.Report{
		Repo: "acme/app", Rev: "abc123", Citations: []automation.Citation{}, UbiquitousRules: rules,
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.AutomationsDir, "acme-app.json"), string(data))
	if err := b.buildGlossary(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, "ubiquitous.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-05/example/EX-01
func TestBuildGlossaryListsAUbiquitousRuleThatPointsAtNoTerm(t *testing.T) {
	html := glossaryWithRules(t, nil, codification.Mark{
		Key: "no-color-alone", Name: "色だけに頼らない",
		File: "internal/builder/sticky_test.go", Line: 12, URL: "https://github.com/acme/app/blob/abc123/internal/builder/sticky_test.go#L12",
	})

	for _, want := range []string{
		`id="ubiquitous-rule-no-color-alone"`,
		"色だけに頼らない",
		"no-color-alone",
		`href="https://github.com/acme/app/blob/abc123/internal/builder/sticky_test.go#L12"`,
		"app: sticky_test.go:12",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected the rule's row to hold %q", want)
		}
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-05/example/EX-02
func TestBuildGlossaryNamesAUbiquitousRuleBesideTheTermItPointsAt(t *testing.T) {
	html := glossaryWithRules(t, []string{"retirement", "story-card"}, codification.Mark{
		Key: "closed-is-not-unfinished", Name: "閉じたものは未完了に数えない",
		Terms: []string{"livt://ubiquitous/retirement"}, File: "progress_test.go", Line: 3,
	})

	retirement := rowOf(t, html, `id="retirement"`)
	if !strings.Contains(retirement, `href="#ubiquitous-rule-closed-is-not-unfinished"`) || !strings.Contains(retirement, "閉じたものは未完了に数えない") {
		t.Errorf("expected the term's row to name the rule and link to it, got:\n%s", retirement)
	}
	if other := rowOf(t, html, `id="story-card"`); strings.Contains(other, "ubiquitous-rule-link") {
		t.Errorf("a term no rule points at names one:\n%s", other)
	}
	rule := rowOf(t, html, `id="ubiquitous-rule-closed-is-not-unfinished"`)
	if !strings.Contains(rule, `href="#retirement"`) {
		t.Errorf("expected the rule's row to link back to the term, got:\n%s", rule)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-04/example/EX-01
func TestBuildGlossaryMarksTheLineThatNamesAUbiquitousRule(t *testing.T) {
	html := glossaryWithRules(t, nil,
		codification.Mark{Key: "no-color-alone", File: "internal/board.go", Line: 40},
		codification.Mark{Key: "no-color-alone", Name: "色だけに頼らない", File: "src/Sticky.stories.tsx", Line: 4},
	)

	row := rowOf(t, html, `id="ubiquitous-rule-no-color-alone"`)
	named, pointing := strings.Index(row, "Sticky.stories.tsx:4"), strings.Index(row, "board.go:40")
	if named < 0 || pointing < 0 || named > pointing {
		t.Fatalf("expected both lines, the naming one first, got:\n%s", row)
	}
	if strings.Count(row, "named here") != 1 || strings.Index(row, "named here") > pointing {
		t.Errorf("expected only the naming line to be marked, got:\n%s", row)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-01/example/EX-03
func TestBuildGlossaryShowsNoUbiquitousRulesWithoutAReport(t *testing.T) {
	ubiquitousDir := t.TempDir()
	writeGlossaryTerm(t, ubiquitousDir, "", "story-card", "Story Card")

	html := buildGlossaryHTML(t, ubiquitousDir)

	if strings.Contains(html, `id="ubiquitous-rules"`) {
		t.Error("a livt repository holds no ubiquitous rules of its own, so with no report the page should show none")
	}
}

// How a rule nobody named, or one named two ways, should be treated is still
// an open question; until it is answered the page shows what the lines say.
func TestBuildGlossaryShowsAnUnnamedOrTwiceNamedUbiquitousRuleAsItIs(t *testing.T) {
	html := glossaryWithRules(t, nil,
		codification.Mark{Key: "pointed-at-only", File: "a.go", Line: 1},
		codification.Mark{Key: "named-twice", Name: "色だけに頼らない", File: "a.go", Line: 2},
		codification.Mark{Key: "named-twice", Name: "色だけで見分けさせない", File: "b.go", Line: 3},
	)

	if unnamed := rowOf(t, html, `id="ubiquitous-rule-pointed-at-only"`); !strings.Contains(unnamed, "No line names this rule yet") {
		t.Errorf("expected the unnamed rule to say so, got:\n%s", unnamed)
	}
	twice := rowOf(t, html, `id="ubiquitous-rule-named-twice"`)
	if !strings.Contains(twice, "色だけに頼らない") || !strings.Contains(twice, "色だけで見分けさせない") {
		t.Errorf("expected both names, got:\n%s", twice)
	}
}

// rowOf returns the table row carrying the given id attribute.
func rowOf(t *testing.T, html, id string) string {
	t.Helper()
	start := strings.Index(html, "<tr "+id)
	if start < 0 {
		t.Fatalf("no row with %s", id)
	}
	end := strings.Index(html[start:], "</tr>")
	if end < 0 {
		t.Fatalf("row with %s is not closed", id)
	}
	return html[start : start+end]
}
