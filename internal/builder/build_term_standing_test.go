package builder

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/codification"
)

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-08
func TestTermPageLeadsFromADomainRuleToTheRulesThatStandOnIt(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.MappingsDir, "coupon.yaml"), `name: クーポンで割引を受ける
rules:
  - id: R-01
    name: 割引が大きくても支払いは0円まで
    domain_rules: [never-negative]
  - id: R-02
    name: もう聞かれないルール
    status: retired
    domain_rules: [never-negative]
  - id: R-03
    name: 却下されたルール
    status: rejected
    domain_rules: [never-negative]
`)
	writeFile(t, filepath.Join(b.MappingsDir, "total.yaml"), `name: 合計を確かめる
rules:
  - id: R-04
    name: 合計は価格の和になる
    domain_rules: [never-negative]
`)
	price := []string{"livt://ubiquitous/price"}
	b = buildWithRulesOn(t, b, []string{"price"},
		codification.Mark{Key: "never-negative", Name: "価格は0円を下回らない", Terms: price, File: "price.go", Line: 1},
		codification.Mark{Key: "includes-tax", Name: "価格は税込みで持つ", Terms: price, File: "price.go", Line: 9},
	)
	html := termHTML(t, b, "price")
	named := ruleOf(t, html, "never-negative")

	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-08/example/EX-01
	t.Run("both are listed by name and lead to their stickies", func(t *testing.T) {
		for _, want := range []string{
			`href="../other-board/index.html#frame-mapping-coupon-rule-R-01"`, "割引が大きくても支払いは0円まで&nbsp;<svg", "クーポンで割引を受ける",
			`href="../other-board/index.html#frame-mapping-total-rule-R-04"`, "合計は価格の和になる&nbsp;<svg", "合計を確かめる",
		} {
			if !strings.Contains(named, want) {
				t.Errorf("want %s under the domain rule, got %s", want, named)
			}
		}
	})
	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-08/example/EX-02
	t.Run("a closed rule is not", func(t *testing.T) {
		for _, closed := range []string{"もう聞かれないルール", "却下されたルール"} {
			if strings.Contains(named, closed) {
				t.Errorf("%s closed, and its sticky is on no board to lead to", closed)
			}
		}
	})
	// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-08/example/EX-03
	t.Run("nothing is added where no rule stands on it", func(t *testing.T) {
		if other := ruleOf(t, html, "includes-tax"); strings.Contains(other, "domain-rule-standing") {
			t.Errorf("want nothing added, got %s", other)
		}
	})
}
