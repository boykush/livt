package codification

import (
	"sort"

	"github.com/boykush/livt/internal/domain"
)

// Reported is one implementation repository's marks, as its report holds
// them: whose lines they are, and at which revision they were read.
type Reported struct {
	Repo  string
	Rev   string
	Marks []Mark
}

// Index holds the ubiquitous rules the implementation repositories hold, one
// per key.
type Index struct {
	rules []domain.UbiquitousRule
}

// NewIndex joins every repository's marks by key. A scan sees one
// repository, so this is the first place a rule named in one and pointed at
// from another becomes one rule — and the first place a key nobody named, or
// one named two ways, can be seen at all.
func NewIndex(reported []Reported) *Index {
	byKey := map[string]*domain.UbiquitousRule{}
	var keys []string
	for _, report := range reported {
		for _, line := range report.Marks {
			rule, ok := byKey[line.Key]
			if !ok {
				rule = &domain.UbiquitousRule{Key: line.Key}
				byKey[line.Key] = rule
				keys = append(keys, line.Key)
			}
			if line.Name != "" && !contains(rule.Names, line.Name) {
				rule.Names = append(rule.Names, line.Name)
			}
			for _, term := range line.Terms {
				if !contains(rule.Terms, term) {
					rule.Terms = append(rule.Terms, term)
				}
			}
			rule.Places = append(rule.Places, domain.UbiquitousRulePlace{
				Automation: domain.Automation{Repo: report.Repo, Rev: report.Rev, File: line.File, Line: line.Line, URL: line.URL},
				Named:      line.Name != "",
			})
		}
	}
	sort.Strings(keys)
	rules := make([]domain.UbiquitousRule, 0, len(keys))
	for _, key := range keys {
		rule := byKey[key]
		sort.Strings(rule.Terms)
		// The naming line is where a reader goes to read the rule, so it
		// leads; the rest keep the order the reports gave them.
		sort.SliceStable(rule.Places, func(i, j int) bool { return rule.Places[i].Named && !rule.Places[j].Named })
		rules = append(rules, *rule)
	}
	return &Index{rules: rules}
}

func contains(values []string, v string) bool {
	for _, value := range values {
		if value == v {
			return true
		}
	}
	return false
}

// Rules are the rules the implementation repositories hold, one per
// key, in key order.
func (i *Index) Rules() []domain.UbiquitousRule {
	if i == nil {
		return nil
	}
	return i.rules
}

// For returns the rules that point at this term. A rule that
// points at no term answers for none: it belongs to no concept, and is found
// in the list of them all.
func (i *Index) For(termURI string) []domain.UbiquitousRule {
	if i == nil {
		return nil
	}
	var rules []domain.UbiquitousRule
	for _, rule := range i.rules {
		if contains(rule.Terms, termURI) {
			rules = append(rules, rule)
		}
	}
	return rules
}
