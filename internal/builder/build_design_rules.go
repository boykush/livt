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

	reports, err := b.collected()
	if err != nil {
		return err
	}
	references := reports.DesignRuleReferences()

	view := designRulesView{}
	seen := make(map[string]bool)
	for _, r := range rules {
		view.Rules = append(view.Rules, designRuleCard{
			Anchor:     uri.DesignRuleAnchor(r.Interface, r.Key),
			Interface:  r.Interface,
			Key:        r.Key,
			Name:       orKey(r.Name, r.Key),
			URI:        uri.DesignRule(r.Interface, r.Key),
			Purpose:    r.Purpose,
			Behaviors:  r.Behaviors,
			References: references.For(uri.DesignRule(r.Interface, r.Key)),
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
