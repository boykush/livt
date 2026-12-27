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

// searchKind is how a kind of item looks in the search, in the colour it has on the
// rest of the site: Face is the mark beside a result's kind and Text that kind's name,
// and Chip is the choice that narrows the results to it.
type searchKind struct {
	ID    string
	Label string
	Face  string
	Text  string
	Chip  string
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
		{searchBoard, "label.board", "bg-gray-400", "text-gray-600", "text-gray-700 bg-gray-50 border-gray-200 hover:bg-gray-100 aria-pressed:bg-gray-600 aria-pressed:border-gray-600"},
		{searchOpportunity, "label.opportunity", "bg-orange-400", "text-orange-700", "text-orange-700 bg-orange-50 border-orange-200 hover:bg-orange-100 aria-pressed:bg-orange-600 aria-pressed:border-orange-600"},
		{searchStory, "label.story", "bg-yellow-400", "text-yellow-800", "text-yellow-800 bg-yellow-50 border-yellow-200 hover:bg-yellow-100 aria-pressed:bg-yellow-700 aria-pressed:border-yellow-700"},
		{searchMapping, "label.example-mapping", "bg-yellow-400", "text-yellow-800", "text-yellow-800 bg-yellow-50 border-yellow-200 hover:bg-yellow-100 aria-pressed:bg-yellow-700 aria-pressed:border-yellow-700"},
		{searchTerm, "glossary.term", "bg-pink-400", "text-pink-700", "text-pink-700 bg-pink-50 border-pink-200 hover:bg-pink-100 aria-pressed:bg-pink-600 aria-pressed:border-pink-600"},
		{searchDesignRule, "mapping.design-rule", "bg-teal-400", "text-teal-700", "text-teal-700 bg-teal-50 border-teal-200 hover:bg-teal-100 aria-pressed:bg-teal-700 aria-pressed:border-teal-700"},
		{searchDomainRule, "label.domain-rule", "bg-slate-400", "text-slate-600", "text-slate-700 bg-slate-100 border-slate-200 hover:bg-slate-200 aria-pressed:bg-slate-600 aria-pressed:border-slate-600"},
		{searchRule, "label.rule", "bg-blue-400", "text-blue-700", "text-blue-700 bg-blue-50 border-blue-200 hover:bg-blue-100 aria-pressed:bg-blue-600 aria-pressed:border-blue-600"},
		{searchProvisional, "label.provisional-rule", "bg-sky-300", "text-sky-700", "text-sky-700 bg-sky-50 border-sky-200 hover:bg-sky-100 aria-pressed:bg-sky-700 aria-pressed:border-sky-700"},
		{searchQuestion, "label.question", "bg-red-400", "text-red-700", "text-red-700 bg-red-50 border-red-200 hover:bg-red-100 aria-pressed:bg-red-600 aria-pressed:border-red-600"},
		{searchExample, "label.example", "bg-green-400", "text-green-700", "text-green-700 bg-green-50 border-green-200 hover:bg-green-100 aria-pressed:bg-green-700 aria-pressed:border-green-700"},
	}
}

// searchView is the search window over a page. Prefix is the way back to the output
// root.
type searchView struct {
	Prefix string
	// Index is the URL of what is searched, and Script of what searches it.
	Index  string
	Script template.URL
	// Query is what the box holds before anything is typed, and Open whether the
	// window is. Both are for showing a state of the component by itself.
	Query string
	Open  bool
}

func newSearchWindow(prefix string) searchView {
	return searchView{Prefix: prefix, Index: prefix + searchPage, Script: template.URL(prefix + searchScript)}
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
