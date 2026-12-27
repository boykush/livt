package i18n

// en is the reference catalog: every other language is checked against its key
// set, so a message added here is a translation owed everywhere else.
var en = Catalog{
	// The <html lang> attribute of every page.
	"lang.code": "en",

	// The way back from a page: to a list, which says it is one, or to the
	// opportunity a board belongs to, whose name follows.
	"back.board":         "Board: ",
	"back.boards":        "All boards",
	"back.stories":       "All stories",
	"back.opportunities": "All opportunities",
	"back.ubiquitous":    "All ubiquitous language",
	"back.opportunity":   "Opportunity: ",

	// A board: one surface with several frames on it.
	"nav.boards":      "Boards",
	"label.board":     "Board",
	"board.other":     "Other board",
	"board.own-page":  "On its own page",
	"board.open-page": "Open its page",
	"board.legend":    "Legend",
	"board.tools":     "Board tools",
	"board.whole":     "Whole board",
	"board.zoom-out":  "Zoom out",
	"board.zoom-in":   "Zoom in",
	"board.actual":    "Actual size",
	"page.moved":      "This page has moved.",

	// The home page and the search on it, which is also a window over any other
	// page.
	"nav.home":               "Home",
	"nav.search":             "Search",
	"search.title":           "Search livt",
	"search.clear":           "Clear",
	"search.results":         "Results",
	"search.total":           "%d results",
	"search.kind":            "Kind",
	"search.more":            "Show more",
	"search.none":            "Nothing found for “%s”",
	"search.none-hint":       "Try another word, or a shorter one.",
	"search.failed":          "The search could not be read. Reload the page to try again.",
	"search.choose":          "choose",
	"search.open":            "open",
	"search.close":           "close",
	"search.all":             "See all %d on the home page",
	"search.of-term":         "Term: ",
	"search.of-rule":         "Rule: ",
	"label.domain-rule":      "Domain rule",
	"label.provisional-rule": "Provisional rule",

	"nav.example-mappings":    "Example Mappings",
	"nav.story-maps":          "Story Maps",
	"nav.stories":             "Stories",
	"nav.ubiquitous":          "Ubiquitous Language",
	"nav.tasks":               "Tasks",
	"nav.design-rules":        "Design Rules",
	"label.interface":         "Interface",
	"empty.design-rules":      "No design rules found.",
	"design-rules.references": "Referred to from",
	"design-rules.rules":      "Rules of example mappings that point at this rule",
	"nav.diff":                "Diff",

	// What this build was made from. Not a nav entry beside the resource
	// types: none of it is a decision or a view of one, and the sidebar carries it
	// at the foot, where a version is carried.
	"build.title":        "Build",
	"build.livt":         "livt",
	"build.spec":         "Revision",
	"build.built":        "Built",
	"build.unknown":      "unknown",
	"build.reports":      "Automation reports read",
	"build.reports-lead": "The automation the boards show is derived from these.",
	"build.repo":         "Implementation repository",
	"build.rev":          "Revision",
	"build.collected":    "Collected",
	"build.citations":    "Citations",
	"build.empty":        "No report has been collected.",
	"build.empty-hint":   "Until an implementation repository sends what it scanned, the boards say nothing about automation.",

	// Sticky kinds, shared by the board legends, the filter bars and the
	// chips — one word each, so the same key serves wherever it appears.
	"label.story":                 "Story",
	"label.rule":                  "Rule",
	"label.rules":                 "Rules",
	"label.example":               "Example",
	"label.examples":              "Examples",
	"mapping.arrows":              "Arrows from design rules and domain rules to the rules that point at them",
	"mapping.design-rules":        "Design rules this rule rests on",
	"mapping.design-rule":         "Design rule",
	"mapping.design-rule.unknown": "This design rule is not written yet",
	"mapping.domain-rules":        "Domain rules this rule stands on",
	"mapping.domain-rule.unknown": "No report holds this domain rule yet",
	"label.question":              "Question",
	"label.questions":             "Questions",
	"label.opportunity":           "Opportunity",
	"label.activity":              "Activity",
	"label.step":                  "User Task",
	"label.context":               "Context",
	"label.example-mapping":       "Example Mapping",

	"filter.all": "All",
	// The button at the end of a filter that opens the values past its limit.
	"filter.more": "%d more",

	"badge.copy-link": "Copy link",
	"badge.copied":    "✓ Copied",

	"empty.boards":  "No boards yet.",
	"empty.stories": "No stories found.",
	"empty.terms":   "No terms found.",

	"tasks.questions":                "Open Questions",
	"tasks.questions-hint":           "closed by a conversation",
	"tasks.questions-empty":          "No open questions.",
	"tasks.questions-empty-filtered": "No open questions for this opportunity.",
	"tasks.proposed":                 "Provisional Rules",
	"tasks.proposed-hint":            "closed by agreement",
	"tasks.proposed-empty":           "No provisional rules.",
	"tasks.proposed-empty-filtered":  "No provisional rules for this opportunity.",
	"tasks.rules":                    "Un-automated Rules",
	"tasks.rules-hint":               "closed by a test",
	"tasks.rules-empty":              "Every accepted rule is automated.",
	"tasks.rules-empty-filtered":     "Every accepted rule for this opportunity is automated.",

	// The diff between two revisions. The three statuses serve twice over: as
	// the count chips in the header, and as the badge on each entry.
	"diff.added":        "Added",
	"diff.changed":      "Changed",
	"diff.withdrawn":    "Withdrawn",
	"diff.working-tree": "working tree",
	"diff.empty":        "Nothing changed between these revisions.",

	// What livt itself names on a changed item. The livt repository's own words
	// — a frontmatter key, a story's name — are carried through as written.
	"diff.before":      "Before",
	"diff.after":       "After",
	"diff.none":        "None",
	"diff.no-page":     "No page — it is no longer in the repository",
	"diff.prev":        "Previous change",
	"diff.next":        "Next change",
	"diff.changes":     "Changes",
	"diff.mapping-own": "Name and ubiquitous language",
	"diff.fold":        "%d unchanged lines",
	"diff.comment":     "Comment on GitHub",

	"diff.gone":                 "gone from here",
	"diff.field.status":         "Status",
	"diff.field.issue":          "Automation issue",
	"diff.field.decision-maker": "Decision-maker",
	"diff.field.domain-rule":    "Domain rule it stands on",
	"diff.field.superseded-by":  "Superseded by",
	"diff.field.retired":        "Retired",
	"diff.field.release":        "Release",

	// A rule's status as a word. "accepted" is how the file spells it, not how
	// the rule is read.
	"diff.status.proposed": "Proposed",
	"diff.status.accepted": "Agreed",
	"diff.status.rejected": "Rejected",
	"diff.status.retired":  "Retired",

	"glossary.term":       "Term",
	"glossary.key":        "Key",
	"glossary.definition": "Definition",

	"term.rules":           "Domain rules",
	"term.rules.lead":      "Rules the domain code itself promises. They live in the implementation and are read from it; nothing here is decided in the livt repository.",
	"term.rule.unnamed":    "No line names this rule yet",
	"term.rule.named-here": "named here",
	"term.rule.standing":   "Rules that stand on it",
	"term.boards":          "Boards that use it",
	"term.boards-empty":    "No board uses this term yet.",

	"story.metadata":    "Metadata",
	"story.related":     "Related",
	"story.description": "Description",

	"mapping.automated-legend": "Automated by a test",
	"mapping.automated-title":  "Automated by tests",
	"mapping.proposed-badge":   "provisional",
	"mapping.proposed-title":   "A rule not yet agreed",
	"nav.opportunities":        "Opportunities",

	"label.story-map":            "Story Map",
	"label.opportunity-canvas":   "Opportunity Canvas",
	"label.opportunity-progress": "Dashboard",

	"empty.opportunities": "No opportunities yet.",

	"opportunity.opportunity": "Opportunity",

	// The opportunity's progress. Discovery and automation are named separately
	// because they are separate axes: rules can be fully automated over a third
	// of the stories, and one combined figure would read as nearly done.
	"opportunity.coverage":          "Rules automated",
	"opportunity.unscoped-release":  "No release",
	"opportunity.progress-hint":     "how far this opportunity has been taken",
	"opportunity.mapped-stories":    "Stories through an example mapping",
	"opportunity.stories":           "Stories",
	"opportunity.unmapped":          "No example mapping yet",
	"opportunity.open-questions":    "Open questions",
	"opportunity.proposed-rules":    "Provisional rules",
	"opportunity.automated-rules":   "Automated rules",
	"opportunity.unautomated-rules": "Un-automated rules",
	// The dashboard's two groups, named by the way their counts move: a
	// burn-up climbs to the whole, a burn-down falls to zero. A fraction alone
	// does not say which, and the two look alike while meaning the opposite.
	"opportunity.burn-up":        "Burn-up",
	"opportunity.burn-up-hint":   "counts that climb to the whole",
	"opportunity.burn-down":      "Burn-down",
	"opportunity.burn-down-hint": "counts that fall to zero",

	// The canvas's three zones, and the ten boxes keyed by domain.CanvasBox.Key.
	// A prompt is the question the box asks: the heading alone does not say what
	// belongs in it, which is the whole reason Patton prints both.
	"canvas.zone.facts":    "Verifiable facts",
	"canvas.zone.solution": "Solution",
	"canvas.zone.value":    "Assumptions about value",
	"canvas.empty-box":     "Not filled in yet",

	"canvas.solution-ideas":             "Solution Idea",
	"canvas.solution-ideas.prompt":      "List a specific product, feature, or enhancement idea.",
	"canvas.problems":                   "Problems",
	"canvas.problems.prompt":            "What problems do prospective users and customers have today that your solution addresses?",
	"canvas.users-and-customers":        "Customers & Users",
	"canvas.users-and-customers.prompt": "What types of users and customers have the challenges your solution addresses?",
	"canvas.solutions-today":            "Solutions Today",
	"canvas.solutions-today.prompt":     "How do users address their problems today?",
	"canvas.business-challenges":        "Business Challenges",
	"canvas.business-challenges.prompt": "How do these users' and customers' challenges impact your business?",
	"canvas.user-value":                 "What Will Users Do To Get Value?",
	"canvas.user-value.prompt":          "If your target audience has your solution, what will they do?",
	"canvas.user-metrics":               "Metrics",
	"canvas.user-metrics.prompt":        "Given the story of what they do to get value, what could you measure that would show they actually did that?",
	"canvas.adoption-strategy":          "Adoption Strategy",
	"canvas.adoption-strategy.prompt":   "How will customers and users discover, learn to use, and adopt your solution?",
	"canvas.business-impact":            "Business Impact",
	"canvas.business-impact.prompt":     "What business performance metrics will be affected by the success of this solution?",
	"canvas.budget":                     "Budget",
	"canvas.budget.prompt":              "How much money or team time would you budget to solve this problem and achieve this outcome?",
}
