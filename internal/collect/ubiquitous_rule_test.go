package collect

import (
	"slices"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
)

// The marker is spelled through the constant, as the citation fixtures spell
// theirs, so a fixture is not read as a rule of livt's own when livt scans
// itself.
func ruleLine(rest string) string {
	return "// " + codification.Marker + " " + rest + "\n"
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-01/example/EX-01
func TestScanReadsAUbiquitousRuleFromOneLine(t *testing.T) {
	root := repo(t, map[string]string{"sticky_test.go": "package p\n\n" + ruleLine(`no-color-alone "色だけに頼らない"`)})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(report.UbiquitousRules) != 1 {
		t.Fatalf("got %d rules, want 1: %+v", len(report.UbiquitousRules), report.UbiquitousRules)
	}
	got := report.UbiquitousRules[0]
	if got.Key != "no-color-alone" || got.Name != "色だけに頼らない" || got.File != "sticky_test.go" || got.Line != 3 {
		t.Errorf("got %+v", got)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-01/example/EX-02
func TestScanReadsAUbiquitousRuleInAStorybookFile(t *testing.T) {
	root := repo(t, map[string]string{"src/Sticky.stories.tsx": "" +
		"/**\n * " + codification.Marker + ` no-color-alone "色だけに頼らない"` + "\n */\n" +
		"export const Proposed = {};\n"})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.UbiquitousRules) != 1 {
		t.Fatalf("got %+v, warnings %v", report.UbiquitousRules, warnings)
	}
	if got := report.UbiquitousRules[0]; got.File != "src/Sticky.stories.tsx" || got.Line != 2 {
		t.Errorf("got %+v", got)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-02/example/EX-01
func TestScanKeepsTheTwoMarkersApart(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		"// " + automation.Marker + " livt://mapping/checkout/rule/R-01\n" +
		ruleLine(`no-color-alone "色だけに頼らない"`) +
		ruleLine(`no-color-alone livt://mapping/checkout/rule/R-01`)})

	report, warnings := scan(t, root, Options{})

	if got := uris(report); !slices.Equal(got, []string{"livt://mapping/checkout/rule/R-01"}) {
		t.Errorf("citations: got %v", got)
	}
	if len(report.UbiquitousRules) != 1 {
		t.Errorf("rules: got %+v, want the one that points at no mapping rule", report.UbiquitousRules)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "a_test.go:3") || !strings.Contains(warnings[0], automation.Marker) {
		t.Errorf("want one warning sending the third line to %s, got %v", automation.Marker, warnings)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-03/example/EX-01
func TestScanTakesAKeyOfWords(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		ruleLine(`no-color-alone "色だけに頼らない"`) +
		ruleLine(`色だけに頼らない`) +
		ruleLine(`No_Color "色だけに頼らない"`)})

	report, warnings := scan(t, root, Options{})

	if len(report.UbiquitousRules) != 1 || report.UbiquitousRules[0].Key != "no-color-alone" {
		t.Errorf("got %+v", report.UbiquitousRules)
	}
	if len(warnings) != 2 {
		t.Errorf("want a warning for each line whose key is not words joined by hyphens, got %v", warnings)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-03/example/EX-02
func TestScanKeepsTheKeyWhenTheNameChanges(t *testing.T) {
	before, _ := scan(t, repo(t, map[string]string{"a_test.go": ruleLine(`no-color-alone "色だけに頼らない"`)}), Options{})
	after, _ := scan(t, repo(t, map[string]string{"a_test.go": ruleLine(`no-color-alone "色だけで見分けさせない"`)}), Options{})

	if before.UbiquitousRules[0].Key != after.UbiquitousRules[0].Key {
		t.Errorf("key moved with the name: %q then %q", before.UbiquitousRules[0].Key, after.UbiquitousRules[0].Key)
	}
	if after.UbiquitousRules[0].Name != "色だけで見分けさせない" {
		t.Errorf("got name %q", after.UbiquitousRules[0].Name)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-04/example/EX-01
func TestScanReadsALineThatOnlyPointsAtTheRule(t *testing.T) {
	root := repo(t, map[string]string{
		"src/Sticky.stories.tsx": ruleLine(`no-color-alone "色だけに頼らない"`),
		"internal/board.go":      ruleLine(`no-color-alone`),
	})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.UbiquitousRules) != 2 {
		t.Fatalf("got %+v, warnings %v", report.UbiquitousRules, warnings)
	}
	names := map[string]string{}
	for _, r := range report.UbiquitousRules {
		if r.Key != "no-color-alone" {
			t.Errorf("got key %q", r.Key)
		}
		names[r.File] = r.Name
	}
	if names["src/Sticky.stories.tsx"] != "色だけに頼らない" || names["internal/board.go"] != "" {
		t.Errorf("want the name on the naming line alone, got %v", names)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-05/example/EX-01
func TestScanReadsAUbiquitousRuleThatPointsAtNoTerm(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": ruleLine(`no-color-alone "色だけに頼らない"`)})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.UbiquitousRules) != 1 {
		t.Fatalf("got %+v, warnings %v", report.UbiquitousRules, warnings)
	}
	if terms := report.UbiquitousRules[0].Terms; len(terms) != 0 {
		t.Errorf("got terms %v", terms)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-05/example/EX-02
func TestScanReadsTheTermsAUbiquitousRulePointsAt(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		ruleLine(`closed-is-not-unfinished "閉じたものは未完了に数えない" livt://ubiquitous/retirement livt://ubiquitous/bdd/discovery`) +
		ruleLine(`closed-is-not-unfinished livt://ubiquitous/retirement`)})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.UbiquitousRules) != 2 {
		t.Fatalf("got %+v, warnings %v", report.UbiquitousRules, warnings)
	}
	if got := report.UbiquitousRules[0].Terms; !slices.Equal(got, []string{"livt://ubiquitous/retirement", "livt://ubiquitous/bdd/discovery"}) {
		t.Errorf("naming line: got terms %v", got)
	}
	if got := report.UbiquitousRules[1]; got.Name != "" || !slices.Equal(got.Terms, []string{"livt://ubiquitous/retirement"}) {
		t.Errorf("pointing line: got %+v", got)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-06/example/EX-01
func TestScanPutsUbiquitousRulesInTheRepositorysReport(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": ruleLine(`no-color-alone "色だけに頼らない"`)})

	report, _ := scan(t, root, Options{
		Repo: "acme/shop", Rev: "abc123", Base: "https://github.com/acme/shop",
		URLTemplate: "{base}/blob/{rev}/{path}#L{line}",
	})

	if report.Repo != "acme/shop" || len(report.UbiquitousRules) != 1 {
		t.Fatalf("got %+v", report)
	}
	if got := report.UbiquitousRules[0].URL; got != "https://github.com/acme/shop/blob/abc123/a_test.go#L1" {
		t.Errorf("got url %q", got)
	}
}

func TestScanSkipsAUbiquitousRuleWrittenAsATemplate(t *testing.T) {
	root := repo(t, map[string]string{"README.md": "" +
		"    // " + codification.Marker + ` {key} "{name}"` + "\n" +
		"`" + codification.Marker + "` names a rule.\n"})

	report, warnings := scan(t, root, Options{})

	if len(report.UbiquitousRules) != 0 || len(warnings) != 0 {
		t.Errorf("got %+v, warnings %v", report.UbiquitousRules, warnings)
	}
}

func TestScanWarnsRatherThanDroppingAMalformedUbiquitousRule(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		ruleLine(`no-color-alone 色だけに頼らない`) +
		ruleLine(`no-color-alone ""`) +
		"// " + codification.Marker + "\n"})

	report, warnings := scan(t, root, Options{})

	if len(report.UbiquitousRules) != 0 {
		t.Errorf("got %+v", report.UbiquitousRules)
	}
	if len(warnings) != 3 {
		t.Errorf("want a warning per line, got %v", warnings)
	}
}
