package builder

import (
	_ "embed"
	"html/template"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// searchPage is where the build writes what the site's search looks through.
const searchPage = "search.json"

// searchScript is the script every page searches with, written once for them all.
const searchScript = "search.js"

//go:embed assets/search.js
var searchJS []byte

// searchItem is one thing a search can find. It is plain data, naming its kind
// rather than how the kind looks or is called on the site.
type searchItem struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	// In is what the item is found in, for a kind whose name alone does not
	// say: the story a rule was decided for, the term a domain rule is about.
	In string `json:"in,omitempty"`
	// Line is the one line told of the item, and Body the text searched besides
	// its name.
	Line string `json:"line,omitempty"`
	Body string `json:"body,omitempty"`
	// URL is where the item is read, from the output root.
	URL string `json:"url"`
}

// searchKind is how a kind of item looks among the results.
type searchKind struct {
	ID    string
	Label string
	Face  string
}

const (
	searchBoard       = "board"
	searchOpportunity = "opportunity"
	searchStory       = "story"
	searchMapping     = "mapping"
	searchTerm        = "term"
	searchDesignRule  = "design-rule"
	searchDomainRule  = "domain-rule"
	searchRule        = "rule"
	searchProvisional = "provisional-rule"
	searchQuestion    = "question"
	searchExample     = "example"
)

// searchKinds is every kind there is, in the order equally close results come
// in: what a reader starts from first, and examples last, since there are the most
// of them.
func searchKinds() []searchKind {
	return []searchKind{
		{searchBoard, "label.board", "bg-gray-400"},
		{searchOpportunity, "label.opportunity", "bg-orange-400"},
		{searchStory, "label.story", "bg-yellow-400"},
		{searchMapping, "label.example-mapping", "bg-yellow-400"},
		{searchTerm, "glossary.term", "bg-pink-400"},
		{searchDesignRule, "mapping.design-rule", "bg-teal-400"},
		{searchDomainRule, "label.domain-rule", "bg-slate-400"},
		{searchRule, "label.rule", "bg-blue-400"},
		{searchProvisional, "label.provisional-rule", "bg-red-400"},
		{searchQuestion, "label.question", "bg-red-400"},
		{searchExample, "label.example", "bg-green-400"},
	}
}

// searchView is a place to search from: the home page, or the window over any
// other page. Prefix is the way back to the output root.
type searchView struct {
	Prefix string
	// Index is the URL of what is searched, and Script of what searches it.
	Index  string
	Script template.URL
	// Step is how many results are shown at first.
	Step int
	// Query is what the box holds before anything is typed, and Open whether the
	// window is. Both are for showing a state of the component by itself.
	Query string
	Open  bool
}

func newSearchHome() searchView { return searchView{Index: searchPage, Script: searchScript, Step: 10} }

func newSearchWindow(prefix string) searchView {
	return searchView{Prefix: prefix, Index: prefix + searchPage, Script: template.URL(prefix + searchScript), Step: 6}
}

type homeView struct {
	Sidebar Sidebar
	Search  searchView
}

// plainText is a Markdown body as the words on it, a line for each line written
// and a blank one between blocks.
func plainText(src string) string {
	source := []byte(src)
	var out strings.Builder
	_ = ast.Walk(md.Parser().Parse(text.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			switch n.(type) {
			case *ast.Paragraph, *ast.Heading, *ast.TextBlock:
				out.WriteString("\n")
			}
			if p := n.Parent(); p != nil && p.Kind() == ast.KindDocument {
				out.WriteString("\n")
			}
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Text:
			out.Write(n.Segment.Value(source))
			if n.SoftLineBreak() || n.HardLineBreak() {
				out.WriteString("\n")
			}
		case *ast.AutoLink:
			out.Write(n.Label(source))
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			out.Write(n.Lines().Value(source))
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(out.String())
}

// firstLine and lastLine are of the first paragraph: a definition or a
// statement says itself in its first line, and a story its value in the last.
func firstLine(body string) string {
	line, _, _ := strings.Cut(body, "\n")
	return line
}

func lastLine(body string) string {
	paragraph, _, _ := strings.Cut(body, "\n\n")
	return paragraph[strings.LastIndex(paragraph, "\n")+1:]
}
