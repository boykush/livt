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
