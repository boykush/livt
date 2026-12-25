package builder

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// buildDesignRules renders every design rule on one page, in interface order.
// A design rule belongs to no story, so no board holds it: this page is where
// its livt URI lands. The page is written even with no rule on it, so the
// address of the page does not depend on what the repository holds.
func (b *Builder) buildDesignRules() error {
	rules, err := parser.ParseAllDesignRules(b.DesignRulesDir)
	if err != nil {
		return err
	}

	placed, err := b.designRulePlacings()
	if err != nil {
		return err
	}

	reports, err := b.collected()
	if err != nil {
		return err
	}
	automations := reports.Automations()

	view := designRulesView{}
	seen := make(map[string]bool)
	for _, r := range rules {
		view.Rules = append(view.Rules, designRuleCard{
			Anchor:    uri.DesignRuleAnchor(r.Interface, r.Key),
			Interface: r.Interface,
			Key:       r.Key,
			Name:      orKey(r.Name, r.Key),
			URI:       uri.DesignRule(r.Interface, r.Key),
			Body:      b.markdown(r.Body, filepath.Join(b.DesignRulesDir, r.Interface), ""),
			Placed:    placed[uri.DesignRuleRef(r.Interface, r.Key)],
			// A design rule nobody cites is not marked as missing anything:
			// one each screen keeps in its own way is checked by the rules
			// standing in for it, and has no test of its own to have.
			Automations: automations.For(uri.DesignRule(r.Interface, r.Key)),
		})
		if !seen[r.Interface] {
			seen[r.Interface] = true
			view.Interfaces = append(view.Interfaces, r.Interface)
		}
	}

	view.Sidebar, err = b.sidebar("design-rule", "")
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(b.OutDir, uri.DesignRulesPage))
	if err != nil {
		return err
	}
	defer f.Close()
	if err := renderDesignRules(f, b.Lang, view); err != nil {
		return err
	}
	fmt.Printf("  %s\n", uri.DesignRulesPage)
	return nil
}

// designRulePlacings reads which rules of which mappings stand in for each
// design rule, keyed by the design rule's reference. Only live rules count: a
// rule that closed no longer keeps anything.
func (b *Builder) designRulePlacings() (map[string][]designRulePlacing, error) {
	mappings, err := parser.ParseAllExampleMappings(b.MappingsDir)
	if err != nil {
		return nil, err
	}
	placed := make(map[string][]designRulePlacing)
	for _, em := range mappings {
		key := em.StoryKey.Value
		name := em.DisplayName(parser.FindStoryByKey(b.StoriesDir, em.StoryKey))
		for _, k := range em.DesignRules {
			ref := uri.DesignRuleRef(k.Interface, k.Key)
			placed[ref] = append(placed[ref], designRulePlacing{Mapping: name, Href: uri.MappingPage(key)})
		}
		for _, r := range em.Active().Rules {
			if r.DesignRule == nil {
				continue
			}
			ref := uri.DesignRuleRef(r.DesignRule.Interface, r.DesignRule.Key)
			placed[ref] = append(placed[ref], designRulePlacing{Mapping: name, RuleID: r.ID, Href: uri.RulePage(key, r.ID)})
		}
	}
	return placed, nil
}
