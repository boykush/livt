package uri

// Shape is one form a livt URI takes, together with what every form owes: a
// way to read a URI of that form, and where it lands on the generated site.
// The two are fields of one value so that a form cannot be added with only
// one of them, and every surface that publishes livt URIs takes its list from
// Shapes rather than keeping its own.
type Shape struct {
	// Template is the form in RFC 6570, as the MCP server advertises it.
	Template string
	// Kind is what a URI of this form addresses. Two forms may share a kind:
	// a term is one kind, with or without a context.
	Kind  Kind
	parse func(string) (Parsed, bool)
	page  func(Parsed) string
}

// Parse takes apart a URI of this form, and refuses any other.
func (s Shape) Parse(raw string) (Parsed, bool) {
	return s.parse(raw)
}

// Page is where a URI of this form lands on the generated site, relative to
// the output root.
func (s Shape) Page(p Parsed) string {
	return s.page(p)
}

// Shapes is every form a livt URI can take. The MCP server registers a
// resource for each from this list, and the site's landing places are derived
// here, so neither keeps a list of its own. That a URI is in fact read over
// MCP and has its place on a built site is for each of those to keep: their
// tests walk this list.
var Shapes = []Shape{
	{
		Template: OpportunityTemplate, Kind: KindOpportunity,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseOpportunity(s)
			return Parsed{Kind: KindOpportunity, OpportunityKey: key}, ok
		},
		page: func(p Parsed) string { return OpportunityPage(p.OpportunityKey) },
	},
	{
		Template: OpportunityCanvasTemplate, Kind: KindOpportunityCanvas,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseOpportunityCanvas(s)
			return Parsed{Kind: KindOpportunityCanvas, OpportunityKey: key}, ok
		},
		page: func(p Parsed) string { return OpportunityCanvasPage(p.OpportunityKey) },
	},
	{
		Template: MappingTemplate, Kind: KindMapping,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseMapping(s)
			return Parsed{Kind: KindMapping, StoryKey: key}, ok
		},
		page: func(p Parsed) string { return MappingPage(p.StoryKey) },
	},
	{
		Template: RuleTemplate, Kind: KindRule,
		parse: func(s string) (Parsed, bool) {
			key, ruleID, ok := ParseRule(s)
			return Parsed{Kind: KindRule, StoryKey: key, RuleID: ruleID}, ok
		},
		page: func(p Parsed) string { return RulePage(p.StoryKey, p.RuleID) },
	},
	{
		Template: ExampleTemplate, Kind: KindExample,
		parse: func(s string) (Parsed, bool) {
			key, ruleID, exampleID, ok := ParseExample(s)
			return Parsed{Kind: KindExample, StoryKey: key, RuleID: ruleID, ExampleID: exampleID}, ok
		},
		page: func(p Parsed) string { return ExamplePage(p.StoryKey, p.RuleID, p.ExampleID) },
	},
	{
		Template: QuestionTemplate, Kind: KindQuestion,
		parse: func(s string) (Parsed, bool) {
			key, questionID, ok := ParseQuestion(s)
			return Parsed{Kind: KindQuestion, StoryKey: key, QuestionID: questionID}, ok
		},
		page: func(p Parsed) string { return QuestionPage(p.StoryKey, p.QuestionID) },
	},
	{
		Template: StoryMapTemplate, Kind: KindStoryMap,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseStoryMap(s)
			return Parsed{Kind: KindStoryMap, OpportunityKey: key}, ok
		},
		page: func(p Parsed) string { return StoryMapPage(p.OpportunityKey) },
	},
	{
		Template: StoryTemplate, Kind: KindStory,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseStory(s)
			return Parsed{Kind: KindStory, StoryKey: key}, ok
		},
		page: func(p Parsed) string { return StoryPage(p.StoryKey) },
	},
	{
		Template: TermTemplate, Kind: KindTerm,
		parse: func(s string) (Parsed, bool) {
			ctx, key, ok := ParseTerm(s)
			return Parsed{Kind: KindTerm, TermKey: key}, ok && ctx == ""
		},
		page: termPage,
	},
	{
		Template: ScopedTermTemplate, Kind: KindTerm,
		parse: func(s string) (Parsed, bool) {
			ctx, key, ok := ParseTerm(s)
			return Parsed{Kind: KindTerm, TermKey: key, TermCtx: ctx}, ok && ctx != ""
		},
		page: termPage,
	},
	{
		Template: DesignRuleTemplate, Kind: KindDesignRule,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseDesignRule(s)
			return Parsed{Kind: KindDesignRule, DesignRuleKey: key}, ok
		},
		page: func(p Parsed) string { return DesignRulePage(p.DesignRuleKey) },
	},
	{
		Template: DomainRuleTemplate, Kind: KindDomainRule,
		parse: func(s string) (Parsed, bool) {
			key, ok := ParseDomainRule(s)
			return Parsed{Kind: KindDomainRule, DomainRuleKey: key}, ok
		},
		page: func(p Parsed) string { return DomainRulePage(p.DomainRuleKey) },
	},
}

func termPage(p Parsed) string { return TermPage(p.TermCtx, p.TermKey) }

// Templates lists every shape a livt URI can take, so a caller can show the
// full set without restating it.
var Templates = templates()

func templates() []string {
	out := make([]string, 0, len(Shapes))
	for _, s := range Shapes {
		out = append(out, s.Template)
	}
	return out
}
