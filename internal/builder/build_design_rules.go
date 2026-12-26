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

	view := designRulesView{}
	for _, r := range rules {
		view.Rules = append(view.Rules, designRuleCard{
			Key:        r.Key,
			Interfaces: r.Interfaces,
			Name:       orKey(r.Name, r.Key),
			URI:        uri.DesignRule(r.Key),
			Purpose:    r.Purpose,
			Behaviors:  r.Behaviors,
			References: references.For(uri.DesignRule(r.Key)),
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
