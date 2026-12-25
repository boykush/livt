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

// Index holds the domain rules the implementation repositories hold, one
// per key.
type Index struct {
	rules []domain.DomainRule
}

// NewIndex joins every repository's marks by key. A scan sees one
// repository, so this is the first place a rule named in one and pointed at
// from another becomes one rule — and the first place a key nobody named, or
// one named two ways, can be seen at all.
func NewIndex(reported []Reported) *Index {
	byKey := map[string]*domain.DomainRule{}
	var keys []string
	for _, report := range reported {
		for _, line := range report.Marks {
			rule, ok := byKey[line.Key]
			if !ok {
				rule = &domain.DomainRule{Key: line.Key}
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
			rule.Places = append(rule.Places, domain.DomainRulePlace{
				Automation: domain.Automation{Repo: report.Repo, Rev: report.Rev, File: line.File, Line: line.Line, URL: line.URL},
				Named:      line.Name != "",
			})
		}
	}
	sort.Strings(keys)
	rules := make([]domain.DomainRule, 0, len(keys))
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
func (i *Index) Rules() []domain.DomainRule {
	if i == nil {
		return nil
	}
	return i.rules
}

// Rule returns the rule with this key, when some report holds it.
func (i *Index) Rule(key string) (domain.DomainRule, bool) {
	if i == nil {
		return domain.DomainRule{}, false
	}
	for _, rule := range i.rules {
		if rule.Key == key {
			return rule, true
		}
	}
	return domain.DomainRule{}, false
}

// Attach gives each domain rule a mapping's rules name the names the reports
// hold for it. A key no report holds keeps no name: the reference is shown as
// written, since nothing here can tell a rule not yet reported from a
// mistyped key.
func (i *Index) Attach(em *domain.ExampleMapping) {
	if i == nil || em == nil {
		return
	}
	names := map[string][]string{}
	for _, rule := range i.rules {
		names[rule.Key] = rule.Names
	}
	for ri := range em.Rules {
		refs := em.Rules[ri].DomainRules
		for di := range refs {
			refs[di].Names = names[refs[di].Key]
		}
	}
}

// For returns the rules that point at this term. A rule that
// points at no term answers for none: it belongs to no concept, and is found
// in the list of them all.
func (i *Index) For(termURI string) []domain.DomainRule {
	if i == nil {
		return nil
	}
	var rules []domain.DomainRule
	for _, rule := range i.rules {
		if contains(rule.Terms, termURI) {
			rules = append(rules, rule)
		}
	}
	return rules
}
