package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// mappingTally is one mapping's live counts, keyed by story so an opportunity
// can sum the stories it took on. Taken off the active view, like the Tasks
// page and the sidebar badge: a retired rule is not a decision anyone is still
// waiting on, so counting it would make an opportunity read as less finished
// than it is.
type mappingTally struct {
	// Name is what the board is called, so a row naming a story with no story
	// file reads as the board it leads to does rather than as its bare key.
	Name      string
	Rules     int
	Automated int
	Proposed  int
	// Unautomated counts the rules waiting for a test the way the Tasks page
	// lists them: neither automated nor proposed. It is not Rules less the
	// other two, because a proposal can carry a test ahead of its agreement
	// and then sits in both counts — subtracting both takes it out twice.
	Unautomated int
	Questions   int
	// QuestionsAsked counts the retired ones too — the whole an open question
	// is a part of. Without it the count of what is open has no size: five open
	// questions reads differently on a board that has settled ten than on one
	// that has settled none.
	QuestionsAsked int
}

// buildMappings builds example mapping HTML pages and returns each mapping as
// its board draws it, by story key, everything the mappings leave
// unfinished — open questions, proposed rules, and un-automated rules — for the
// Tasks page, and a tally per story for the opportunity pages.
func (b *Builder) buildMappings() (map[string]mappingView, taskSet, map[string]mappingTally, error) {
	files, err := filepath.Glob(filepath.Join(b.MappingsDir, "*.yaml"))
	if err != nil {
		return nil, taskSet{}, nil, err
	}

	reports, err := b.collected()
	if err != nil {
		return nil, taskSet{}, nil, err
	}
	b.automationKnown = !reports.Empty()
	automations := reports.Automations()
	domainRules := reports.Codification()

	views := make(map[string]mappingView, len(files))
	var open taskSet
	tallies := make(map[string]mappingTally, len(files))
	for _, f := range files {
		em, err := parser.ParseExampleMapping(f)
		if err != nil {
			return nil, taskSet{}, nil, fmt.Errorf("parse %s: %w", f, err)
		}
		automations.Attach(em)
		domainRules.Attach(em)
		parser.ResolveDesignRules(em, b.DesignRulesDir)

		name := em.DisplayName(parser.FindStoryByKey(b.StoriesDir, em.StoryKey))
		storyPath := ""
		if b.hasStoryPage(em.StoryKey) {
			storyPath = "../" + uri.StoryPage(em.StoryKey.Value)
		}

		ubiquitous := b.resolveTermCards(em.Ubiquitous, "../")

		outPath := filepath.Join(b.OutDir, "mapping", em.StoryKey.Value+".html")
		hrefs, terms := b.domainRuleHrefs(em, domainRules, "../")
		if err := b.buildMapping(outPath, em, name, storyPath, ubiquitous, b.automationKnown, hrefs, terms); err != nil {
			return nil, taskSet{}, nil, err
		}
		fmt.Printf("  %s\n", strings.TrimPrefix(outPath, b.OutDir+"/"))

		// A board draws what is agreed today. What a diff marks is read on the
		// mapping's own page.
		views[em.StoryKey.Value] = newMappingView(board{
			Mapping: em.Active(), AutomationKnown: b.automationKnown, DomainRuleHrefs: hrefs, DomainRuleTerms: terms,
		}, name, storyPath, ubiquitous, nil, nil)
		// The Tasks page renders at the output root, so its links resolve from
		// there, not from the mapping/ directory.
		open.add(b.collectTasks(em, name, strings.TrimPrefix(storyPath, "../")))
		t := tally(em, b.automationKnown)
		t.Name = name
		tallies[em.StoryKey.Value] = t
	}

	return views, open, tallies, nil
}

// tally counts one mapping's live rules, questions, and the two standings an
// opportunity reports on. With nothing known about automation the two stay at
// zero, and the surfaces that read them are not drawn.
func tally(em *domain.ExampleMapping, known bool) mappingTally {
	active := em.Active()
	t := mappingTally{
		Rules:          len(active.Rules),
		Questions:      len(active.Questions),
		QuestionsAsked: len(em.Questions),
	}
	for _, r := range active.Rules {
		if r.Proposed() {
			t.Proposed++
		}
		if !known {
			continue
		}
		if r.Automated() {
			t.Automated++
		}
		if !r.Proposed() && !r.Automated() {
			t.Unautomated++
		}
	}
	return t
}

// taskSet holds what the mappings leave unfinished, split by how it gets closed:
// a question by a conversation, a proposed rule by agreement, an un-automated
// rule by a test.
type taskSet struct {
	Questions        []taskItem
	ProposedRules    []taskItem
	UnautomatedRules []taskItem
}

func (o *taskSet) add(other taskSet) {
	o.Questions = append(o.Questions, other.Questions...)
	o.ProposedRules = append(o.ProposedRules, other.ProposedRules...)
	o.UnautomatedRules = append(o.UnautomatedRules, other.UnautomatedRules...)
}

// collectTasks lifts one mapping's open questions, proposed rules, and
// un-automated rules onto the Tasks page, each deep-linked to its own sticky on
// the board through the same derivation the board itself anchors by.
func (b *Builder) collectTasks(em *domain.ExampleMapping, mappingName, storyPath string) taskSet {
	// Retired items are not unfinished work: a retired question is not open, and
	// a retired rule is not waiting for a test. Left in, they would sit on this
	// page forever, since nothing can happen to close them.
	active := em.Active()

	key := active.StoryKey.Value
	// An item without an ID has no anchor to aim at (the board only renders one
	// for keyed stickies), so it links to the board itself.
	item := func(kind, text string, sticky uri.Parsed) taskItem {
		id := sticky.RuleID + sticky.QuestionID
		if id == "" {
			sticky = mappingPoint(key)
		}
		return taskItem{
			Kind:        kind,
			ID:          id,
			Text:        text,
			StoryKey:    key,
			MappingName: mappingName,
			StoryPath:   storyPath,
			BoardPath:   b.onBoard(sticky),
			Page:        sticky.Page(),
		}
	}

	var out taskSet
	for _, q := range active.Questions {
		out.Questions = append(out.Questions, item("question", q.Text, uri.Parsed{Kind: uri.KindQuestion, StoryKey: key, QuestionID: q.ID}))
	}
	for _, r := range active.Rules {
		// Agreement is what closes a proposed rule, so it waits for one even when
		// a test already covers it.
		switch {
		case r.Proposed():
			proposed := item("proposed-rule", r.Name, uri.Parsed{Kind: uri.KindRule, StoryKey: key, RuleID: r.ID})
			proposed.DecisionMakers = r.DecisionMakers
			out.ProposedRules = append(out.ProposedRules, proposed)
		case b.automationKnown && !r.Automated():
			out.UnautomatedRules = append(out.UnautomatedRules, item("rule", r.Name, uri.Parsed{Kind: uri.KindRule, StoryKey: key, RuleID: r.ID}))
		}
	}
	return out
}

// asList is a story's example mapping as its page lists it, nil when it has none.
func asList(views map[string]mappingView, storyKey string) *mappingView {
	view, ok := views[storyKey]
	if !ok {
		return nil
	}
	view.List, view.Page = true, "../"+uri.MappingPage(storyKey)
	return &view
}

func (b *Builder) resolveStoryName(key domain.StoryKey) string {
	return parser.FindStoryByKey(b.StoriesDir, key).DisplayName()
}

// domainRuleHrefs says where each domain rule the board's rules name is
// written up: its place on the page of the term it is about. A rule no report
// holds, one about no term, and one whose term has no page get no entry, and
// the board shows them without a link. terms names the term each one is
// about, as that term's page names it.
func (b *Builder) domainRuleHrefs(em *domain.ExampleMapping, rules *codification.Index, prefix string) (hrefs, terms map[string]string) {
	hrefs, terms = map[string]string{}, map[string]string{}
	for _, r := range em.Rules {
		for _, ref := range r.DomainRules {
			rule, ok := rules.Rule(ref.Key)
			if !ok {
				continue
			}
			for _, term := range rule.Terms {
				p, ok := uri.Parse(term)
				if !ok || p.Kind != uri.KindTerm {
					continue
				}
				if _, err := os.Stat(filepath.Join(b.UbiquitousDir, p.TermCtx, p.TermKey+".md")); err != nil {
					continue
				}
				hrefs[ref.Key] = prefix + uri.TermPage(p.TermCtx, p.TermKey) + "#" + domainRuleAnchor(ref.Key)
				terms[ref.Key] = b.resolveTermCard(uri.TermRef(p.TermCtx, p.TermKey), prefix).Name
				break
			}
		}
	}
	return hrefs, terms
}

func (b *Builder) buildMapping(path string, em *domain.ExampleMapping, name, storyPath string, ubiquitous []termCard, known bool, domainRuleHrefs, domainRuleTerms map[string]string) error {
	if moved, err := b.moveToBoard(uri.Parsed{Kind: uri.KindMapping, StoryKey: em.StoryKey.Value}); moved || err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	// The board is one level down, so the diff it points back to is too.
	bd := b.boardFor(em, known)
	bd.Back = b.backToFrame(uri.KindMapping, em.StoryKey.Value)
	bd.DomainRuleHrefs = domainRuleHrefs
	bd.DomainRuleTerms = domainRuleTerms
	return renderMapping(f, b.Lang, bd, name, storyPath, ubiquitous,
		b.diffMark("../", uri.Mapping(em.StoryKey.Value)), b.diffMarks("../"))
}
