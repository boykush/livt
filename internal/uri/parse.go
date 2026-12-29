package uri

// Kind names which of the livt repository's items a livt URI addresses.
type Kind string

const (
	KindMapping           Kind = "example mapping"
	KindRule              Kind = "rule"
	KindExample           Kind = "example"
	KindQuestion          Kind = "question"
	KindStoryMap          Kind = "story map"
	KindOpportunity       Kind = "opportunity"
	KindOpportunityCanvas Kind = "opportunity canvas"
	KindStory             Kind = "story"
	KindTerm              Kind = "ubiquitous language term"
	KindDesignRule        Kind = "design rule"
	KindDomainRule        Kind = "domain rule"
)

// Parsed is a livt URI taken apart. Only the fields its Kind addresses are set.
type Parsed struct {
	Kind           Kind
	StoryKey       string // mapping, rule, example, question, story
	RuleID         string // rule, example
	ExampleID      string // example
	QuestionID     string // question
	OpportunityKey string // opportunity, opportunity canvas, story map
	TermKey        string // term
	TermCtx        string // term, empty when the term holds across contexts
	DesignRuleKey  string // design rule
	DomainRuleKey  string // domain rule
}

// Parse recognises any livt URI shape. A caller that already knows which shape
// it expects — an MCP resource template bound to one handler — uses the
// per-kind parsers instead; Parse is for a URI arriving as free text, such as a
// CLI argument. The shapes are mutually exclusive, since ValidSegment rejects
// the extra segments a longer shape would leave behind.
func Parse(s string) (Parsed, bool) {
	for _, shape := range Shapes {
		if p, ok := shape.Parse(s); ok {
			return p, true
		}
	}
	return Parsed{}, false
}

// String rebuilds the URI from its parts.
func (p Parsed) String() string {
	switch p.Kind {
	case KindMapping:
		return Mapping(p.StoryKey)
	case KindRule:
		return Rule(p.StoryKey, p.RuleID)
	case KindExample:
		return Example(p.StoryKey, p.RuleID, p.ExampleID)
	case KindQuestion:
		return Question(p.StoryKey, p.QuestionID)
	case KindStoryMap:
		return StoryMap(p.OpportunityKey)
	case KindOpportunity:
		return Opportunity(p.OpportunityKey)
	case KindOpportunityCanvas:
		return OpportunityCanvas(p.OpportunityKey)
	case KindStory:
		return Story(p.StoryKey)
	case KindTerm:
		return Term(p.TermCtx, p.TermKey)
	case KindDesignRule:
		return DesignRule(p.DesignRuleKey)
	case KindDomainRule:
		return DomainRule(p.DomainRuleKey)
	}
	return ""
}

// Page is where the URI lands on the generated site, relative to the output
// root. Deployment stays out of it: a deployed URL is this path with the site
// root prefixed, which is what lets one livt repository be served from several places.
func (p Parsed) Page() string {
	for _, shape := range Shapes {
		// A kind lands in one place whichever of its forms addressed it.
		if shape.Kind == p.Kind {
			return shape.Page(p)
		}
	}
	return ""
}
