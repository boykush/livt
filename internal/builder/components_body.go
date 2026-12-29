package builder

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

const (
	sampleBody = "購入者として\n発送される前の注文をキャンセルしたい\nそうすれば、買い直しをすぐに始められる\n\n" +
		"- 発送の準備中も含む\n- 代金は**元の支払い方法**に戻す\n"
	sampleDiagram = "注文は、次の順に進む。\n\n```mermaid\nflowchart LR\n  A[受付] --> B[準備]\n  B --> C[発送]\n```\n"
	// The label is never closed, so Mermaid cannot read it.
	sampleBrokenDiagram = "注文は、次の順に進む。\n\n```mermaid\nflowchart LR\n  A[受付 --> B[準備]\n```\n"
	sampleLinkedLine    = "代金の扱いは、[" + sampleTerm + "](livt://ubiquitous/sales/order)の状態で決まる。"
)

// bodyTextStates lists the Markdown body of a livt resource on its own page.
func bodyTextStates() []ComponentState {
	return []ComponentState{
		bodyTextState("text", sampleBody),
		bodyTextState("link", sampleLinkedLine),
		bodyTextState("diagram", sampleDiagram),
		bodyTextState("diagram-that-cannot-be-drawn", sampleBrokenDiagram),
	}
}

// bodyTextDiffStates lists a body on the two sides of a diff.
func bodyTextDiffStates() []ComponentState {
	line := func(op diff.Op, value string, parts ...diff.Part) diff.Line {
		return diff.Line{Op: op, Field: diff.Field{Value: value, Prose: true}, Parts: parts}
	}
	same := func(value string) diff.Line { return line(diff.OpContext, value) }
	return []ComponentState{
		bodyTextDiffState("changed-line", []diff.Line{
			same("購入者として"),
			line(diff.OpDel, "発送される前の注文をキャンセルしたい", diff.Part{Text: "発送"}, diff.Part{Text: "される", Changed: true}, diff.Part{Text: "前の注文をキャンセルしたい"}),
			line(diff.OpAdd, "発送の準備前の注文をキャンセルしたい", diff.Part{Text: "発送"}, diff.Part{Text: "の準備", Changed: true}, diff.Part{Text: "前の注文をキャンセルしたい"}),
			same("そうすれば、買い直しをすぐに始められる"),
		}),
		bodyTextDiffState("added-link", []diff.Line{
			same("購入者として"), same("発送される前の注文をキャンセルしたい"), same(""),
			line(diff.OpAdd, sampleLinkedLine),
		}),
		bodyTextDiffState("changed-diagram", []diff.Line{
			same("注文は、次の順に進む。"), same(""),
			same("```mermaid"), same("flowchart LR"), same("  A[受付] --> B[準備]"),
			line(diff.OpDel, "  B --> C[発送]"),
			line(diff.OpAdd, "  B --> C[検品]"), line(diff.OpAdd, "  C --> D[発送]"),
			same("```"),
		}),
	}
}

func bodyTextState(state, body string) ComponentState {
	return ComponentState{Component: "body-text", State: state, render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
		b, remove, err := sampleTermBuilder()
		if err != nil {
			return "", err
		}
		defer remove()
		return withMermaidScript(set, "body-text", b.markdown(body, "", ""))
	}}
}

// bodyTextDiffState is a story whose body changed, as the diff page compares it.
func bodyTextDiffState(state string, lines []diff.Line) ComponentState {
	return ComponentState{Component: "body-text-diff", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
		var style bytes.Buffer
		if err := set.ExecuteTemplate(&style, "diff-style", nil); err != nil {
			return "", err
		}
		b, remove, err := sampleTermBuilder()
		if err != nil {
			return "", err
		}
		defer remove()
		b.Lang = i18n.Lang(cat.Msg("lang.code"))
		item, err := withMermaidScript(set, "diff-item", b.diffItem(diff.Change{
			URI: uri.Story(sampleStoryKey), Kind: uri.KindStory, Title: sampleStory, Page: "#" + sampleStoryKey,
			Became: diff.BecameChanged, Lines: lines,
		}))
		return template.HTML(style.String()) + item, err //nolint:gosec // livt's own template
	}}
}

// sampleTermBuilder reads a livt repository of one term, since a body links only
// to a resource the repository holds. remove deletes it.
func sampleTermBuilder() (b *Builder, remove func(), err error) {
	dir, err := os.MkdirTemp("", "livt-sample-")
	if err != nil {
		return nil, nil, err
	}
	remove = func() { _ = os.RemoveAll(dir) }
	term := filepath.Join(dir, "sales", "order.md")
	if err := os.MkdirAll(filepath.Dir(term), 0o750); err != nil {
		remove()
		return nil, nil, err
	}
	if err := os.WriteFile(term, []byte("---\nname: "+sampleTerm+"\n---\n"), 0o600); err != nil {
		remove()
		return nil, nil, err
	}
	return &Builder{UbiquitousDir: dir}, remove, nil
}

func withMermaidScript(set *template.Template, name string, dot any) (template.HTML, error) {
	var buf bytes.Buffer
	if err := set.ExecuteTemplate(&buf, name, dot); err != nil {
		return "", err
	}
	if err := set.ExecuteTemplate(&buf, "mermaid-script", nil); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}
