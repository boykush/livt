package builder

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

// The URL of every kind of livt resource can be copied wherever the site shows
// the resource itself: in a list, on a sticky, and on a page of its own. A kind
// added to uri.Shapes with no place to copy it from fails here.
func TestEveryLivtResourceCanHaveItsURLCopied(t *testing.T) {
	b := filledBuilder(t)
	b.DesignRulesDir = t.TempDir()
	writeFile(t, filepath.Join(b.DesignRulesDir, "lists-narrow.yaml"), "interfaces: [gui]\nname: 一覧は絞り込める\n")
	writeFile(t, filepath.Join(b.AutomationsDir, "domain.json"), `{"repo": "acme/domain", "citations": [], "domain_rules": [
  {"key": "cart-is-not-an-order", "name": "カートは注文ではない", "terms": ["livt://ubiquitous/cart"], "file": "cart.go", "line": 1}]}`)
	b.singlePages = true
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	places := []struct {
		kind       uri.Kind
		page, href string
	}{
		{uri.KindMapping, "board/shopping.html", "../mapping/checkout.html"},
		{uri.KindMapping, "mapping/checkout.html", "../mapping/checkout.html"},
		{uri.KindRule, "mapping/checkout.html", "#rule-R-01"},
		{uri.KindRule, "board/shopping.html", "../mapping/checkout.html#rule-R-01"},
		{uri.KindRule, "tasks.html", "mapping/checkout.html#rule-R-03"},
		{uri.KindExample, "mapping/checkout.html", "#rule-R-01-example-EX-01"},
		{uri.KindQuestion, "mapping/checkout.html", "#question-Q-01"},
		{uri.KindQuestion, "tasks.html", "mapping/checkout.html#question-Q-01"},
		{uri.KindStoryMap, "board/shopping.html", "../story-map/shopping.html"},
		{uri.KindStoryMap, "story-map/shopping.html", "../story-map/shopping.html"},
		{uri.KindOpportunity, "opportunities.html", "opportunity/shopping.html"},
		{uri.KindOpportunity, "opportunity/shopping.html", "../opportunity/shopping.html"},
		{uri.KindOpportunityCanvas, "board/shopping.html", "../opportunity-canvas/shopping.html"},
		{uri.KindOpportunityCanvas, "opportunity-canvas/shopping.html", "../opportunity-canvas/shopping.html"},
		{uri.KindStory, "stories.html", "story/checkout.html"},
		{uri.KindStory, "story/checkout.html", "../story/checkout.html"},
		{uri.KindStory, "story-map/shopping.html", "#story-checkout"},
		{uri.KindStory, "board/shopping.html", "../story-map/shopping.html#story-checkout"},
		{uri.KindTerm, "ubiquitous.html", "term/order/cart.html"},
		{uri.KindTerm, "term/cart.html", "../term/cart.html"},
		{uri.KindTerm, "term/order/cart.html", "../../term/order/cart.html"},
		{uri.KindDomainRule, "term/cart.html", "../domain-rule/cart-is-not-an-order.html"},
		{uri.KindDesignRule, "design-rules.html", "design-rules.html#lists-narrow"},
	}

	covered := map[uri.Kind]bool{}
	for _, p := range places {
		covered[p.kind] = true
		html := readPage(t, b, p.page)
		if got := strings.Count(html, `<a href="`+p.href+`" data-copy-link `); got != 1 {
			t.Errorf("%s: %d controls copy the URL of the %s at %s, want 1", p.page, got, p.kind, p.href)
		}
		if !strings.Contains(html, "navigator.clipboard") {
			t.Errorf("%s has nothing that copies", p.page)
		}
	}
	for _, shape := range uri.Shapes {
		if !covered[shape.Kind] {
			t.Errorf("the URL of a %s is copied from nowhere", shape.Kind)
		}
	}
}
