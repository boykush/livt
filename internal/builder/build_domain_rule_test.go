package builder

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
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

	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-11/example/EX-02
	t.Run("on the term it is about", func(t *testing.T) {
		lands(t, buildWithRules(t, []string{"price", "tax"}, about("livt://ubiquitous/price")), "term/price.html")
	})
	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-11/example/EX-03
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

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-11/example/EX-05
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-11/example/EX-06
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

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-01
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-03
func TestAChangedDomainRuleAndItsPlaceLeadToEachOther(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	b := emptyDirsBuilder(t)
	t.Chdir(root)
	b.UbiquitousDir, b.AutomationsDir = "ubiquitous", "automations"
	writeFile(t, filepath.Join(b.UbiquitousDir, "price.md"), "---\nname: 価格\n---\n\n値段。\n")
	git("init", "-q")
	git("add", ".")
	git("commit", "-qm", "base")
	writeFile(t, filepath.Join(b.AutomationsDir, "acme", "api.json"), `{"repo":"acme/api","rev":"a","domain_rules":[
{"key":"price-includes-tax","name":"価格は税込みで持つ","terms":["livt://ubiquitous/price"],"file":"price.go","line":1},
{"key":"no-term-yet","name":"用語がまだない","terms":["livt://ubiquitous/tax"],"file":"tax.go","line":1}]}`)
	b.Diff = &diff.Range{Base: "HEAD"}
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	if html := termHTML(t, b, "price"); !strings.Contains(html, `href="../diff.html#domain-rule/price-includes-tax"`) {
		t.Error("the rule on its term's page does not lead to its place in the diff")
	}
	page := readPage(t, b, "diff.html")
	if !strings.Contains(page, `href="term/price.html#domain-rule-price-includes-tax"`) {
		t.Error("the diff does not lead to the rule on its term's page")
	}
	if strings.Contains(page, "domain-rule/no-term-yet.html") {
		t.Error("the diff leads to a page that was not built")
	}
	if glossary := readPage(t, b, "ubiquitous.html"); strings.Contains(glossary, `</span>`+i18n.Of(b.Lang).Msg("diff.gone")) {
		t.Error("a rule that was added is counted among what went")
	}
}
