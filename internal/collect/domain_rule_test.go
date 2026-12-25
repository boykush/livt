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
// term is what a line naming a rule ends with: the term the rule is about.
const term = " livt://ubiquitous/price"

func ruleLine(rest string) string {
	return "// " + codification.Marker + " " + rest + "\n"
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-01/example/EX-04
func TestScanReadsADomainRuleFromOneLine(t *testing.T) {
	root := repo(t, map[string]string{"price_test.go": "package p\n\n" + ruleLine(`price-includes-tax "価格は税込みで持つ"`+term)})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(report.DomainRules) != 1 {
		t.Fatalf("got %d rules, want 1: %+v", len(report.DomainRules), report.DomainRules)
	}
	got := report.DomainRules[0]
	if got.Key != "price-includes-tax" || got.Name != "価格は税込みで持つ" || got.File != "price_test.go" || got.Line != 3 {
		t.Errorf("got %+v", got)
	}
}

// A mark is read from any comment syntax, as a citation is.
func TestScanReadsADomainRuleInABlockComment(t *testing.T) {
	root := repo(t, map[string]string{"domain/price.ts": "" +
		"/**\n * " + codification.Marker + ` price-includes-tax "価格は税込みで持つ"` + term + "\n */\n" +
		"export const Proposed = {};\n"})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.DomainRules) != 1 {
		t.Fatalf("got %+v, warnings %v", report.DomainRules, warnings)
	}
	if got := report.DomainRules[0]; got.File != "domain/price.ts" || got.Line != 2 {
		t.Errorf("got %+v", got)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-02/example/EX-01
func TestScanKeepsTheTwoMarkersApart(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		"// " + automation.Marker + " livt://mapping/checkout/rule/R-01\n" +
		ruleLine(`price-includes-tax "価格は税込みで持つ"`+term) +
		ruleLine(`price-includes-tax livt://mapping/checkout/rule/R-01`)})

	report, warnings := scan(t, root, Options{})

	if got := uris(report); !slices.Equal(got, []string{"livt://mapping/checkout/rule/R-01"}) {
		t.Errorf("citations: got %v", got)
	}
	if len(report.DomainRules) != 1 {
		t.Errorf("rules: got %+v, want the one that points at no mapping rule", report.DomainRules)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "a_test.go:3") || !strings.Contains(warnings[0], automation.Marker) {
		t.Errorf("want one warning sending the third line to %s, got %v", automation.Marker, warnings)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-03/example/EX-01
func TestScanTakesAKeyOfWords(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		ruleLine(`price-includes-tax "価格は税込みで持つ"`+term) +
		ruleLine(`価格は税込みで持つ`) +
		ruleLine(`Price_Tax "価格は税込みで持つ"`)})

	report, warnings := scan(t, root, Options{})

	if len(report.DomainRules) != 1 || report.DomainRules[0].Key != "price-includes-tax" {
		t.Errorf("got %+v", report.DomainRules)
	}
	if len(warnings) != 2 {
		t.Errorf("want a warning for each line whose key is not words joined by hyphens, got %v", warnings)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-03/example/EX-02
func TestScanKeepsTheKeyWhenTheNameChanges(t *testing.T) {
	before, _ := scan(t, repo(t, map[string]string{"a_test.go": ruleLine(`price-includes-tax "価格は税込みで持つ"` + term)}), Options{})
	after, _ := scan(t, repo(t, map[string]string{"a_test.go": ruleLine(`price-includes-tax "価格は税を含めて持つ"` + term)}), Options{})

	if before.DomainRules[0].Key != after.DomainRules[0].Key {
		t.Errorf("key moved with the name: %q then %q", before.DomainRules[0].Key, after.DomainRules[0].Key)
	}
	if after.DomainRules[0].Name != "価格は税を含めて持つ" {
		t.Errorf("got name %q", after.DomainRules[0].Name)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-04/example/EX-03
// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-08/example/EX-04
func TestScanReadsALineThatOnlyPointsAtTheRule(t *testing.T) {
	root := repo(t, map[string]string{
		"domain/price.ts":  ruleLine(`price-includes-tax "価格は税込みで持つ"` + term),
		"internal/cart.go": ruleLine(`price-includes-tax`),
	})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.DomainRules) != 2 {
		t.Fatalf("got %+v, warnings %v", report.DomainRules, warnings)
	}
	names := map[string]string{}
	for _, r := range report.DomainRules {
		if r.Key != "price-includes-tax" {
			t.Errorf("got key %q", r.Key)
		}
		names[r.File] = r.Name
	}
	if names["domain/price.ts"] != "価格は税込みで持つ" || names["internal/cart.go"] != "" {
		t.Errorf("want the name on the naming line alone, got %v", names)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-08/example/EX-02
func TestScanWarnsAboutANamingLineThatPointsAtNoTermAndStillReadsIt(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": ruleLine(`price-includes-tax "価格は税込みで持つ"`)})

	report, warnings := scan(t, root, Options{})

	if len(report.DomainRules) != 1 || report.DomainRules[0].Name != "価格は税込みで持つ" {
		t.Fatalf("got %+v, want the rule read all the same", report.DomainRules)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "a_test.go:1") || !strings.Contains(warnings[0], "term") {
		t.Errorf("want one warning asking the first line for a term, got %v", warnings)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-08/example/EX-01
func TestScanReadsTheTermADomainRulePointsAt(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		ruleLine(`closed-is-not-unfinished "閉じたものは未完了に数えない" livt://ubiquitous/bdd/retirement`) +
		ruleLine(`closed-is-not-unfinished livt://ubiquitous/bdd/retirement`)})

	report, warnings := scan(t, root, Options{})

	if len(warnings) != 0 || len(report.DomainRules) != 2 {
		t.Fatalf("got %+v, warnings %v", report.DomainRules, warnings)
	}
	if got := report.DomainRules[0].Terms; !slices.Equal(got, []string{"livt://ubiquitous/bdd/retirement"}) {
		t.Errorf("naming line: got terms %v", got)
	}
	if got := report.DomainRules[1]; got.Name != "" || !slices.Equal(got.Terms, []string{"livt://ubiquitous/bdd/retirement"}) {
		t.Errorf("pointing line: got %+v", got)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-08/example/EX-05
func TestScanWarnsAboutALineThatPointsAtTwoTermsAndReadsTheFirst(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": ruleLine(`closed-is-not-unfinished "閉じたものは未完了に数えない" livt://ubiquitous/retirement livt://ubiquitous/bdd/discovery`)})

	report, warnings := scan(t, root, Options{})

	if len(report.DomainRules) != 1 {
		t.Fatalf("got %+v, want the rule read all the same", report.DomainRules)
	}
	if got := report.DomainRules[0].Terms; !slices.Equal(got, []string{"livt://ubiquitous/retirement"}) {
		t.Errorf("got terms %v, want the first alone", got)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "a_test.go:1") || !strings.Contains(warnings[0], "livt://ubiquitous/bdd/discovery") {
		t.Errorf("want one warning naming the term left out, got %v", warnings)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-06/example/EX-01
func TestScanPutsDomainRulesInTheRepositorysReport(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": ruleLine(`price-includes-tax "価格は税込みで持つ"` + term)})

	report, _ := scan(t, root, Options{
		Repo: "acme/shop", Rev: "abc123", Base: "https://github.com/acme/shop",
		URLTemplate: "{base}/blob/{rev}/{path}#L{line}",
	})

	if report.Repo != "acme/shop" || len(report.DomainRules) != 1 {
		t.Fatalf("got %+v", report)
	}
	if got := report.DomainRules[0].URL; got != "https://github.com/acme/shop/blob/abc123/a_test.go#L1" {
		t.Errorf("got url %q", got)
	}
}

func TestScanSkipsADomainRuleWrittenAsATemplate(t *testing.T) {
	root := repo(t, map[string]string{"README.md": "" +
		"    // " + codification.Marker + ` {key} "{name}"` + "\n" +
		"`" + codification.Marker + "` names a rule.\n"})

	report, warnings := scan(t, root, Options{})

	if len(report.DomainRules) != 0 || len(warnings) != 0 {
		t.Errorf("got %+v, warnings %v", report.DomainRules, warnings)
	}
}

func TestScanWarnsRatherThanDroppingAMalformedDomainRule(t *testing.T) {
	root := repo(t, map[string]string{"a_test.go": "" +
		ruleLine(`price-includes-tax 価格は税込みで持つ`) +
		ruleLine(`price-includes-tax ""`) +
		"// " + codification.Marker + "\n"})

	report, warnings := scan(t, root, Options{})

	if len(report.DomainRules) != 0 {
		t.Errorf("got %+v", report.DomainRules)
	}
	if len(warnings) != 3 {
		t.Errorf("want a warning per line, got %v", warnings)
	}
}
