package builder

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
)

// buildWithRules builds the whole site of a livt repository defining the given
// context-free terms, with one implementation repository's report.
func buildWithRules(t *testing.T, terms []string, rules ...codification.Mark) Builder {
	t.Helper()
	return buildWithRulesOn(t, emptyDirsBuilder(t), terms, rules...)
}

// buildWithRulesOn is buildWithRules for a repository that already holds
// other files, such as an example mapping.
func buildWithRulesOn(t *testing.T, b Builder, terms []string, rules ...codification.Mark) Builder {
	t.Helper()
	b.AutomationsDir = t.TempDir()
	for _, key := range terms {
		writeGlossaryTerm(t, b.UbiquitousDir, "", key, strings.ToUpper(key))
	}
	data, err := json.Marshal(collect.Report{
		Repo: "acme/app", Rev: "abc123", Citations: []automation.Citation{}, DomainRules: rules,
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.AutomationsDir, "acme-app.json"), string(data))
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	return b
}

func termHTML(t *testing.T, b Builder, ref string) string {
	t.Helper()
	return readPage(t, b, filepath.Join("term", filepath.FromSlash(ref)+".html"))
}

// ruleOf returns the card of one domain rule on a term's page.
func ruleOf(t *testing.T, html, key string) string {
	t.Helper()
	start := strings.Index(html, `<li id="domain-rule-`+key+`"`)
	if start < 0 {
		t.Fatalf("no domain rule %s on the page", key)
	}
	rest := html[start:]
	if next := strings.Index(rest[1:], `<li id="domain-rule-`); next >= 0 {
		return rest[:next+1]
	}
	return rest[:strings.Index(rest, "</section>")]
}

// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-01/example/EX-02
func TestBuildTermKeepsOneKeyInTwoContextsApart(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeGlossaryTerm(t, b.UbiquitousDir, "", "invoice", "共通の請求書")
	writeGlossaryTerm(t, b.UbiquitousDir, "billing", "invoice", "請求の請求書")
	writeGlossaryTerm(t, b.UbiquitousDir, "shipping", "invoice", "出荷の請求書")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	for ref, name := range map[string]string{"invoice": "共通の請求書", "billing/invoice": "請求の請求書", "shipping/invoice": "出荷の請求書"} {
		html := termHTML(t, b, ref)
		if !strings.Contains(html, "<h1") || !strings.Contains(html, name+"</h1>") || !strings.Contains(html, "Definition of "+name) {
			t.Errorf("%s does not hold its own name and definition", ref)
		}
		if shown := strings.Contains(html, "term-context"); shown != strings.Contains(ref, "/") {
			t.Errorf("%s: context shown is %v", ref, shown)
		}
	}
}

// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-05
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-06
func TestBuildTermTellsDefinitionFromExplanation(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.UbiquitousDir, "order.md"), "---\nname: 注文\ndefinition: 頼まれたもの。\n---\n\n頼まれてから[](livt://ubiquitous/price)が決まるまでの話。\n")
	writeFile(t, filepath.Join(b.UbiquitousDir, "price.md"), "---\nname: 価格\ndefinition: 払う額。\n---\n")
	writeFile(t, filepath.Join(b.UbiquitousDir, "cart.md"), "---\nname: カート\n---\n\n注文の前に入れておくところ。\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	glossary, order := readPage(t, b, "ubiquitous.html"), termHTML(t, b, "order")

	// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-05/example/EX-01
	t.Run("both are on the term's page, each in its place", func(t *testing.T) {
		definition, explanation, ok := strings.Cut(order, `id="explanation"`)
		if !ok || !strings.Contains(definition, "頼まれたもの。") || !strings.Contains(explanation, `頼まれてから<a href="../term/price.html" class="text-link text-link-term">価格</a>が決まるまでの話。`) {
			t.Errorf("the page does not hold the definition and then the explanation:\n%s", order)
		}
	})
	// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-05/example/EX-02
	t.Run("a body with no definition beside it is the definition", func(t *testing.T) {
		if !strings.Contains(rowOf(t, glossary, `id="cart"`), "入れておくところ") {
			t.Error("the glossary leaves the definition out")
		}
		if page := termHTML(t, b, "cart"); !strings.Contains(page, ">Definition</h2>") || !strings.Contains(page, "入れておくところ") || strings.Contains(page, `id="explanation"`) {
			t.Errorf("want a definition and no explanation on the page:\n%s", page)
		}
	})
	// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-05/example/EX-03
	t.Run("a term with no body has no place for an explanation", func(t *testing.T) {
		if strings.Contains(termHTML(t, b, "price"), `id="explanation"`) {
			t.Error("the page has an empty explanation")
		}
	})
	// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-06/example/EX-01
	// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-06/example/EX-02
	t.Run("only the glossary cuts a long definition", func(t *testing.T) {
		if !strings.Contains(rowOf(t, glossary, `id="order"`), `class="term-definition line-clamp-3 `) {
			t.Error("the glossary does not cut a definition at three lines")
		}
		if strings.Contains(order, "line-clamp") {
			t.Error("the term's page cuts the definition")
		}
	})
	// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-06/example/EX-03
	t.Run("the explanation is not in the glossary", func(t *testing.T) {
		if strings.Contains(glossary, "決まるまでの話") {
			t.Error("the glossary holds an explanation")
		}
	})
}

// Links on the page of a term in a context climb one level more than those on
// the page of a term without one.
func TestBuildTermLinksFromBothDepths(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.UbiquitousDir, "price.md"), "---\nname: 価格\ndefinition: |\n  [](livt://ubiquitous/billing/invoice)に載る。\n---\n")
	writeFile(t, filepath.Join(b.UbiquitousDir, "billing", "invoice.md"), "---\nname: 請求書\ndefinition: |\n  [](livt://ubiquitous/price)を載せる。\n---\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	for ref, wants := range map[string][]string{
		"price":           {`href="../ubiquitous.html"`, `<a href="../term/billing/invoice.html" class="text-link text-link-term">請求書</a>`},
		"billing/invoice": {`href="../../ubiquitous.html"`, `<a href="../../term/price.html" class="text-link text-link-term">価格</a>`},
	} {
		html := termHTML(t, b, ref)
		for _, want := range wants {
			if !strings.Contains(html, want) {
				t.Errorf("%s is missing %s", ref, want)
			}
		}
	}
}

// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-02/example/EX-01
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-02/example/EX-02
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-02/example/EX-04
// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-08/example/EX-03
func TestBuildTermListsTheDomainRulesThatPointAtIt(t *testing.T) {
	const url = "https://github.com/acme/app/blob/abc123/domain/price.go#L12"
	b := buildWithRules(t, []string{"price", "cart"},
		codification.Mark{Key: "price-includes-tax", Name: "価格は税込みで持つ", Terms: []string{"livt://ubiquitous/price"}, File: "domain/price.go", Line: 12, URL: url},
		codification.Mark{Key: "price-is-never-negative", Name: "価格は負にならない", Terms: []string{"livt://ubiquitous/price"}, File: "domain/price.go", Line: 30},
	)

	html := termHTML(t, b, "price")
	taxed := ruleOf(t, html, "price-includes-tax")
	for _, want := range []string{"価格は税込みで持つ", "price-includes-tax", `href="` + url + `"`, "app: price.go:12"} {
		if !strings.Contains(taxed, want) {
			t.Errorf("the rule is missing %q:\n%s", want, taxed)
		}
	}
	if !strings.Contains(ruleOf(t, html, "price-is-never-negative"), "価格は負にならない") {
		t.Error("the second rule is not on the page")
	}
	if other := termHTML(t, b, "cart"); strings.Contains(other, `id="domain-rules"`) {
		t.Error("a term no rule points at has a place for domain rules")
	}
}

// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-04/example/EX-01
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-04/example/EX-02
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-04/example/EX-03
// Each name leads to its rule, so the place it points at has to be on the page.
func TestBuildGlossaryNamesTheDomainRulesOfATerm(t *testing.T) {
	terms := []string{"livt://ubiquitous/price"}
	b := buildWithRules(t, []string{"price", "cart"},
		codification.Mark{Key: "price-includes-tax", Name: "価格は税込みで持つ", Terms: terms, File: "price.go", Line: 12, URL: "https://github.com/acme/app/blob/abc123/price.go#L12"},
		codification.Mark{Key: "price-is-never-negative", Name: "価格は負にならない", Terms: terms, File: "price.go", Line: 30},
	)

	html := readPage(t, b, "ubiquitous.html")
	price, page := rowOf(t, html, `id="price"`), termHTML(t, b, "price")
	for key, name := range map[string]string{"price-includes-tax": "価格は税込みで持つ", "price-is-never-negative": "価格は負にならない"} {
		if !strings.Contains(price, `href="term/price.html#domain-rule-`+key+`"`) || !strings.Contains(price, ">"+name+"&nbsp;<svg") {
			t.Errorf("the row does not lead to %s by its name:\n%s", key, price)
		}
		if !strings.Contains(page, `id="domain-rule-`+key+`"`) {
			t.Errorf("the term's page has no place the name of %s leads to", key)
		}
	}
	if strings.Contains(html, "price.go") {
		t.Error("the glossary says where a domain rule is written")
	}
	if cart := rowOf(t, html, `id="cart"`); strings.Contains(cart, "term-domain-rules") {
		t.Errorf("a term no rule points at has a place for domain rules:\n%s", cart)
	}
}

// A rule nobody named, or one named two ways, is shown as its lines have it,
// the way the term's page shows it.
func TestBuildGlossaryShowsAnUnnamedOrTwiceNamedDomainRuleAsItIs(t *testing.T) {
	terms := []string{"livt://ubiquitous/price"}
	b := buildWithRules(t, []string{"price"},
		codification.Mark{Key: "pointed-at-only", Terms: terms, File: "a.go", Line: 1},
		codification.Mark{Key: "named-twice", Name: "価格は税込みで持つ", Terms: terms, File: "a.go", Line: 2},
		codification.Mark{Key: "named-twice", Name: "価格は税を含めて持つ", Terms: terms, File: "b.go", Line: 3},
	)

	price := rowOf(t, readPage(t, b, "ubiquitous.html"), `id="price"`)
	for _, want := range []string{">pointed-at-only</span>", ">価格は税込みで持つ / 価格は税を含めて持つ&nbsp;<svg"} {
		if !strings.Contains(price, want) {
			t.Errorf("the row is missing %q:\n%s", want, price)
		}
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-04/example/EX-03
func TestBuildTermMarksTheLineThatNamesADomainRule(t *testing.T) {
	b := buildWithRules(t, []string{"price"},
		codification.Mark{Key: "price-includes-tax", File: "internal/cart.go", Line: 40},
		codification.Mark{Key: "price-includes-tax", Name: "価格は税込みで持つ", Terms: []string{"livt://ubiquitous/price"}, File: "domain/price.ts", Line: 4},
	)

	rule := ruleOf(t, termHTML(t, b, "price"), "price-includes-tax")
	named, pointing := strings.Index(rule, "price.ts:4"), strings.Index(rule, "cart.go:40")
	if named < 0 || pointing < 0 || named > pointing {
		t.Fatalf("expected both lines, the naming one first, got:\n%s", rule)
	}
	if strings.Count(rule, "named here") != 1 || strings.Index(rule, "named here") > pointing {
		t.Errorf("expected only the naming line to be marked, got:\n%s", rule)
	}
}

// How a rule nobody named, or one named two ways, should be treated is still
// an open question; until it is answered the page shows what the lines say.
func TestBuildTermShowsAnUnnamedOrTwiceNamedDomainRuleAsItIs(t *testing.T) {
	terms := []string{"livt://ubiquitous/price"}
	b := buildWithRules(t, []string{"price"},
		codification.Mark{Key: "pointed-at-only", Terms: terms, File: "a.go", Line: 1},
		codification.Mark{Key: "named-twice", Name: "価格は税込みで持つ", Terms: terms, File: "a.go", Line: 2},
		codification.Mark{Key: "named-twice", Name: "価格は税を含めて持つ", Terms: terms, File: "b.go", Line: 3},
	)

	html := termHTML(t, b, "price")
	if unnamed := ruleOf(t, html, "pointed-at-only"); !strings.Contains(unnamed, "No line names this rule yet") {
		t.Errorf("expected the unnamed rule to say so, got:\n%s", unnamed)
	}
	twice := ruleOf(t, html, "named-twice")
	if !strings.Contains(twice, "価格は税込みで持つ") || !strings.Contains(twice, "価格は税を含めて持つ") {
		t.Errorf("expected both names, got:\n%s", twice)
	}
}

// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-03/example/EX-01
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-03/example/EX-02
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-03/example/EX-03
func TestBuildTermListsTheBoardsThatUseIt(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeGlossaryTerm(t, b.UbiquitousDir, "", "cart", "カート")
	writeGlossaryTerm(t, b.UbiquitousDir, "order", "cart", "注文カート")
	writeGlossaryTerm(t, b.UbiquitousDir, "", "price", "価格")
	writeFile(t, filepath.Join(b.StoriesDir, "checkout.md"), "---\nname: 注文する\n---\n")
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), "ubiquitous:\n  - cart\n  - cart\n")
	writeFile(t, filepath.Join(b.MappingsDir, "confirm.yaml"), "name: 注文を確かめる\nubiquitous:\n  - order/cart\n")
	writeFile(t, filepath.Join(b.USMDir, "shopping.yaml"), "name: 買い物ジャーニー\nubiquitous:\n  - cart\n")
	writeFile(t, filepath.Join(b.OpportunitiesDir, "shopping.md"), "---\nname: 買い物体験\n---\n")
	writeFile(t, filepath.Join(b.CanvasesDir, "shopping.yaml"), "ubiquitous:\n  - cart\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	cart := termHTML(t, b, "cart")
	last := -1
	for _, want := range []string{
		`href="../other-board/index.html#frame-mapping-checkout"`, "注文する",
		`href="../board/shopping.html#frame-map-shopping"`, "買い物ジャーニー",
		`href="../board/shopping.html#frame-canvas-shopping"`, "買い物体験",
	} {
		at := strings.Index(cart, want)
		if at <= last {
			t.Errorf("%q is missing or out of order", want)
		}
		last = at
	}
	if strings.Count(cart, "frame-mapping-checkout") != 1 {
		t.Error("a board listing the term twice is shown twice")
	}
	if strings.Contains(cart, "frame-mapping-confirm") {
		t.Error("a board that uses the word of another context is among this term's boards")
	}
	if scoped := termHTML(t, b, "order/cart"); !strings.Contains(scoped, `href="../../other-board/index.html#frame-mapping-confirm"`) {
		t.Error("the scoped term does not lead to the board that lists it")
	}
	if unused := termHTML(t, b, "price"); !strings.Contains(unused, "No board uses this term yet.") {
		t.Error("a term no board lists does not say so")
	}
}
