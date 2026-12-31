package builder

import (
	"fmt"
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
			Definition:  b.markdown(t.Definition, filepath.Join(b.UbiquitousDir, t.Ctx), ""),
			DomainRules: b.domainRuleRows(rules.For(termURI), nil, ""),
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
		DiffGone: b.diffGoneFromList(uri.KindTerm, uri.KindDomainRule),
		Sidebar:  sb,
		Terms:    cards,
		Contexts: contexts,
	}); err != nil {
		return err
	}
	fmt.Printf("  %s\n", strings.TrimPrefix(outPath, b.OutDir+"/"))
	return nil
}

// resolveTermCards turns the term references of a board (an opportunity canvas, a
// story map or an example mapping) into the lines of its terms' sticky. A
// reference with a matching term file links to the term's page; an unresolved
// one shows the reference without a link, mirroring how keyless story cards
// degrade. prefix is the way back to the output root from the page the sticky is
// drawn on.
func (b *Builder) resolveTermCards(refs []string, prefix string) []termCard {
	var cards []termCard
	for _, ref := range refs {
		cards = append(cards, b.resolveTermCard(ref, prefix))
	}
	return cards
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
