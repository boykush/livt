package uri

// Where each livt URI lands on the generated site: a path relative to the
// output root, plus the in-page anchor for the points that live on a board.
// The deployment URL is prefixed onto these only at render time, so neither the
// livt repository nor this package knows where the site is deployed. Deriving it here
// keeps the anchors the SSG writes and the URLs the CLI resolves in one piece.

// MappingPage is where Mapping lands.
func MappingPage(storyKey string) string {
	return "mapping/" + storyKey + ".html"
}

// RulePage is where Rule lands: its sticky on the story's board.
func RulePage(storyKey, ruleID string) string {
	return MappingPage(storyKey) + "#" + RuleAnchor(ruleID)
}

// ExamplePage is where Example lands.
func ExamplePage(storyKey, ruleID, exampleID string) string {
	return MappingPage(storyKey) + "#" + ExampleAnchor(ruleID, exampleID)
}

// QuestionPage is where Question lands.
func QuestionPage(storyKey, questionID string) string {
	return MappingPage(storyKey) + "#" + QuestionAnchor(questionID)
}

// OpportunityPage is where Opportunity lands.
func OpportunityPage(opportunityKey string) string {
	return "opportunity/" + opportunityKey + ".html"
}

// OpportunityProgressPage is where an opportunity's progress lands. It gets a
// page of its own rather than a section on the opportunity's, the same split
// the canvas makes and for the same reason: the opportunity's page states what
// the opportunity is, which does not change between two visits, and the
// progress is the part that does. The opportunity's page is the way in.
func OpportunityProgressPage(opportunityKey string) string {
	return "opportunity-progress/" + opportunityKey + ".html"
}

// OpportunityCanvasPage is where OpportunityCanvas lands. The canvas gets a
// page of its own rather than a section on the opportunity's, so it can be
// linked, previewed, and read as the board it is — the same split the story
// and its example mapping already make.
func OpportunityCanvasPage(opportunityKey string) string {
	return "opportunity-canvas/" + opportunityKey + ".html"
}

// StoryPage is where Story lands.
func StoryPage(storyKey string) string {
	return "story/" + storyKey + ".html"
}

// StoryMapPage is where StoryMap lands.
func StoryMapPage(opportunityKey string) string {
	return "story-map/" + opportunityKey + ".html"
}

// TermPage is where Term lands: the term's own page. A context is a directory
// here as it is in the livt repository, so one key under two contexts gives two
// pages. The directory is term/ and not ubiquitous/, because a build empties
// the directories it writes, and one that writes into the livt repository's
// root would empty the definitions themselves.
func TermPage(ctx, termKey string) string {
	return "term/" + TermRef(ctx, termKey) + ".html"
}

// DesignRulesPage is the page every design rule is on, gathered by interface.
const DesignRulesPage = "design-rules.html"

// DesignRulePage is where DesignRule lands: the rule's place on the page that
// lists the design rules by interface.
func DesignRulePage(iface, key string) string {
	return DesignRulesPage + "#" + DesignRuleAnchor(iface, key)
}

// DesignRuleAnchor is the id of a design rule on that page. It is the rule's
// reference verbatim, interface included, as a term's row is: one key under
// two interfaces is two rules on the same page.
func DesignRuleAnchor(iface, key string) string {
	return DesignRuleRef(iface, key)
}

// TermAnchor is the id of a term's row in the glossary table. The term's livt
// URI lands on its page, not here; the row keeps its anchor for the links
// shared before a term had a page. It is the term's reference verbatim,
// separator included: joining a context to a key with anything kebab-case can
// hold would let a scoped term collide with a context-free one whose key reads
// the same joined up.
func TermAnchor(ctx, termKey string) string {
	return TermRef(ctx, termKey)
}

// RuleAnchor is the id of a rule's sticky on its board.
func RuleAnchor(ruleID string) string {
	return "rule-" + ruleID
}

// ExampleAnchor is the id of an example's sticky. The rule is part of it for
// the same reason it is part of the URI: example ids are numbered within their
// rule, so one board holds an EX-01 under every rule.
func ExampleAnchor(ruleID, exampleID string) string {
	return RuleAnchor(ruleID) + "-example-" + exampleID
}

// QuestionAnchor is the id of a question's sticky.
func QuestionAnchor(questionID string) string {
	return "question-" + questionID
}

// StoryCardAnchor is the id of a story's card on a story map. A story's own
// livt URI lands on its page, not here, so this anchor serves only the links
// the site itself draws: the one shared from the board, and the story page's
// way back to its card.
func StoryCardAnchor(storyKey string) string {
	return "story-" + storyKey
}
