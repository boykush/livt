package mcp

import (
	"github.com/boykush/livt/internal/designref"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

// versioned is embedded in every tool and resource payload so each result
// records the livt repository version it reflects. Its json field is promoted to the top
// level of the result.
type versioned struct {
	SpecVersion string `json:"spec_version"`
}

// --- list_opportunities tool ---

type listOpportunitiesInput struct{}

type listOpportunitiesOutput struct {
	versioned
	Opportunities []opportunitySummaryJSON `json:"opportunities"`
}

// opportunitySummaryJSON is one row of the opportunity listing. CanvasURI and
// StoryMap are what say how far the opportunity has been taken: a canvas means
// it was thought through, a story map means it was taken on. Both are omitted
// when absent, so the gap is legible rather than reported as an empty thing.
type opportunitySummaryJSON struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// URI is the opportunity's own resource (livt://opportunity/{key}).
	URI       string `json:"uri"`
	CanvasURI string `json:"canvas_uri,omitempty"`
	// Statement is the opportunity's body: whose problem, and what the business
	// gets from solving it.
	Statement string `json:"statement,omitempty"`
	// StoryMap is the one map drawn for the opportunity, filed under its key.
	StoryMap *storyMapSummaryJSON `json:"story_map,omitempty"`
}

// --- list_stories tool ---

type listStoriesInput struct {
	// Opportunity narrows the list to the stories on one opportunity's map,
	// matched by key: the key is what list_opportunities hands out, and it names
	// the opportunity whether or not a file describes it. Unknown keys yield an
	// empty list.
	Opportunity string `json:"opportunity,omitempty" jsonschema:"Keep only stories on this opportunity, matched exactly against its key as list_opportunities hands it out — the key of the story map mapped for it. Unknown keys yield an empty list; omit to list every story."`
}

type listStoriesOutput struct {
	versioned
	Stories []storySummaryJSON `json:"stories"`
}

type storySummaryJSON struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// URI is the story's own resource (livt://story/{key}): its name, body, and
	// frontmatter meta. Always present, since listed stories come from files.
	URI string `json:"uri"`
	// ExampleMappingURI is the resource URI of the story's example mapping
	// (livt://mapping/{key}), present only when one exists. Its presence replaces
	// a boolean flag: absent means no mapping, present gives a handle the client
	// can read via resources/read.
	ExampleMappingURI string `json:"example_mapping_uri,omitempty"`
	// Opportunities are the opportunities this story sits on, one ref per map
	// in map order; empty for a story on no map.
	Opportunities []opportunityRefJSON `json:"opportunities,omitempty"`
}

// --- list_example_mappings tool ---

type listExampleMappingsInput struct {
	// Opportunity narrows the list as it does list_stories. A mapping sits on the
	// maps its key is carried on, so one with no story sits on none.
	Opportunity string `json:"opportunity,omitempty" jsonschema:"Keep only mappings on this opportunity, matched exactly against its key as list_opportunities hands it out. A mapping whose key sits on no map, as one with no story usually does, matches none. Unknown keys yield an empty list; omit to list every mapping."`
}

type listExampleMappingsOutput struct {
	versioned
	ExampleMappings []exampleMappingSummaryJSON `json:"example_mappings"`
}

// exampleMappingSummaryJSON is one row of the mapping listing. A name lives in
// one place, so the row carries the mapping's own and points at the story's
// through StoryURI rather than copying it in.
type exampleMappingSummaryJSON struct {
	StoryKey string `json:"story_key"`
	Name     string `json:"name,omitempty"`
	// URI is the mapping's own resource (livt://mapping/{key}).
	URI string `json:"uri"`
	// StoryURI is present only when a story file exists for the key.
	StoryURI string `json:"story_uri,omitempty"`
	// Opportunities as on storySummaryJSON: the opportunities of the maps the
	// key sits on.
	Opportunities []opportunityRefJSON `json:"opportunities,omitempty"`
}

// --- list_story_maps tool ---

type listStoryMapsInput struct{}

type listStoryMapsOutput struct {
	versioned
	StoryMaps []storyMapSummaryJSON `json:"story_maps"`
}

type storyMapSummaryJSON struct {
	// OpportunityKey is the key the map is filed under, which is its
	// opportunity's and what its URI is built on.
	OpportunityKey string `json:"opportunity_key"`
	// Name is the map's own, or the key when it has none.
	Name string `json:"name"`
	// URI is the story map's resource (livt://story-map/{opportunity_key}).
	URI string `json:"uri"`
}

// --- list_terms tool ---

type listTermsInput struct{}

type listTermsOutput struct {
	versioned
	Terms []termSummaryJSON `json:"terms"`
}

// termSummaryJSON is one row of the glossary listing. It differs from
// termRefJSON in what it promises: a ref is what a board authored and may name
// a term nobody committed, while every entry here comes from a term file, so
// Name and URI are always filled.
type termSummaryJSON struct {
	Key string `json:"key"`
	// Ctx as on termJSON: the context the term belongs to, omitted when it holds
	// across them. A caller citing a term composes its uri from the pair.
	Ctx  string `json:"ctx,omitempty"`
	Name string `json:"name"`
	// Body is the definition, as termJSON carries it. It is listed because a familiar name alone reads as already
	// understood, and its definition here then goes unread. The explanation is
	// left to the term resource.
	Body string `json:"body"`
	// URI is the term's own resource — livt://ubiquitous/{ctx}/{key} for a
	// scoped term, livt://ubiquitous/{key} for one that holds across contexts.
	URI string `json:"uri"`
}

// --- list_design_rules tool ---

type listDesignRulesInput struct {
	Interface string `json:"interface,omitempty" jsonschema:"only the design rules kept at this interface, such as gui, mcp or cli; omit for every interface"`
}

type listDesignRulesOutput struct {
	versioned
	DesignRules []designRuleSummaryJSON `json:"design_rules"`
}

// designRuleSummaryJSON is one design rule in a list: enough to know what it
// says and where to read why.
type designRuleSummaryJSON struct {
	Interfaces []string `json:"interfaces,omitempty"`
	Key        string   `json:"key"`
	Name       string   `json:"name"`
	// URI is the rule's own resource, livt://design-rule/{design_rule_key}.
	URI string `json:"uri"`
}

// designRuleResult is the body of the design rule resource.
type designRuleResult struct {
	versioned
	DesignRule designRuleJSON `json:"design_rule"`
}

// designRuleJSON is a design rule read whole. Key identifies it,
// and Interfaces are the ones it is kept at.
type designRuleJSON struct {
	Interfaces []string `json:"interfaces,omitempty"`
	Key        string   `json:"key"`
	URI        string   `json:"uri"`
	// Name is the rule itself, and Purpose why it is there.
	Name    string `json:"name"`
	Purpose string `json:"purpose,omitempty"`
	// Behaviors are the finer things the rule lets a user do, wherever it
	// applies. They are kept like the rule, not advice.
	Behaviors []string `json:"behaviors,omitempty"`
	// References are the places in implementation repositories that point
	// at the rule. They are where to look for how it is applied, and say
	// nothing about whether it is kept.
	References []placeJSON `json:"references,omitempty"`
}

// placeJSON is one line of an implementation repository.
type placeJSON struct {
	Repo string `json:"repo,omitempty"`
	Rev  string `json:"rev,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
	URL  string `json:"url,omitempty"`
}

func toDesignRuleJSON(r *domain.DesignRule, references []designref.Place) designRuleJSON {
	out := designRuleJSON{Interfaces: r.Interfaces, Key: r.Key, URI: uri.DesignRule(r.Key), Name: r.Name, Purpose: r.Purpose, Behaviors: r.Behaviors}
	for _, p := range references {
		out.References = append(out.References, placeJSON{Repo: p.Repo, Rev: p.Rev, File: p.File, Line: p.Line, URL: p.URL})
	}
	return out
}

// --- list_domain_rules tool ---

type listDomainRulesInput struct{}

type listDomainRulesOutput struct {
	versioned
	DomainRules []domainRuleJSON `json:"domain_rules"`
}

// domainRuleJSON is one rule the implementation repositories hold, joined
// by key across them. It is read from their reports and never decided in the
// livt repository: the key is what another line writes to point at it, and the
// places are where to read it.
type domainRuleJSON struct {
	Key string `json:"key"`
	// URI is the rule's own resource, livt://domain-rule/{domain_rule_key}.
	URI string `json:"uri"`
	// Names are the names its naming lines give it. One is the ordinary
	// case. None means every line only points at the rule, and more than one
	// means two lines disagree; a consumer sees what the lines say.
	Names []string `json:"names"`
	// Terms are the uris of the terms the rule points at, each readable as a
	// term resource. Omitted for a rule that belongs to no term.
	Terms  []string              `json:"terms,omitempty"`
	Places []domainRulePlaceJSON `json:"places"`
}

// domainRulePlaceJSON is one line carrying the rule's key. Named marks the
// line that gives the rule its name: the source to read, and the one place to
// change it.
type domainRulePlaceJSON struct {
	automationJSON
	Named bool `json:"named"`
}

func toDomainRuleJSON(r domain.DomainRule) domainRuleJSON {
	out := domainRuleJSON{Key: r.Key, URI: uri.DomainRule(r.Key), Names: r.Names, Terms: r.Terms, Places: make([]domainRulePlaceJSON, 0, len(r.Places))}
	if out.Names == nil {
		out.Names = []string{}
	}
	for _, p := range r.Places {
		out.Places = append(out.Places, domainRulePlaceJSON{
			automationJSON: automationJSON{Repo: p.Repo, Rev: p.Rev, File: p.File, Line: p.Line, URL: p.URL},
			Named:          p.Named,
		})
	}
	return out
}

// --- resource payloads ---

// domainRuleResult is the body of the livt://domain-rule/{domain_rule_key} resource.
type domainRuleResult struct {
	versioned
	DomainRule domainRuleJSON `json:"domain_rule"`
}

// exampleMappingResult is the body of the livt://mapping/{story_key} resource.
type exampleMappingResult struct {
	versioned
	Mapping exampleMappingJSON `json:"mapping"`
}

// ruleResult is the body of the livt://mapping/{story_key}/rule/{rule_id} resource.
type ruleResult struct {
	versioned
	Rule ruleJSON `json:"rule"`
}

// exampleResult is the body of the
// livt://mapping/{story_key}/rule/{rule_id}/example/{example_id} resource.
type exampleResult struct {
	versioned
	Example exampleJSON `json:"example"`
}

// questionResult is the body of the livt://mapping/{story_key}/question/{question_id} resource.
type questionResult struct {
	versioned
	Question questionJSON `json:"question"`
}

// opportunityResult is the body of the livt://opportunity/{opportunity_key} resource.
type opportunityResult struct {
	versioned
	Opportunity opportunityJSON `json:"opportunity"`
}

// opportunityCanvasResult is the body of the
// livt://opportunity-canvas/{opportunity_key} resource.
type opportunityCanvasResult struct {
	versioned
	Canvas opportunityCanvasJSON `json:"opportunity_canvas"`
}

// storyMapResult is the body of the livt://story-map/{opportunity_key} resource.
type storyMapResult struct {
	versioned
	StoryMap storyMapJSON `json:"story_map"`
}

// storyResult is the body of the livt://story/{story_key} resource.
type storyResult struct {
	versioned
	Story storyJSON `json:"story"`
}

// termResult is the body of the livt://ubiquitous/{term_key} resource.
type termResult struct {
	versioned
	Term termJSON `json:"term"`
}

// --- JSON projections of the domain (kept stable; internal shapes like
// StoryKey{Value} are flattened to plain fields) ---

type exampleJSON struct {
	ID string `json:"id"`
	// URI is the example's own resource
	// (livt://mapping/{story_key}/rule/{rule_id}/example/{id}). Example ids are
	// numbered within their rule, so the address carries the rule.
	URI  string `json:"uri"`
	Name string `json:"name"`
	// Retired says the example is no longer agreed. Omitted when
	// false: it marks the exception, and every live example carrying
	// "retired": false would drown the flag in noise. A rule closes through
	// status instead, which is the whole of where a rule stands.
	Retired bool `json:"retired,omitempty"`
	// SupersededBy as on ruleJSON.
	SupersededBy []string `json:"superseded_by,omitempty"`
	// Automated and Automations as on ruleJSON, answered for this example
	// alone: the two are cited separately and neither implies the other.
	Automated   bool             `json:"automated"`
	Automations []automationJSON `json:"automations,omitempty"`
}

// automationJSON is one test citing this point of the livt repository, named by the
// repository that reported it so a consumer knows whose answer it is reading.
type automationJSON struct {
	Repo string `json:"repo,omitempty"`
	Rev  string `json:"rev,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
	URL  string `json:"url,omitempty"`
}

func toAutomationsJSON(as []domain.Automation) []automationJSON {
	out := make([]automationJSON, 0, len(as))
	for _, a := range as {
		out = append(out, automationJSON{Repo: a.Repo, Rev: a.Rev, File: a.File, Line: a.Line, URL: a.URL})
	}
	return out
}

type ruleJSON struct {
	ID string `json:"id"`
	// URI is the rule's own resource (livt://mapping/{story_key}/rule/{id}), so a
	// rule listed inside a mapping links to its addressable form.
	URI  string `json:"uri"`
	Name string `json:"name"`
	// Status is proposed, accepted, rejected or retired. Like Automated it is
	// always present, so an agent choosing what to automate reads it without
	// knowing that a rule written with no status is accepted.
	Status   string        `json:"status"`
	Examples []exampleJSON `json:"examples,omitempty"`
	// DecisionMakers are the people whose agreement the rule needs, in the
	// order and spelling the mapping gives them. Omitted when it names none.
	DecisionMakers []string `json:"decision_makers,omitempty"`
	// Issues are the rule's automation Issue URLs as recorded on the livt repository.
	Issues []string `json:"issues,omitempty"`
	// Automated is always present: consumers read it without distinguishing
	// absent from false. It says only that some test cites this rule — an
	// example of it being automated does not make the rule so.
	Automated bool `json:"automated"`
	// Automations are the tests that cite it, so a consumer can go to the
	// code rather than take the flag on trust. Omitted when there are none.
	Automations []automationJSON `json:"automations,omitempty"`
	// SupersededBy is what replaced it, as livt URIs, so a stale reference
	// leads forward instead of stopping. It stays a URI: the successor is one
	// read away for a caller who needs it, and inlining its text would spend
	// context on a hop most callers never take. Omitted when nothing replaced
	// the rule, so it reads as the exception it marks.
	SupersededBy []string `json:"superseded_by,omitempty"`
	// DomainRules are the domain rules the rule stands on, by key, with the
	// names the implementation gives them. Whoever writes the rule's test
	// reads them here: a test that cites this rule says the behaviour goes
	// through them. Omitted when the rule names none.
	DomainRules []ruleDomainRuleJSON `json:"domain_rules,omitempty"`
	// DesignRules are the design rules the rule rests on, by key, each with
	// its name and its own resource to read the purpose from. Omitted when the
	// rule names none.
	DesignRules []ruleDesignRuleJSON `json:"design_rules,omitempty"`
}

// ruleDesignRuleJSON points from a rule at a design rule it rests on.
type ruleDesignRuleJSON struct {
	Key string `json:"key"`
	// Name is the design rule's own; empty when Found is false.
	Name string `json:"name,omitempty"`
	URI  string `json:"uri"`
	// Found is false when the livt repository holds no such design rule.
	Found bool `json:"found"`
}

func toRuleDesignRulesJSON(refs []domain.DesignRuleRef) []ruleDesignRuleJSON {
	var out []ruleDesignRuleJSON
	for _, ref := range refs {
		out = append(out, ruleDesignRuleJSON{Key: ref.Key, Name: ref.Name, URI: uri.DesignRule(ref.Key), Found: ref.Found})
	}
	return out
}

type questionJSON struct {
	ID string `json:"id"`
	// URI is the question's own resource
	// (livt://mapping/{story_key}/question/{id}).
	URI  string `json:"uri"`
	Text string `json:"text"`
	// Retired as on exampleJSON; a retired question is no longer open.
	Retired bool `json:"retired,omitempty"`
	// SupersededBy as on ruleJSON; for a settled question it is the rule that
	// settled it.
	SupersededBy []string `json:"superseded_by,omitempty"`
}

type exampleMappingJSON struct {
	StoryKey string `json:"story_key"`
	// StoryURI is present only when a story file exists for the key, as on the
	// listing row: the key names the story either way, the URI its file.
	StoryURI string `json:"story_uri,omitempty"`
	// Name is the mapping's own, and the only name a mapping with no story has.
	// Omitted when it has none: the story's name is read from story_uri, never
	// copied in here.
	Name      string         `json:"name,omitempty"`
	Rules     []ruleJSON     `json:"rules,omitempty"`
	Questions []questionJSON `json:"questions,omitempty"`
	// Ubiquitous keeps the raw term keys as authored in the mapping;
	// UbiquitousTerms carries the same keys resolved to term resources.
	Ubiquitous      []string      `json:"ubiquitous,omitempty"`
	UbiquitousTerms []termRefJSON `json:"ubiquitous_terms,omitempty"`
}

type storyMapJSON struct {
	// OpportunityKey and Name as on storyMapSummaryJSON.
	OpportunityKey string `json:"opportunity_key"`
	// OpportunityURI is the opportunity the map is drawn for, present only when
	// an opportunity file shares the key — as on the canvas. Without one the map
	// stands in as its own opportunity.
	OpportunityURI string         `json:"opportunity_uri,omitempty"`
	Name           string         `json:"name"`
	Activities     []activityJSON `json:"activities,omitempty"`
	Releases       []releaseJSON  `json:"releases,omitempty"`
	// Ubiquitous and UbiquitousTerms mirror the same pair on exampleMappingJSON.
	Ubiquitous      []string      `json:"ubiquitous,omitempty"`
	UbiquitousTerms []termRefJSON `json:"ubiquitous_terms,omitempty"`
}

type activityJSON struct {
	Key   string     `json:"key,omitempty"`
	Name  string     `json:"name"`
	Steps []stepJSON `json:"steps,omitempty"`
}

type stepJSON struct {
	Key     string          `json:"key,omitempty"`
	Name    string          `json:"name"`
	Stories []storyCardJSON `json:"stories,omitempty"`
}

type storyCardJSON struct {
	Key     string `json:"key,omitempty"`
	Name    string `json:"name"`
	Release string `json:"release,omitempty"`
	// URI is the story resource (livt://story/{key}), present when the card has a
	// key and the story file is committed; a bare card is still a candidate.
	URI string `json:"uri,omitempty"`
}

type releaseJSON struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

type opportunityJSON struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Statement is the opportunity's body — whose problem it is and what the
	// business gets from solving it, the way a story's body carries its narrative.
	Statement string `json:"statement"`
	// Meta carries the opportunity's frontmatter fields beyond name, in source order.
	Meta []metaFieldJSON `json:"meta,omitempty"`
	// CanvasURI is present only when a canvas has been filled in, and StoryMap
	// only when a map has been drawn.
	CanvasURI string               `json:"canvas_uri,omitempty"`
	StoryMap  *storyMapSummaryJSON `json:"story_map,omitempty"`
}

// opportunityCanvasJSON projects the canvas as its ten boxes in the order they
// read, empty ones included: a blank box is the record of a question the
// opportunity has not answered, and dropping it would hide the gap.
type opportunityCanvasJSON struct {
	OpportunityKey string `json:"opportunity_key"`
	// OpportunityURI is the opportunity this canvas fills in, present only when
	// an opportunity file shares the key — the way a mapping's story_uri is.
	// The key names the opportunity either way.
	OpportunityURI  string          `json:"opportunity_uri,omitempty"`
	Boxes           []canvasBoxJSON `json:"boxes"`
	Ubiquitous      []string        `json:"ubiquitous,omitempty"`
	UbiquitousTerms []termRefJSON   `json:"ubiquitous_terms,omitempty"`
}

type canvasBoxJSON struct {
	Key string `json:"key"`
	// Name and Prompt are the box's heading and the question it asks, carried so
	// a consumer reading the canvas cold knows what belongs in each box.
	Name   string   `json:"name"`
	Prompt string   `json:"prompt"`
	Items  []string `json:"items"`
}

type storyJSON struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Body string `json:"body"`
	// Meta carries the story's frontmatter fields beyond name (e.g. issue), in
	// source order.
	Meta []metaFieldJSON `json:"meta,omitempty"`
	// ExampleMappingURI as on storySummaryJSON: present only when a mapping exists.
	ExampleMappingURI string `json:"example_mapping_uri,omitempty"`
	// Opportunities as on storySummaryJSON: the opportunities this story sits on.
	Opportunities []opportunityRefJSON `json:"opportunities,omitempty"`
}

type metaFieldJSON struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type termJSON struct {
	Key string `json:"key"`
	// Ctx is the context the term belongs to, omitted when it holds across them.
	// Key alone does not identify a term once contexts are in play — the same key
	// can sit at the root and under a context — so a consumer citing this term
	// composes its uri from the pair.
	Ctx  string `json:"ctx,omitempty"`
	Name string `json:"name"`
	// Body is the definition, wherever the term's file holds it: clients read it
	// under this name since before a term could have an explanation.
	Body string `json:"body"`
	// Explanation is what helps understand the concept beyond its definition,
	// omitted when the term has none.
	Explanation string `json:"explanation,omitempty"`
}

// termRefJSON points at a ubiquitous language term referenced from a mapping or
// story map. Key and Ctx are the reference taken apart — Ctx empty for a term
// that holds across contexts. Name and URI are filled when the term file exists;
// a bare key means the term is not committed yet (mirroring how the site renders
// unresolved term cards).
type termRefJSON struct {
	Key  string `json:"key"`
	Ctx  string `json:"ctx,omitempty"`
	Name string `json:"name,omitempty"`
	URI  string `json:"uri,omitempty"`
}

// opportunityRefJSON points at one opportunity a story sits on, through the map
// carrying its key. Key is the map's filename key, which is the opportunity's.
// Name and URI are the opportunity's when a file describes it; without one the
// map stands in as its own opportunity, as it does on the site, with its name
// and its story map resource.
type opportunityRefJSON struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	URI  string `json:"uri"`
}

// ruleDomainRuleJSON is one domain rule a rule stands on. Key is what the
// mapping names it by, and what list_domain_rules lists it under. Names are
// the names the implementation gives it: one in the ordinary case, none when
// no report holds the key yet.
type ruleDomainRuleJSON struct {
	Key   string   `json:"key"`
	URI   string   `json:"uri"`
	Names []string `json:"names"`
}

func toRuleDomainRulesJSON(refs []domain.DomainRuleRef) []ruleDomainRuleJSON {
	if len(refs) == 0 {
		return nil
	}
	out := make([]ruleDomainRuleJSON, 0, len(refs))
	for _, ref := range refs {
		names := ref.Names
		if names == nil {
			names = []string{}
		}
		out = append(out, ruleDomainRuleJSON{Key: ref.Key, URI: uri.DomainRule(ref.Key), Names: names})
	}
	return out
}

func toRuleJSON(storyKey string, r domain.Rule) ruleJSON {
	examples := make([]exampleJSON, 0, len(r.Examples))
	for _, e := range r.Examples {
		examples = append(examples, toExampleJSON(storyKey, r.ID, e))
	}
	return ruleJSON{ID: r.ID, URI: uri.Rule(storyKey, r.ID), Name: r.Name, Status: string(r.Status.OrDefault()), Examples: examples, DecisionMakers: r.DecisionMakers, Issues: r.Issues, Automated: r.Automated(), Automations: toAutomationsJSON(r.Automations), SupersededBy: r.SupersededBy, DomainRules: toRuleDomainRulesJSON(r.DomainRules), DesignRules: toRuleDesignRulesJSON(r.DesignRules)}
}

func toExampleJSON(storyKey, ruleID string, e domain.Example) exampleJSON {
	return exampleJSON{ID: e.ID, URI: uri.Example(storyKey, ruleID, e.ID), Name: e.Name, Retired: e.Retired, SupersededBy: e.SupersededBy, Automated: e.Automated(), Automations: toAutomationsJSON(e.Automations)}
}

func toQuestionJSON(storyKey string, q domain.Question) questionJSON {
	return questionJSON{ID: q.ID, URI: uri.Question(storyKey, q.ID), Text: q.Text, Retired: q.Retired, SupersededBy: q.SupersededBy}
}

// toExampleMappingJSON is a Config method because resolving the referenced
// ubiquitous terms reads the livt repository's ubiquitous directory. Retired rules and
// questions stay in the projection, flagged — see the note in tools.go.
func (c Config) toExampleMappingJSON(em *domain.ExampleMapping) exampleMappingJSON {
	rules := make([]ruleJSON, 0, len(em.Rules))
	for _, r := range em.Rules {
		rules = append(rules, toRuleJSON(em.StoryKey.Value, r))
	}
	questions := make([]questionJSON, 0, len(em.Questions))
	for _, q := range em.Questions {
		questions = append(questions, toQuestionJSON(em.StoryKey.Value, q))
	}
	out := exampleMappingJSON{
		StoryKey:        em.StoryKey.Value,
		Name:            em.Name,
		Rules:           rules,
		Questions:       questions,
		Ubiquitous:      em.Ubiquitous,
		UbiquitousTerms: c.toTermRefs(em.Ubiquitous),
	}
	if c.hasStory(out.StoryKey) {
		out.StoryURI = uri.Story(out.StoryKey)
	}
	return out
}

func toStoryMapSummaryJSON(sm *domain.StoryMap) storyMapSummaryJSON {
	key := sm.OpportunityKey.Value
	return storyMapSummaryJSON{OpportunityKey: key, Name: sm.DisplayName(), URI: uri.StoryMap(key)}
}

func (c Config) toStoryMapJSON(sm *domain.StoryMap) storyMapJSON {
	activities := make([]activityJSON, 0, len(sm.Activities))
	for _, a := range sm.Activities {
		steps := make([]stepJSON, 0, len(a.Steps))
		for _, st := range a.Steps {
			stories := make([]storyCardJSON, 0, len(st.Stories))
			for _, sc := range st.Stories {
				card := storyCardJSON{Key: sc.Key.Value, Name: sc.Name, Release: sc.Release}
				if sc.HasKey() && c.hasStory(sc.Key.Value) {
					card.URI = uri.Story(sc.Key.Value)
				}
				stories = append(stories, card)
			}
			steps = append(steps, stepJSON{Key: st.Key, Name: st.Name, Stories: stories})
		}
		activities = append(activities, activityJSON{Key: a.Key, Name: a.Name, Steps: steps})
	}
	releases := make([]releaseJSON, 0, len(sm.Releases))
	for _, r := range sm.Releases {
		releases = append(releases, releaseJSON{ID: r.ID, Name: r.Name})
	}
	out := storyMapJSON{
		OpportunityKey:  sm.OpportunityKey.Value,
		Name:            sm.DisplayName(),
		Activities:      activities,
		Releases:        releases,
		Ubiquitous:      sm.Ubiquitous,
		UbiquitousTerms: c.toTermRefs(sm.Ubiquitous),
	}
	if c.hasOpportunity(out.OpportunityKey) {
		out.OpportunityURI = uri.Opportunity(out.OpportunityKey)
	}
	return out
}

// toStoryJSON is a Config method because linking the example mapping and
// resolving the story's opportunities read the livt repository's mappings and usm
// directories. Unlike term refs, a malformed story map is an error, not a bare
// ref: silently dropping opportunities would misreport the story as unattached.
func (c Config) toStoryJSON(story *domain.Story) (storyJSON, error) {
	meta := make([]metaFieldJSON, 0, len(story.Meta))
	for _, m := range story.Meta {
		meta = append(meta, metaFieldJSON{Key: m.Key, Value: m.Value})
	}
	out := storyJSON{Key: story.Key.Value, Name: story.Name, Body: story.Body, Meta: meta}
	if c.hasExampleMapping(story.Key.Value) {
		out.ExampleMappingURI = uri.Mapping(story.Key.Value)
	}
	index, err := c.storyOpportunities()
	if err != nil {
		return storyJSON{}, err
	}
	out.Opportunities = index[story.Key.Value]
	return out, nil
}

// toOpportunityJSON is a Config method because linking the canvas and the story
// map drawn for the opportunity reads the livt repository's other directories.
func (c Config) toOpportunityJSON(o *domain.Opportunity) (opportunityJSON, error) {
	meta := make([]metaFieldJSON, 0, len(o.Meta))
	for _, m := range o.Meta {
		meta = append(meta, metaFieldJSON{Key: m.Key, Value: m.Value})
	}
	out := opportunityJSON{Key: o.Key.Value, Name: o.DisplayName(), Statement: o.Body, Meta: meta}
	if c.hasOpportunityCanvas(o.Key.Value) {
		out.CanvasURI = uri.OpportunityCanvas(o.Key.Value)
	}
	sm, err := c.storyMapFor(o.Key.Value)
	if err != nil {
		return opportunityJSON{}, err
	}
	out.StoryMap = sm
	return out, nil
}

func (c Config) toOpportunityCanvasJSON(canvas *domain.OpportunityCanvas) opportunityCanvasJSON {
	key := canvas.OpportunityKey.Value
	boxes := make([]canvasBoxJSON, 0, 10)
	// Headings and prompts come from the English catalog whatever language the
	// site is built in: this payload is a contract read by agents, and a field
	// that changed language with a site setting would not be one.
	en := i18n.Of(i18n.En)
	for _, b := range canvas.Boxes() {
		items := b.Items
		if items == nil {
			items = []string{}
		}
		boxes = append(boxes, canvasBoxJSON{
			Key:    b.Key,
			Name:   en.Msg("canvas." + b.Key),
			Prompt: en.Msg("canvas." + b.Key + ".prompt"),
			Items:  items,
		})
	}
	out := opportunityCanvasJSON{
		OpportunityKey:  key,
		Boxes:           boxes,
		Ubiquitous:      canvas.Ubiquitous,
		UbiquitousTerms: c.toTermRefs(canvas.Ubiquitous),
	}
	if c.hasOpportunity(key) {
		out.OpportunityURI = uri.Opportunity(key)
	}
	return out
}

func toTermJSON(term *domain.Term) termJSON {
	return termJSON{Key: term.Key, Ctx: term.Ctx, Name: term.Name, Body: term.Definition, Explanation: term.Explanation}
}

// toTermRefs resolves the references a board authors against the ubiquitous
// directory: a committed term gets its display name and resource URI, an
// unknown one keeps whatever the reference said. A reference that does not even
// split — one nesting a context inside another, say — reports as a bare key, so
// a malformed reference reads like an uncommitted one rather than vanishing.
func (c Config) toTermRefs(rawRefs []string) []termRefJSON {
	refs := make([]termRefJSON, 0, len(rawRefs))
	for _, raw := range rawRefs {
		ref := termRefJSON{Key: raw}
		if ctx, key, ok := uri.SplitTermRef(raw); ok {
			ref.Key, ref.Ctx = key, ctx
			if term, err := c.term(raw); err == nil {
				ref.Name = term.Name
				ref.URI = uri.Term(ctx, key)
			}
		}
		refs = append(refs, ref)
	}
	return refs
}
