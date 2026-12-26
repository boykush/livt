package builder

import (
	"fmt"
	"sort"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
)

// The board's columns: a sticky is 180px wide and the next one starts 16px
// after it. The arrows are drawn to the same measure, so they meet the columns
// the stylesheet lays out.
const (
	boardColumn = 180
	boardPitch  = boardColumn + 16
	// arrowLead is how far an arrow runs before it may turn and after it has
	// turned, and arrowLane is the room one turning arrow's level takes.
	arrowLead = 14
	arrowLane = 12
	arrowTail = 34
	// arrowSpread parts the arrows that reach the same rule.
	arrowSpread = 20
)

// boardPremise is a design rule or domain rule one of the board's rules points
// at, drawn as a sticky of its own above the rules. It has no id and no
// examples: those belong to the story's rules, and the sticky only names what
// they rest on and leads to where it is written.
type boardPremise struct {
	// Node is what the arrows and the page's script know the sticky by.
	Node string
	// Domain tells a domain rule from a design rule.
	Domain bool
	Key    string
	// Name is empty when nothing holds the key; the sticky then shows the key
	// as written.
	Name string
	Href string
	// Term is the name of the term a domain rule is about.
	Term string
}

// boardArrow joins a premise to a rule that points at it.
type boardArrow struct {
	From   string
	To     string
	Domain bool
	Path   string
	Head   string
}

// boardLinks is the row of premises and the arrows under it.
type boardLinks struct {
	Premises []boardPremise
	Arrows   []boardArrow
	Width    int
	Height   int
}

// linkBoard lays out what the board's rules point at. Each premise appears
// once, in the order of the first rule that points at it, so most arrows run
// straight down or a short way across. An arrow that has to cross runs on its
// premise's own level in the gap between the two rows, so it never passes over
// a sticky.
func linkBoard(em *domain.ExampleMapping, domainRuleHrefs, domainRuleTerms map[string]string) boardLinks {
	var links boardLinks
	if em == nil {
		return links
	}
	type edge struct{ premise, rule int }
	var edges []edge
	index := map[string]int{}
	add := func(p boardPremise, rule int) {
		id := "design:" + p.Key
		if p.Domain {
			id = "domain:" + p.Key
		}
		at, seen := index[id]
		if !seen {
			at = len(links.Premises)
			index[id] = at
			p.Node = fmt.Sprintf("p%d", at)
			links.Premises = append(links.Premises, p)
		}
		edges = append(edges, edge{at, rule})
	}
	for ri, r := range em.Rules {
		for _, ref := range r.DesignRules {
			p := boardPremise{Key: ref.Key, Name: ref.Name}
			if ref.Found {
				p.Href = "../" + uri.DesignRulePage(ref.Key)
			}
			add(p, ri)
		}
		for _, ref := range r.DomainRules {
			p := boardPremise{Domain: true, Key: ref.Key, Href: domainRuleHrefs[ref.Key], Term: domainRuleTerms[ref.Key]}
			if len(ref.Names) > 0 {
				p.Name = ref.Names[0]
			}
			add(p, ri)
		}
	}
	if len(links.Premises) == 0 {
		return links
	}

	// Arrows that reach the same rule land side by side, in the order of the
	// premises they come from.
	incoming := map[int][]int{}
	for _, e := range edges {
		incoming[e.rule] = append(incoming[e.rule], e.premise)
	}
	landing := func(e edge) int {
		from := incoming[e.rule]
		sort.Ints(from)
		at := sort.SearchInts(from, e.premise)
		return e.rule*boardPitch + boardColumn/2 + (2*at-(len(from)-1))*arrowSpread/2
	}
	lanes := map[int]int{}
	for _, e := range edges {
		if _, has := lanes[e.premise]; !has && landing(e) != e.premise*boardPitch+boardColumn/2 {
			lanes[e.premise] = len(lanes)
		}
	}
	links.Height = arrowLead + arrowLane*len(lanes) + arrowTail
	columns := max(len(links.Premises), len(em.Rules))
	links.Width = columns*boardPitch - (boardPitch - boardColumn)

	tip := links.Height - 2
	for _, e := range edges {
		p := links.Premises[e.premise]
		from, to := e.premise*boardPitch+boardColumn/2, landing(e)
		path := fmt.Sprintf("M%d 0V%d", from, tip-8)
		if from != to {
			level := arrowLead + arrowLane*lanes[e.premise]
			path = fmt.Sprintf("M%d 0V%dH%dV%d", from, level, to, tip-8)
		}
		links.Arrows = append(links.Arrows, boardArrow{
			From: p.Node, To: em.Rules[e.rule].ID, Domain: p.Domain, Path: path,
			Head: fmt.Sprintf("M%d %dL%d %dL%d %dZ", to-5, tip-9, to, tip, to+5, tip-9),
		})
	}
	return links
}
