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
