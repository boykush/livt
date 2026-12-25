package lint

import (
	"github.com/boykush/livt/internal/parser"
)

// DesignRuleIssue is a design rule file livt reads past or reads short.
type DesignRuleIssue struct {
	// Path names the entry: "{interface}.yaml: {key}", or "{interface}.yaml:
	// entry {n}" for one that has no usable key.
	Path string
	// NoKey marks an entry livt reads past: it has no key, a key that is not
	// one path segment, or a key its file already used.
	NoKey bool
	// NoName marks a rule with no name. The name is what a board shows where
	// the rule is used, so without one it shows the key.
	NoName bool
	// NoPromises marks a rule with nothing the interface keeps true, so
	// nothing about it can be checked.
	NoPromises bool
}

// DesignRules reads every design rule under designRulesDir and answers with
// how many it read and what it read past or read short.
func DesignRules(designRulesDir string) (checked int, issues []DesignRuleIssue, err error) {
	stray, err := parser.DesignRulesWithoutKey(designRulesDir)
	if err != nil {
		return 0, nil, err
	}
	for _, name := range stray {
		issues = append(issues, DesignRuleIssue{Path: name, NoKey: true})
	}
	rules, err := parser.ParseAllDesignRules(designRulesDir)
	if err != nil {
		return 0, nil, err
	}
	for _, r := range rules {
		path := r.Interface + ".yaml: " + r.Key
		if r.Name == "" {
			issues = append(issues, DesignRuleIssue{Path: path, NoName: true})
		}
		if len(r.Promises) == 0 {
			issues = append(issues, DesignRuleIssue{Path: path, NoPromises: true})
		}
	}
	return len(rules), issues, nil
}
