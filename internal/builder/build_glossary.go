package builder

import (
	"fmt"
	"github.com/boykush/livt/internal/codification"
	"os"
	"path/filepath"
	"strings"

	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// buildGlossary renders every ubiquitous language term as a row in the glossary
// table at ubiquitous.html, leading to the term's own page. Each row keeps an
// id={term-ref} anchor, which is where a term's livt URI landed before terms had
// pages, so a link shared then still reaches its row.
func (b *Builder) buildGlossary() error {
	terms, err := parser.ParseAllTerms(b.UbiquitousDir)
	if err != nil {
		return err
	}
	reports, err := b.collected()
	if err != nil {
		return err
	}
	rules := reports.Codification()

	var cards []glossaryCard
	var contexts []string
	seen := make(map[string]bool)
	for _, t := range terms {
		termURI := uri.Term(t.Ctx, t.Key)
		cards = append(cards, glossaryCard{
			Anchor:      uri.TermAnchor(t.Ctx, t.Key),
			Ctx:         t.Ctx,
			Key:         t.Key,
			Name:        orKey(t.Name, t.Key),
			Path:        uri.TermPage(t.Ctx, t.Key),
			Definition:  b.markdown(t.Body, filepath.Join(b.UbiquitousDir, t.Ctx), ""),
			DomainRules: domainRuleRows(rules.For(termURI), nil, ""),
			Diff:        b.diffMark("", termURI),
		})
		// Context-free terms offer no axis to filter on: they belong to every
		// context, so no chip would narrow the table to them.
		if t.Ctx != "" && !seen[t.Ctx] {
			seen[t.Ctx] = true
			contexts = append(contexts, t.Ctx)
		}
	}

	sb, err := b.sidebar("ubiquitous", "")
	if err != nil {
		return err
	}

	outPath := filepath.Join(b.OutDir, "ubiquitous.html")
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := renderGlossary(f, b.Lang, glossaryView{
		DiffGone: b.diffGoneFromList(uri.KindTerm),
		Sidebar:  sb,
		Terms:    cards,
		Contexts: contexts,
	}); err != nil {
		return err
	}
	fmt.Printf("  %s\n", strings.TrimPrefix(outPath, b.OutDir+"/"))
	return nil
}

// resolveTermCards turns referenced term references (from a story map or example
// mapping) into pink sticky cards. A reference with a matching term file links
// to the term's page; an unresolved one renders as a plain card showing the
// reference, mirroring how keyless story cards degrade. prefix is the way back
// to the output root from the page the cards are drawn on.
func (b *Builder) resolveTermCards(refs []string, prefix string) []termCard {
	var cards []termCard
	for _, ref := range refs {
		cards = append(cards, b.resolveTermCard(ref, prefix))
	}
	return cards
}

// nameDomainRules puts under each term the domain rules the implementation
// keeps for it, so a board can show them as known beforehand without the
// mapping writing anything: which rules a term has is read from the reports.
// cards are the ones resolveTermCards made from refs, in the same order.
func (b *Builder) nameDomainRules(cards []termCard, refs []string, rules *codification.Index, prefix string) {
	for i, ref := range refs {
		if i >= len(cards) || cards[i].Href == "" {
			continue
		}
		ctx, key, ok := uri.SplitTermRef(ref)
		if !ok {
			continue
		}
		for _, r := range rules.For(uri.Term(ctx, key)) {
			name := r.Key
			if len(r.Names) > 0 {
				name = r.Names[0]
			}
			cards[i].DomainRules = append(cards[i].DomainRules, termDomainRule{
				Name: name,
				Href: prefix + uri.TermPage(ctx, key) + "#" + domainRuleAnchor(r.Key),
			})
		}
	}
}

// resolveTermCard resolves one reference — "{ctx}/{term-key}" or "{term-key}".
// The context stays on the card even when the term resolves: two contexts can
// hold the same word for different things, so a sticky showing only the display
// name would not say which of them is meant.
func (b *Builder) resolveTermCard(ref, prefix string) termCard {
	ctx, key, ok := uri.SplitTermRef(ref)
	if !ok {
		return termCard{Name: ref}
	}
	path := filepath.Join(b.UbiquitousDir, ctx, key+".md")
	if _, err := os.Stat(path); err != nil {
		return termCard{Name: key, Ctx: ctx}
	}
	card := termCard{Name: key, Ctx: ctx, Href: prefix + uri.TermPage(ctx, key)}
	term, err := parser.ParseTerm(b.UbiquitousDir, ref)
	if err == nil && term.Name != "" {
		card.Name = term.Name
	}
	return card
}
