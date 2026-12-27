package builder

import (
	"encoding/json"
	"os"
	"slices"
	"strings"

	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// buildHome renders index.html, the site's landing page: a search over the whole
// livt repository.
func (b *Builder) buildHome() error {
	sb, err := b.sidebar("home", "")
	if err != nil {
		return err
	}
	view := homeView{Sidebar: sb, Search: newSearchHome()}
	return b.writePage("index.html", func(f *os.File) error { return renderHome(f, b.Lang, view) })
}

// buildSearch writes the site's search script and what it looks through. The latter
// is a file of its own, read once a reader goes to search, so that no page grows
// with it.
func (b *Builder) buildSearch() error {
	items, err := b.searchItems()
	if err != nil {
		return err
	}
	if err := b.writePage(searchScript, func(f *os.File) error { _, err := f.Write(searchJS); return err }); err != nil {
		return err
	}
	return b.writePage(searchPage, func(f *os.File) error {
		out := json.NewEncoder(f)
		out.SetEscapeHTML(false)
		return out.Encode(items)
	})
}

// searchItems gathers everything that can be found, in the order of searchKinds.
// What was withdrawn is left out, as it is from the boards.
func (b *Builder) searchItems() ([]searchItem, error) {
	msg := i18n.Of(b.Lang).Msg
	items := []searchItem{}
	add := func(item searchItem) { items = append(items, item) }

	for i, bd := range b.boards.boards {
		add(searchItem{Kind: searchBoard, Name: b.boards.names[i], URL: boardPage(bd)})
	}

	opportunities, err := parser.ParseAllOpportunities(b.OpportunitiesDir)
	if err != nil {
		return nil, err
	}
	for _, o := range opportunities {
		body := plainText(o.Body)
		add(searchItem{Kind: searchOpportunity, Name: o.DisplayName(), Line: firstLine(body), Body: body, URL: uri.OpportunityPage(o.Key.Value)})
	}

	stories, err := parser.ParseAllStories(b.StoriesDir)
	if err != nil {
		return nil, err
	}
	for _, s := range stories {
		body := plainText(s.Body)
		add(searchItem{Kind: searchStory, Name: s.DisplayName(), Line: lastLine(body), Body: body, URL: uri.StoryPage(s.Key.Value)})
	}

	terms, err := parser.ParseAllTerms(b.UbiquitousDir)
	if err != nil {
		return nil, err
	}
	termNames := make(map[string]string, len(terms))
	for _, t := range terms {
		body, name := plainText(t.Body), orKey(t.Name, t.Key)
		termNames[uri.Term(t.Ctx, t.Key)] = name
		add(searchItem{Kind: searchTerm, Name: name, In: t.Ctx, Line: firstLine(body), Body: body, URL: uri.TermPage(t.Ctx, t.Key)})
	}

	designRules, err := parser.ParseAllDesignRules(b.DesignRulesDir)
	if err != nil {
		return nil, err
	}
	for _, r := range designRules {
		body := strings.Join(append([]string{r.Purpose}, r.Behaviors...), "\n")
		add(searchItem{Kind: searchDesignRule, Name: orKey(r.Name, r.Key), Line: r.Purpose, Body: body, URL: uri.DesignRulePage(r.Key)})
	}

	reports, err := b.collected()
	if err != nil {
		return nil, err
	}
	for _, r := range reports.Codification().Rules() {
		// A domain rule is read on the page of its term, and has no page without one.
		for _, term := range r.Terms {
			p, ok := uri.Parse(term)
			name, held := termNames[term]
			if !ok || !held {
				continue
			}
			add(searchItem{Kind: searchDomainRule, Name: orKey(strings.Join(r.Names, " / "), r.Key), In: msg("search.of-term") + name,
				URL: uri.TermPage(p.TermCtx, p.TermKey) + "#" + domainRuleAnchor(r.Key)})
			break
		}
	}

	mappings, err := parser.ParseAllExampleMappings(b.MappingsDir)
	if err != nil {
		return nil, err
	}
	for _, em := range mappings {
		key := em.StoryKey.Value
		name := em.DisplayName(parser.FindStoryByKey(b.StoriesDir, em.StoryKey))
		// A sticky without an ID has no address, so its mapping stands in.
		at := func(id string, p uri.Parsed) string {
			if id == "" {
				p = mappingPoint(key)
			}
			p.StoryKey = key
			return b.onBoard(p)
		}
		// Beside its story a mapping would be the same name twice.
		if !b.hasStoryPage(em.StoryKey) {
			add(searchItem{Kind: searchMapping, Name: name, URL: b.onBoard(mappingPoint(key))})
		}
		active := em.Active()
		for _, r := range active.Rules {
			kind := searchRule
			if r.Proposed() {
				kind = searchProvisional
			}
			rule := orKey(r.Name, r.ID)
			add(searchItem{Kind: kind, Name: rule, In: name, URL: at(r.ID, uri.Parsed{Kind: uri.KindRule, RuleID: r.ID})})
			for _, ex := range r.Examples {
				add(searchItem{Kind: searchExample, Name: orKey(ex.Name, ex.ID), In: name, Line: msg("search.of-rule") + rule,
					URL: at(ex.ID, uri.Parsed{Kind: uri.KindExample, RuleID: r.ID, ExampleID: ex.ID})})
			}
		}
		for _, q := range active.Questions {
			add(searchItem{Kind: searchQuestion, Name: orKey(q.Text, q.ID), In: name, URL: at(q.ID, uri.Parsed{Kind: uri.KindQuestion, QuestionID: q.ID})})
		}
	}

	rank := map[string]int{}
	for i, k := range searchKinds() {
		rank[k.ID] = i
	}
	slices.SortStableFunc(items, func(x, y searchItem) int { return rank[x.Kind] - rank[y.Kind] })
	return items, nil
}
