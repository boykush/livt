package lint

import (
	"path/filepath"

	"github.com/boykush/livt/internal/parser"
)

// DesignRuleIssue is a design rule file livt reads past or reads short.
type DesignRuleIssue struct {
	// Path is the file, relative to the design rules directory.
	Path string
	// NoInterface marks a file directly in the directory: it names no
	// interface, so it is not read as a design rule at all.
	NoInterface bool
	// NoName marks a rule whose frontmatter gives no name. The name is the
	// rule's statement, so without it the rule says nothing.
	NoName bool
}

// DesignRules reads every design rule under designRulesDir and answers with
// how many it read and which files need a hand.
func DesignRules(designRulesDir string) (checked int, issues []DesignRuleIssue, err error) {
	stray, err := parser.DesignRulesWithoutInterface(designRulesDir)
	if err != nil {
		return 0, nil, err
	}
	for _, name := range stray {
		issues = append(issues, DesignRuleIssue{Path: name, NoInterface: true})
	}
	rules, err := parser.ParseAllDesignRules(designRulesDir)
	if err != nil {
		return 0, nil, err
	}
	for _, r := range rules {
		if r.Name == "" {
			issues = append(issues, DesignRuleIssue{Path: filepath.Join(r.Interface, r.Key+".md"), NoName: true})
		}
	}
	return len(rules), issues, nil
}

// MissingDesignRule is a rule of an example mapping standing in for a design
// rule the repository does not hold.
type MissingDesignRule struct {
	// RuleID is empty when the mapping's own design_rules list names it.
	// Mapping is the mapping's file name, RuleID the rule's id in it, and Ref
	// the design rule as the mapping wrote it.
	Mapping string
	RuleID  string
	Ref     string
}

// DesignRuleRefs reads every example mapping and answers with the rules that
// put a design rule in their place when no such design rule is written.
// Closed rules are left alone: what they pointed at may be gone for good.
func DesignRuleRefs(mappingsDir, designRulesDir string) ([]MissingDesignRule, error) {
	mappings, err := parser.ParseAllExampleMappings(mappingsDir)
	if err != nil {
		return nil, err
	}
	var missing []MissingDesignRule
	for _, em := range mappings {
		parser.ResolveDesignRules(em, designRulesDir)
		for _, k := range em.DesignRules {
			if !k.Found {
				missing = append(missing, MissingDesignRule{
					Mapping: em.StoryKey.Value + ".yaml",
					Ref:     k.Interface + "/" + k.Key,
				})
			}
		}
		for _, r := range em.Active().Rules {
			if r.DesignRule != nil && !r.DesignRule.Found {
				missing = append(missing, MissingDesignRule{
					Mapping: em.StoryKey.Value + ".yaml", RuleID: r.ID,
					Ref: r.DesignRule.Interface + "/" + r.DesignRule.Key,
				})
			}
		}
	}
	return missing, nil
}
