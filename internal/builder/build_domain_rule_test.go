package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/uri"
)

func TestADomainRulesURILeadsToItsPlaceOnTheTermsPage(t *testing.T) {
	about := func(term string) codification.Mark {
		return codification.Mark{Key: "price-includes-tax", Name: "価格は税込みで持つ", Terms: []string{term}, File: "price.go", Line: 12}
	}
	page := uri.DomainRulePage("price-includes-tax")
	lands := func(t *testing.T, b Builder, want string) {
		t.Helper()
		file, anchor := follow(t, b, page, "")
		if file != want || !strings.Contains(readPage(t, b, file), `id="`+anchor+`"`) {
			t.Errorf("lands on %s#%s, want the rule on %s", file, anchor, want)
		}
	}

	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-09/example/EX-02
	t.Run("on the term it is about", func(t *testing.T) {
		lands(t, buildWithRules(t, []string{"price", "tax"}, about("livt://ubiquitous/price")), "term/price.html")
	})
	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-09/example/EX-03
	t.Run("on another term once the implementation points there", func(t *testing.T) {
		lands(t, buildWithRules(t, []string{"price", "tax"}, about("livt://ubiquitous/tax")), "term/tax.html")
	})
	t.Run("nowhere while its term is not defined", func(t *testing.T) {
		b := buildWithRules(t, []string{"price"}, about("livt://ubiquitous/tax"))
		if _, err := os.Stat(filepath.Join(b.OutDir, filepath.FromSlash(page))); !os.IsNotExist(err) {
			t.Errorf("a page leads to a term's page that was not built: %v", err)
		}
	})
}

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-09/example/EX-05
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-09/example/EX-06
func TestADefinitionCanLinkToADomainRule(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.UbiquitousDir, "cart.md"), "---\nname: カート\n---\n\n[](livt://domain-rule/price-includes-tax)。[まだ届かない](livt://domain-rule/not-reported)。\n")
	b = buildWithRulesOn(t, b, []string{"price"},
		codification.Mark{Key: "price-includes-tax", Name: "価格は税込みで持つ", Terms: []string{"livt://ubiquitous/price"}, File: "price.go", Line: 12})

	html := termHTML(t, b, "cart")
	want := `<a href="../term/price.html#domain-rule-price-includes-tax" class="text-link text-link-domain-rule">価格は税込みで持つ</a>。まだ届かない。`
	if !strings.Contains(html, want) {
		t.Errorf("want %s in:\n%s", want, html)
	}
}

// A report comes later than the code, so a successor in none of them does not
// stop the build.
func TestADomainRuleInNoReportCanBeASuccessor(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), `rules:
  - id: R-01
    name: 価格は税込みで持つ
    status: retired
    superseded_by:
      - livt://domain-rule/price-includes-tax
`)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
}
