package domain

type Rule struct {
	ID       string
	Name     string
	Examples []Example
	// Status is where the rule stands: agreed, awaiting agreement, or closed
	// one of the two ways. The zero value is accepted, as every rule written
	// before the field was; Proposed is what the surfaces branch on.
	Status RuleStatus
	// DecisionMakers are the people whose agreement the rule needs, as the
	// forge mentions they were written as. livt carries the strings and reads
	// nothing into them: what counts as their agreement is decided elsewhere.
	DecisionMakers []string
	// Issues are the rule's automation Issue URLs on implementation repos.
	// The livt repository records the links; their state lives at the URL target.
	Issues []string
	// Automations are the tests that cite this rule. Derived from the
	// collected reports, never written in the mapping: a rule and its
	// examples are cited separately and neither answers for the other.
	Automations []Automation
	// SupersededBy names what took a closed rule's place, as livt URIs, so a
	// reference landing on it can go forward. Only the pointer is structured:
	// why the rule closed belongs to the commit that closed it, and a copy of
	// that reasoning here would drift from it. Absent means nothing replaced
	// it.
	SupersededBy []string
	// DomainRules are the domain rules this rule stands on, named by key as
	// the mapping writes them. They are premises: the rule neither decides
	// them nor restates them, and its own examples say only what the story
	// adds on top.
	DomainRules []DomainRuleRef
	// DesignRule is the design rule that says what this rule says, when the
	// mapping points at one instead of writing a name of its own. Name is then
	// the design rule's, read from where it is written and never copied into
	// the mapping; the id, the examples and everything else stay this story's.
	DesignRule *DesignRuleRef
}

// DesignRuleRef names, by key, the design rule a rule of an example mapping
// takes its name from. Found says whether the livt repository holds that
// design rule: until it is looked up, and when it is not there, the rule's
// name is the key as written.
type DesignRuleRef struct {
	Key   string
	Found bool
}

// DomainRuleRef names a domain rule from a rule of an example mapping. Key is
// what the mapping wrote. Names are what the implementation repositories'
// reports call that rule, filled when the reports are read: none means no
// report holds the key yet, and the reference stays as written rather than
// failing, since a report arrives later than the code it describes.
type DomainRuleRef struct {
	Key   string
	Names []string
}

// Automated reports whether any test cites the rule itself. Examples are
// asked separately: deriving one from the other would be an inference, and
// the test author already said which they meant.
//
// livt:domain-rule rule-is-automated-when-a-test-cites-it "ルールが自動化済みかは、それを引用しているテストがあるかで決まる" livt://ubiquitous/bdd/automation
func (r Rule) Automated() bool { return len(r.Automations) > 0 }

// NamedByDesignRule reports whether the rule takes its name from a design
// rule instead of carrying one of its own.
func (r Rule) NamedByDesignRule() bool { return r.DesignRule != nil }

// Proposed reports whether the rule is still waiting to be agreed — the one
// standing the board, the Tasks page and the sidebar counts all branch on.
func (r Rule) Proposed() bool {
	return r.Status.OrDefault() == RuleProposed
}
