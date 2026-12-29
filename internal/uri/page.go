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

// DesignRulesPage is the page every design rule is on.
const DesignRulesPage = "design-rules.html"

// DesignRulePage is where DesignRule lands: the rule's place on the page that
// lists the design rules, whose id there is the rule's key.
func DesignRulePage(key string) string {
	return DesignRulesPage + "#" + key
}

// DomainRulePage is where DomainRule lands: a page that leads to the rule's place
// on the page of its term. The URI does not say which term that is, and the
// implementation can come to point the rule at another, so what is shared is
// this page and not the place.
func DomainRulePage(key string) string {
	return "domain-rule/" + key + ".html"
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

// BoardPage is the board of one opportunity, with everything made for it as
// frames. It is no livt URI's page: each frame's own is.
func BoardPage(opportunityKey string) string {
	return "board/" + opportunityKey + ".html"
}

// SharedBoardPage is the board of what has no opportunity. It has a directory of
// its own, so that no opportunity's key can take its place.
const SharedBoardPage = "other-board/index.html"

// FrameAnchor is the id of a frame on a board: the canvas or story map filed
// under an opportunity's key, or the example mapping under a story's.
func FrameAnchor(kind Kind, key string) string {
	switch kind {
	case KindOpportunityCanvas:
		return "frame-canvas-" + key
	case KindStoryMap:
		return "frame-map-" + key
	default:
		return "frame-mapping-" + key
	}
}

// BoardAnchor is the id of a point on the board that frames it: a canvas, story
// map or mapping is a frame, and what is on a mapping lies inside its frame. The
// frame comes first because two mappings on one board may each have an R-01. It is
// empty for a point no board frames.
func BoardAnchor(p Parsed) string {
	switch p.Kind {
	case KindOpportunityCanvas, KindStoryMap:
		return FrameAnchor(p.Kind, p.OpportunityKey)
	case KindMapping:
		return FrameAnchor(p.Kind, p.StoryKey)
	case KindRule:
		return FrameAnchor(KindMapping, p.StoryKey) + "-" + RuleAnchor(p.RuleID)
	case KindExample:
		return FrameAnchor(KindMapping, p.StoryKey) + "-" + ExampleAnchor(p.RuleID, p.ExampleID)
	case KindQuestion:
		return FrameAnchor(KindMapping, p.StoryKey) + "-" + QuestionAnchor(p.QuestionID)
	}
	return ""
}
