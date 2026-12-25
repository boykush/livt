package builder

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/codification"
)

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-03/example/EX-01
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-03/example/EX-02
// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-04/example/EX-01
func TestBuildMappingShowsTheDomainRulesARuleNamesUnderIt(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.MappingsDir, "progress.yaml"), `rules:
  - id: R-01
    name: オポチュニティのページに、残りのルールの数を出す
    domain_rules:
      - closed-rule-is-not-unfinished
      - written-before-the-code
  - id: R-02
    name: 何も参照しないルール
`)
	b = buildWithRulesOn(t, b, []string{"rule"}, codification.Mark{
		Key: "closed-rule-is-not-unfinished", Name: "却下や退役になったルールは、もう未完了に数えない",
		Terms: []string{"livt://ubiquitous/rule"}, File: "rule_status.go", Line: 40,
	})

	html := readPage(t, b, filepath.Join("mapping", "progress.html"))
	start := strings.Index(html, `rule-domain-rules`)
	if start < 0 {
		t.Fatal("the board shows no domain rule under the rule that names one")
	}
	if strings.Count(html, `class="rule-domain-rules`) != 1 {
		t.Errorf("want the list under the one rule that names domain rules, and none under the other")
	}
	list := html[start : start+strings.Index(html[start:], "</ul>")]

	// The mapping wrote the key; the board shows the implementation's name,
	// leading to the rule's place on its term's page.
	if !strings.Contains(list, `href="../term/rule.html#domain-rule-closed-rule-is-not-unfinished"`) || !strings.Contains(list, "却下や退役になったルールは、もう未完了に数えない</a>") {
		t.Errorf("want the name linked to the term's page, got %s", list)
	}
	// No report holds the second key: it stays on the board as written.
	if !strings.Contains(list, `domain-rule-unknown`) || !strings.Contains(list, "written-before-the-code") {
		t.Errorf("want the unknown key shown as written, got %s", list)
	}
	// They are shown open, not behind a fold.
	if strings.Contains(list, "<details") {
		t.Errorf("want the domain rules shown open, got %s", list)
	}
}
