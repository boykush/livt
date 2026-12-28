package builder

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/uri"
)

const mermaidLibrary = "/npm/mermaid@"

// The browser draws over the code, so each page has to hold both the code and
// the script that looks for it.
func TestPagesThatShowABodyDrawItsMermaid(t *testing.T) {
	const body = "本文\n\n```mermaid\nflowchart LR\n  a --> b\n```\n"
	const code = "<pre><code class=\"language-mermaid\">flowchart LR\n  a --&gt; b\n</code></pre>"
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.OpportunitiesDir, "pay.md"), "---\nname: 支払い\n---\n\n"+body)
	writeFile(t, filepath.Join(b.StoriesDir, "refund.md"), "---\nname: 返金\n---\n\n"+body)
	writeFile(t, filepath.Join(b.UbiquitousDir, "order.md"), "---\nname: 注文\ndefinition: 定義\n---\n\n"+body)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"opportunities.html", uri.OpportunityPage("pay"), uri.StoryPage("refund"), uri.TermPage("", "order")} {
		html := readPage(t, b, page)
		if !strings.Contains(html, code) || !strings.Contains(html, mermaidLibrary) {
			t.Errorf("%s does not hold the diagram's code and the script that draws it", page)
		}
	}
	if strings.Contains(readPage(t, b, "index.html"), mermaidLibrary) {
		t.Error("a page that shows no body carries the script")
	}
}

// Each side of a changed diagram is a whole one: a part of its code would not draw.
func TestDiffKeepsBothSidesOfAChangedMermaidWhole(t *testing.T) {
	ctx := func(v string) diff.Line { return prose(diff.OpContext, v) }
	html := renderedDiff(t, &diff.Result{Changes: []diff.Change{{
		URI: uri.Story("refund"), Kind: uri.KindStory, Became: diff.BecameChanged,
		Lines: []diff.Line{ctx("```mermaid"), ctx("flowchart LR"), prose(diff.OpDel, "  a --> b"), prose(diff.OpAdd, "  a --> c"), ctx("```")},
	}}})
	for _, side := range []string{"b", "c"} {
		if want := "<pre><code class=\"language-mermaid\">flowchart LR\n  a --&gt; " + side + "\n</code></pre>"; !strings.Contains(html, want) {
			t.Errorf("the diff does not hold %q", want)
		}
	}
	if !strings.Contains(html, mermaidLibrary) {
		t.Error("the diff page does not carry the script that draws the diagrams")
	}
}
