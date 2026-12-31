package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// buildDesignRules renders every design rule on one page, in key order.
// A design rule belongs to no story, so no board holds it: this page is where
// its livt URI lands. The page is written even with no rule on it, so the
// address of the page does not depend on what the repository holds.
func (b *Builder) buildDesignRules() error {
	rules, err := parser.ParseAllDesignRules(b.DesignRulesDir)
	if err != nil {
		return err
	}

	reports, err := b.collected()
	if err != nil {
		return err
	}
	references := reports.DesignRuleReferences()
	named, err := b.rulesNamedByDesignRule()
	if err != nil {
		return err
	}

	view := designRulesView{DiffGone: b.diffGoneFromList(uri.KindDesignRule)}
	for _, r := range rules {
		view.Rules = append(view.Rules, designRuleCard{
			Key:        r.Key,
			Interfaces: r.Interfaces,
			Name:       orKey(r.Name, r.Key),
			URI:        uri.DesignRule(r.Key),
			Purpose:    r.Purpose,
			Behaviors:  r.Behaviors,
			References: references.For(uri.DesignRule(r.Key)),
			Rules:      named[r.Key],
			Diff:       b.diffMark("", uri.DesignRule(r.Key)),
		})
		view.Interfaces = append(view.Interfaces, r.Interfaces...)
	}
	// The filter offers each interface once, in an order that a rule added to
	// the list does not change.
	slices.Sort(view.Interfaces)
	view.Interfaces = slices.Compact(view.Interfaces)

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

// rulesNamedByDesignRule reads which rules of which mappings point at each
// design rule, keyed by the design rule's key. Only live rules
// count: a rule that closed is off its board, and a link could not land on it.
func (b *Builder) rulesNamedByDesignRule() (map[string][]namedByDesignRule, error) {
	mappings, err := parser.ParseAllExampleMappings(b.MappingsDir)
	if err != nil {
		return nil, err
	}
	named := make(map[string][]namedByDesignRule)
	for _, em := range mappings {
		key := em.StoryKey.Value
		name := em.DisplayName(parser.FindStoryByKey(b.StoriesDir, em.StoryKey))
		for _, r := range em.Active().Rules {
			for _, ref := range r.DesignRules {
				named[ref.Key] = append(named[ref.Key], namedByDesignRule{Mapping: name, RuleID: r.ID, Name: r.Name, Href: b.onBoard(uri.Parsed{Kind: uri.KindRule, StoryKey: key, RuleID: r.ID})})
			}
		}
	}
	return named, nil
}
