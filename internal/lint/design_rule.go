package lint

import (
	"github.com/boykush/livt/internal/parser"
)

// DesignRuleIssue is a design rule file that leaves out what a design rule
// cannot do without.
type DesignRuleIssue struct {
	// Path is the rule's file, relative to the design rules directory.
	Path string
	// NoInterface marks a rule that names no interface it is kept at, so it is
	// in no interface's list.
	NoInterface bool
	// NoName marks a rule with no name. The name is the rule itself, so
	// without one the file says nothing that can be kept.
	NoName bool
}

// DesignRules reads every design rule under designRulesDir and answers with
// how many it read and what they leave out.
func DesignRules(designRulesDir string) (checked int, issues []DesignRuleIssue, err error) {
	rules, err := parser.ParseAllDesignRules(designRulesDir)
	if err != nil {
		return 0, nil, err
	}
	for _, r := range rules {
		issue := DesignRuleIssue{Path: r.Key + ".yaml", NoInterface: len(r.Interfaces) == 0, NoName: r.Name == ""}
		if issue.NoInterface || issue.NoName {
			issues = append(issues, issue)
		}
	}
	return len(rules), issues, nil
}

// UnwrittenDesignRule is a rule of an example mapping that points at a design
// rule the repository does not hold.
type UnwrittenDesignRule struct {
	// Mapping is the mapping's file name, RuleID the rule's id in it, and Key
	// the design rule as the mapping wrote it.
	Mapping string
	RuleID  string
	Key     string
}

// DesignRuleRefs reads every example mapping and answers with the rules that
// point at a design rule when no such design rule is written. Closed rules
// are left alone: what they pointed at may be gone for good.
func DesignRuleRefs(mappingsDir, designRulesDir string) ([]UnwrittenDesignRule, error) {
	mappings, err := parser.ParseAllExampleMappings(mappingsDir)
	if err != nil {
		return nil, err
	}
	parser.ResolveAllDesignRules(mappings, designRulesDir)
	var unwritten []UnwrittenDesignRule
	for _, em := range mappings {
		for _, r := range em.Active().Rules {
			for _, ref := range r.DesignRules {
				if !ref.Found {
					unwritten = append(unwritten, UnwrittenDesignRule{Mapping: em.StoryKey.Value + ".yaml", RuleID: r.ID, Key: ref.Key})
				}
			}
		}
	}
	return unwritten, nil
}
