package lint

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

// md reads a body with the extensions the site renders it with, so what is
// counted as prose here is what a reader of the page reads as prose.
var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

// length is how long a body's prose is, in full-width characters. A half-width
// character is half of one: a Japanese sentence and an English one that say
// the same thing then come out at a similar length, and a text that mixes the
// two needs nobody to say which language it is in. Half a character left over
// is rounded up, so a length over the limit never reads as equal to it.
func length(body string) int {
	return (halfWidths(body) + 1) / 2
}

// halfWidths counts prose only. A code block, which is where a diagram is
// written, an image, and an address are not sentences, and a limit that
// counted them would discourage exactly what keeps a definition short.
func halfWidths(body string) int {
	source := []byte(body)
	total := 0
	_ = ast.Walk(md.Parser().Parse(text.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock, *ast.RawHTML, *ast.Image, *ast.AutoLink:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			for _, r := range string(n.Segment.Value(source)) {
				total += width(r)
			}
		}
		return ast.WalkContinue, nil
	})
	return total
}

// width is 2 for a full-width character and 1 for a half-width one. The
// scripts written full-width start at Hangul Jamo; before it, only the general
// punctuation Japanese also uses (…, —, “ ”) is taken as full-width. Half-width
// katakana and its neighbours are the exception after it.
func width(r rune) int {
	switch {
	case r >= 0x2010 && r <= 0x2027:
		return 2
	case r < 0x1100, r >= 0x1200 && r < 0x2E80, r >= 0xFF61 && r <= 0xFFDC:
		return 1
	}
	return 2
}
