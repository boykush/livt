package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// buildTerms renders a page per ubiquitous language term. The definition is
// meant to stay short, so the page puts beside it what would otherwise be
// written into it: the explanation of the concept, the rules the domain code
// promises, read from the implementation, and the boards that use the word.
func (b *Builder) buildTerms() error {
	terms, err := parser.ParseAllTerms(b.UbiquitousDir)
	if err != nil {
		return err
	}
	reports, err := b.collected()
	if err != nil {
		return err
	}
	rules := reports.Codification()
	boards, err := b.boardsByTerm()
	if err != nil {
		return err
	}
	standing, err := b.rulesByDomainRule()
	if err != nil {
		return err
	}
	for _, t := range terms {
		termURI := uri.Term(t.Ctx, t.Key)
		if err := b.buildTerm(t, rules.For(termURI), standing, boards[termURI]); err != nil {
			return err
		}
	}
	return nil
}

func (b *Builder) buildTerm(t *domain.Term, rules []domain.DomainRule, standing map[string][]standingRule, boards []uri.Parsed) error {
	page := uri.TermPage(t.Ctx, t.Key)
	prefix := strings.Repeat("../", strings.Count(page, "/"))
	termURI := uri.Term(t.Ctx, t.Key)

	outPath := filepath.Join(b.OutDir, filepath.FromSlash(page))
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := renderTerm(f, b.Lang, termView{
		Prefix:      prefix,
		Ctx:         t.Ctx,
		Key:         t.Key,
		Name:        orKey(t.Name, t.Key),
		Definition:  b.markdown(t.Definition, filepath.Join(b.UbiquitousDir, t.Ctx), prefix),
		Explanation: b.markdown(t.Explanation, filepath.Join(b.UbiquitousDir, t.Ctx), prefix),
		Diff:        b.diffMark(prefix, termURI),
		Rules:       b.domainRuleRows(rules, standing, prefix),
		Boards:      b.termBoardGroups(boards, prefix),
	}); err != nil {
		return err
	}
	fmt.Printf("  %s\n", page)
	return nil
}

// boardsByTerm reads which boards list each term, keyed by the term's livt
// URI. A board reaches a term only by the reference it writes, so one that
// lists a key in another context is not among that key's boards here either.
func (b *Builder) boardsByTerm() (map[string][]uri.Parsed, error) {
	boards := make(map[string][]uri.Parsed)
	add := func(board uri.Parsed, refs []string) {
		listed := make(map[string]bool, len(refs))
		for _, ref := range refs {
			ctx, key, ok := uri.SplitTermRef(ref)
			if termURI := uri.Term(ctx, key); ok && !listed[termURI] {
				listed[termURI] = true
				boards[termURI] = append(boards[termURI], board)
			}
		}
	}

	mappings, err := parser.ParseAllExampleMappings(b.MappingsDir)
	if err != nil {
		return nil, err
	}
	for _, em := range mappings {
		add(uri.Parsed{Kind: uri.KindMapping, StoryKey: em.StoryKey.Value}, em.Ubiquitous)
	}
	maps, err := parser.ParseAllStoryMaps(b.USMDir)
	if err != nil {
		return nil, err
	}
	opportunities, err := parser.ParseAllOpportunities(b.OpportunitiesDir)
	if err != nil {
		return nil, err
	}
	order := domain.NewOpportunityOrder(opportunities)
	order.SortStoryMaps(maps)
	for _, sm := range maps {
		add(uri.Parsed{Kind: uri.KindStoryMap, OpportunityKey: sm.OpportunityKey.Value}, sm.Ubiquitous)
	}
	canvases, err := parser.ParseAllOpportunityCanvases(b.CanvasesDir)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(canvases, func(x, y *domain.OpportunityCanvas) int {
		return order.Compare(x.OpportunityKey, y.OpportunityKey)
	})
	for _, canvas := range canvases {
		add(uri.Parsed{Kind: uri.KindOpportunityCanvas, OpportunityKey: canvas.OpportunityKey.Value}, canvas.Ubiquitous)
	}
	return boards, nil
}

// rulesByDomainRule reads which rules of the example mappings name each domain
// rule, keyed by its key. It is read off the mappings as the boards show them, so
// a rule that closed, whose sticky a link could not land on, is not among them.
func (b *Builder) rulesByDomainRule() (map[string][]standingRule, error) {
	mappings, err := parser.ParseAllExampleMappings(b.MappingsDir)
	if err != nil {
		return nil, err
	}
	parser.ResolveAllDesignRules(mappings, b.DesignRulesDir)
	standing := make(map[string][]standingRule)
	for _, em := range mappings {
		key := em.StoryKey.Value
		for _, r := range em.Active().Rules {
			page := b.onBoard(mappingPoint(key))
			if r.ID != "" {
				page = b.onBoard(uri.Parsed{Kind: uri.KindRule, StoryKey: key, RuleID: r.ID})
			}
			row := standingRule{Name: r.Name, Page: page, Proposed: r.Proposed()}
			row.Mapping, _ = b.linkName(uri.Parsed{Kind: uri.KindMapping, StoryKey: key})
			listed := make(map[string]bool, len(r.DomainRules))
			for _, ref := range r.DomainRules {
				if !listed[ref.Key] {
					listed[ref.Key] = true
					standing[ref.Key] = append(standing[ref.Key], row)
				}
			}
		}
	}
	return standing, nil
}

// termBoardKinds is every kind of board that lists terms, in the order the
// page shows them.
var termBoardKinds = []struct {
	kind  uri.Kind
	label string
}{
	{uri.KindMapping, "label.example-mapping"},
	{uri.KindStoryMap, "label.story-map"},
	{uri.KindOpportunityCanvas, "label.opportunity-canvas"},
}

func (b *Builder) termBoardGroups(boards []uri.Parsed, prefix string) []termBoardGroup {
	var groups []termBoardGroup
	for _, k := range termBoardKinds {
		group := termBoardGroup{Label: k.label, Kind: k.kind}
		for _, board := range boards {
			if board.Kind != k.kind {
				continue
			}
			name, _ := b.linkName(board)
			group.Boards = append(group.Boards, termBoardLink{Name: name, Href: prefix + b.onBoard(board)})
		}
		if len(group.Boards) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}

// buildDomainRules writes, for each domain rule, the page its livt URI lands on,
// which leads to its place on the page of its term. A rule with no place there
// gets none.
func (b *Builder) buildDomainRules() error {
	reports, err := b.collected()
	if err != nil {
		return err
	}
	for _, rule := range reports.Codification().Rules() {
		place, _, ok := b.domainRulePlace(rule)
		if !ok {
			continue
		}
		view := movedView{To: "../" + place}
		if err := b.writePage(uri.DomainRulePage(rule.Key), func(f *os.File) error { return renderMoved(f, b.Lang, view) }); err != nil {
			return err
		}
	}
	return nil
}

// domainRulePlace is where a domain rule is written up, from the output root: its
// place on the page of the term it is about. ok is false for a rule about no
// term the livt repository defines. term is the reference of that term.
func (b *Builder) domainRulePlace(rule domain.DomainRule) (place, term string, ok bool) {
	for _, raw := range rule.Terms {
		ctx, key, isTerm := uri.ParseTerm(raw)
		if !isTerm {
			continue
		}
		if _, err := os.Stat(filepath.Join(b.UbiquitousDir, ctx, key+".md")); err != nil {
			continue
		}
		return uri.TermPage(ctx, key) + "#" + domainRuleAnchor(rule.Key), uri.TermRef(ctx, key), true
	}
	return "", "", false
}

// place is where a reader is taken for a point of the livt repository, past the
// page that would only lead there.
func (b *Builder) place(p uri.Parsed) string {
	if p.Kind == uri.KindDomainRule {
		if reports, err := b.collected(); err == nil {
			if rule, ok := reports.Codification().Rule(p.DomainRuleKey); ok {
				if place, _, ok := b.domainRulePlace(rule); ok {
					return place
				}
			}
		}
	}
	return b.onBoard(p)
}

// domainRuleAnchor is a rule's place on its term's page, for a
// link that means this one rule. The prefix keeps it apart from the page's own
// ids, which a rule's key could otherwise repeat.
func domainRuleAnchor(key string) string {
	return "domain-rule-" + key
}

// domainRuleRows lays out the rules that point at a term, each with the rules of
// the example mappings that stand on it.
func (b *Builder) domainRuleRows(rules []domain.DomainRule, standing map[string][]standingRule, prefix string) []domainRuleRow {
	var rows []domainRuleRow
	for _, r := range rules {
		row := domainRuleRow{Anchor: domainRuleAnchor(r.Key), Key: r.Key, Names: r.Names, Prefix: prefix, Standing: standing[r.Key], Diff: b.diffMark(prefix, uri.DomainRule(r.Key))}
		for _, p := range r.Places {
			row.Places = append(row.Places, domainRulePlaceView{Label: p.Label(), Line: p.Line, URL: p.URL, Named: p.Named})
		}
		rows = append(rows, row)
	}
	return rows
}
