package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/boykush/livt/internal/domain"
	"gopkg.in/yaml.v3"
)

type exampleMappingYAML struct {
	Name       string         `yaml:"name"`
	Rules      []ruleYAML     `yaml:"rules"`
	Questions  []questionYAML `yaml:"questions"`
	Ubiquitous []string       `yaml:"ubiquitous"`
}

type ruleYAML struct {
	ID       string        `yaml:"id"`
	Name     string        `yaml:"name"`
	Examples []exampleYAML `yaml:"examples"`
	Issues   []string      `yaml:"issues"`
	// DecisionMakers is kept as written. A forge mention is the expected
	// spelling, but a check here would have livt deciding who exists.
	DecisionMakers []string `yaml:"decision_makers"`
	// Status reads as an ADR's does: proposed while the rule awaits agreement,
	// accepted once it has it, rejected or retired once it has closed. Omitted
	// means accepted, and it is the whole of a rule's standing: nothing else
	// closes a rule.
	Status string `yaml:"status"`
	// SupersededBy carries the retirement's other half: what replaced it.
	// It is livt URIs rather than bare ids so a successor in another mapping is
	// sayable, and it is a list so a rule that split into two can name both.
	SupersededBy []string `yaml:"superseded_by"`
	// DomainRules names, by key, the domain rules the rule stands on. Keys
	// and never names: the name is written once, in the implementation.
	DomainRules []string `yaml:"domain_rules"`
	// DesignRule names, by key, the design rule that says what this rule
	// says. The rule then writes no name of its own.
	DesignRule string `yaml:"design_rule"`
}

// designRule reads the design rule a rule takes its name from, and the name
// the rule goes by until that design rule is looked up: the key as written.
// Both a name and a design rule is refused rather than one being dropped in
// silence: the name is written once, on the design rule, and a second wording
// here would be the copy the reference is there to avoid.
func (r ruleYAML) designRule() (name string, ref *domain.DesignRuleRef, err error) {
	if r.DesignRule == "" {
		if strings.TrimSpace(r.Name) == "" {
			return "", nil, fmt.Errorf("rule %q: has neither name nor design_rule; a rule says what it is with one of them", r.ID)
		}
		return r.Name, nil, nil
	}
	if r.Name != "" {
		return "", nil, fmt.Errorf("rule %q: has both name and design_rule; the name is written on the design rule only", r.ID)
	}
	return r.DesignRule, &domain.DesignRuleRef{Key: r.DesignRule}, nil
}

// ResolveDesignRules gives each rule that points at a design rule that design
// rule's name. One the directory does not hold keeps the key as its name and
// stays marked not found, so a board can show it as written instead of failing
// on a file that may arrive in the next commit.
func ResolveDesignRules(em *domain.ExampleMapping, designRulesDir string) {
	if em == nil || designRulesDir == "" {
		return
	}
	for i := range em.Rules {
		r := &em.Rules[i]
		if r.DesignRule == nil {
			continue
		}
		dr, err := ParseDesignRule(designRulesDir, r.DesignRule.Key)
		if err != nil {
			continue
		}
		// Resolved into a copy: the reference may be shared with another view
		// of the same mapping.
		ref := *r.DesignRule
		ref.Found = true
		r.DesignRule = &ref
		if dr.Name != "" {
			r.Name = dr.Name
		}
	}
}

// ResolveAllDesignRules resolves every mapping's rules, as ResolveDesignRules
// does for one.
func ResolveAllDesignRules(mappings []*domain.ExampleMapping, designRulesDir string) {
	for _, em := range mappings {
		ResolveDesignRules(em, designRulesDir)
	}
}

// domainRules turns the keys into references, each key once and in the
// order written.
func (r ruleYAML) domainRules() []domain.DomainRuleRef {
	var refs []domain.DomainRuleRef
	seen := map[string]bool{}
	for _, key := range r.DomainRules {
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		refs = append(refs, domain.DomainRuleRef{Key: key})
	}
	return refs
}

// status reads the rule's status, defaulting an omitted one. An unknown
// value fails the parse: read as the default, a mistyped "proposed" would put
// an unagreed rule on the board as agreed, with nothing there to say so.
func (r ruleYAML) status() (domain.RuleStatus, error) {
	status := domain.RuleStatusDefault
	if r.Status != "" {
		status = domain.RuleStatus(r.Status)
		if !status.Valid() {
			return "", fmt.Errorf("rule %q: unknown status %q (supported: %s)", r.ID, r.Status, domain.RuleStatusList())
		}
	}
	return status, nil
}

type exampleYAML struct {
	ID           string   `yaml:"id"`
	Name         string   `yaml:"name"`
	Retired      bool     `yaml:"retired"`
	SupersededBy []string `yaml:"superseded_by"`
}

type questionYAML struct {
	ID           string   `yaml:"id"`
	Text         string   `yaml:"text"`
	Retired      bool     `yaml:"retired"`
	SupersededBy []string `yaml:"superseded_by"`
}

func ParseExampleMapping(path string) (*domain.ExampleMapping, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw exampleMappingYAML
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	storyKey := domain.StoryKey{Value: strings.TrimSuffix(filepath.Base(path), ".yaml")}

	var rules []domain.Rule
	for _, r := range raw.Rules {
		status, err := r.status()
		if err != nil {
			return nil, err
		}
		var examples []domain.Example
		for _, ex := range r.Examples {
			examples = append(examples, domain.Example{ID: ex.ID, Name: ex.Name, Retired: ex.Retired, SupersededBy: ex.SupersededBy})
		}
		name, designRule, err := r.designRule()
		if err != nil {
			return nil, err
		}
		rules = append(rules, domain.Rule{ID: r.ID, Name: name, DesignRule: designRule, Examples: examples, Status: status, DecisionMakers: r.DecisionMakers, Issues: r.Issues, SupersededBy: r.SupersededBy, DomainRules: r.domainRules()})
	}

	var questions []domain.Question
	for _, q := range raw.Questions {
		questions = append(questions, domain.Question{ID: q.ID, Text: q.Text, Retired: q.Retired, SupersededBy: q.SupersededBy})
	}

	return &domain.ExampleMapping{
		StoryKey:   storyKey,
		Name:       raw.Name,
		Rules:      rules,
		Questions:  questions,
		Ubiquitous: raw.Ubiquitous,
	}, nil
}

func ParseAllExampleMappings(mappingsDir string) ([]*domain.ExampleMapping, error) {
	files, err := filepath.Glob(filepath.Join(mappingsDir, "*.yaml"))
	if err != nil {
		return nil, err
	}

	var mappings []*domain.ExampleMapping
	for _, f := range files {
		em, err := ParseExampleMapping(f)
		if err != nil {
			return nil, err
		}
		mappings = append(mappings, em)
	}

	return mappings, nil
}
