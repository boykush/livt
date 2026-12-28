package builder

import (
	"bytes"
	"fmt"
	"html/template"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
)

// diffMD is md with one more inline node, the span that marks a changed run.
var diffMD = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(
		html.WithHardWraps(),
		renderer.WithNodeRenderers(util.Prioritized(diffSpanRenderer{}, 500)),
	),
)

var kindDiffSpan = ast.NewNodeKind("DiffSpan")

// diffSpan wraps text that changed, in the classes the diff page's own lines
// already use, so a body reads with the same red and green as a rule.
type diffSpan struct {
	ast.BaseInline
	Class string
}

func (n *diffSpan) Kind() ast.NodeKind { return kindDiffSpan }

func (n *diffSpan) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Class": n.Class}, nil)
}

type diffSpanRenderer struct{}

func (diffSpanRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindDiffSpan, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(`<span class="` + n.(*diffSpan).Class + `">`)
		} else {
			_, _ = w.WriteString("</span>")
		}
		return ast.WalkContinue, nil
	})
}

// proseMarks says, per source line of a body, how it changed: the class its
// text takes, and the byte ranges inside it that moved.
type proseMarks struct {
	starts []int
	class  []string
	blank  []bool
	moved  [][][2]int
}

func newProseMarks(lines []diff.Line) (string, proseMarks) {
	var src strings.Builder
	m := proseMarks{class: make([]string, len(lines)), blank: make([]bool, len(lines)), moved: make([][][2]int, len(lines))}
	for i, l := range lines {
		start := src.Len()
		m.starts = append(m.starts, start)
		src.WriteString(l.Field.Value)
		m.blank[i] = strings.TrimSpace(l.Field.Value) == ""
		if i < len(lines)-1 {
			src.WriteByte('\n')
		}
		switch l.Op {
		case diff.OpAdd:
			m.class[i] = "diff-add"
		case diff.OpDel:
			m.class[i] = "diff-del"
		default:
			continue
		}
		if len(l.Parts) == 0 {
			continue
		}
		m.class[i] += " reworded"
		at := start
		for _, p := range l.Parts {
			if p.Changed {
				m.moved[i] = append(m.moved[i], [2]int{at, at + len(p.Text)})
			}
			at += len(p.Text)
		}
	}
	return src.String(), m
}

// lineAt is the source line an offset falls on.
func (m proseMarks) lineAt(offset int) int {
	return sort.Search(len(m.starts), func(i int) bool { return m.starts[i] > offset }) - 1
}

// diffProse renders a run of body lines as the markdown they are, with each
// changed line's text marked inline rather than its block: a story's three
// lines are one paragraph, and only the line that moved should colour. What did
// not change is tucked behind a count of its lines, unless whole says that the
// body itself came or went and so is all change.
//
// livt:design-rule livt://design-rule/diffs-omit-unchanged-body-text
func (b *Builder) diffProse(lines []diff.Line, sourceDir string, whole bool) template.HTML {
	src, marks := newProseMarks(lines)
	source := []byte(src)
	doc := diffMD.Parser().Parse(text.NewReader(source))

	var links []*ast.Link
	var texts []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			links = append(links, n)
		case *ast.CodeSpan:
			// Its renderer reads its children as plain text, so it is marked
			// whole from outside.
			texts = append(texts, n)
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			texts = append(texts, n)
		}
		return ast.WalkContinue, nil
	})
	for _, l := range links {
		b.resolveLink(l, sourceDir, "")
	}
	for _, n := range texts {
		markText(n, marks)
	}

	var buf bytes.Buffer
	for _, run := range proseRuns(doc, marks, whole) {
		var part bytes.Buffer
		for _, n := range run.blocks {
			if err := diffMD.Renderer().Render(&part, source, n); err != nil {
				return template.HTML(template.HTMLEscapeString(src))
			}
		}
		if run.folded == 0 {
			buf.Write(part.Bytes())
			continue
		}
		fmt.Fprintf(&buf, `<details class="diff-fold"><summary>%s</summary>%s</details>`,
			template.HTMLEscapeString(fmt.Sprintf(i18n.Of(b.Lang).Msg("diff.fold"), run.folded)), part.Bytes())
	}
	return template.HTML(buf.String()) //nolint:gosec // goldmark escapes raw HTML without WithUnsafe
}

// markText wraps a text node's changed runs in diffSpans, splitting it where a
// moved range starts or ends.
func markText(n ast.Node, m proseMarks) {
	if cs, ok := n.(*ast.CodeSpan); ok {
		first, _ := cs.FirstChild().(*ast.Text)
		if first == nil {
			return
		}
		if class := m.class[m.lineAt(first.Segment.Start)]; class != "" {
			wrap(cs, &diffSpan{Class: class})
		}
		return
	}
	t := n.(*ast.Text)
	line := m.lineAt(t.Segment.Start)
	if line < 0 || m.class[line] == "" {
		return
	}
	cuts := []int{t.Segment.Start, t.Segment.Stop}
	for _, r := range m.moved[line] {
		for _, c := range r {
			if c > t.Segment.Start && c < t.Segment.Stop {
				cuts = append(cuts, c)
			}
		}
	}
	sort.Ints(cuts)
	span := &diffSpan{Class: m.class[line]}
	var last *ast.Text
	for i := 0; i+1 < len(cuts); i++ {
		if cuts[i] == cuts[i+1] {
			continue
		}
		piece := ast.NewTextSegment(text.NewSegment(cuts[i], cuts[i+1]))
		piece.SetRaw(t.IsRaw())
		last = piece
		if inRanges(cuts[i], m.moved[line]) {
			moved := &diffSpan{Class: "moved"}
			moved.AppendChild(moved, piece)
			span.AppendChild(span, moved)
		} else {
			span.AppendChild(span, piece)
		}
	}
	if last == nil {
		return
	}
	last.SetSoftLineBreak(t.SoftLineBreak())
	last.SetHardLineBreak(t.HardLineBreak())
	t.Parent().ReplaceChild(t.Parent(), t, span)
}

func wrap(n ast.Node, span *diffSpan) {
	parent := n.Parent()
	parent.ReplaceChild(parent, n, span)
	span.AppendChild(span, n)
}

func inRanges(at int, ranges [][2]int) bool {
	for _, r := range ranges {
		if at >= r[0] && at < r[1] {
			return true
		}
	}
	return false
}

// proseRun is a stretch of a body, folded when none of it changed.
type proseRun struct {
	blocks []ast.Node
	folded int
}

// proseUnit is the least of a body that is shown or folded by itself: a line of
// a paragraph, an item of a list, or a block that cannot be cut without
// changing how it reads. A line or an item keeps the block it was cut from in
// from, and its own nodes in nodes.
type proseUnit struct {
	from  ast.Node
	nodes []ast.Node
	start int
	// number is an ordered list item's own.
	number int
}

// proseRuns groups a body's units by whether any of their source lines changed,
// and folds the groups that did not.
func proseRuns(doc ast.Node, m proseMarks, whole bool) []proseRun {
	units := proseUnits(doc, m)
	if whole {
		return []proseRun{{blocks: joined(units)}}
	}
	var runs []proseRun
	for i := 0; i < len(units); {
		changed, _ := m.within(units, i)
		lines, j := 0, i
		for ; j < len(units); j++ {
			c, n := m.within(units, j)
			if c != changed {
				break
			}
			lines += n
		}
		run := proseRun{blocks: joined(units[i:j])}
		if !changed {
			run.folded = lines
		}
		runs = append(runs, run)
		i = j
	}
	return runs
}

// within says whether any line of a unit changed, and how many lines it has.
// Blank lines are neither: they part the text and say nothing themselves.
func (m proseMarks) within(units []proseUnit, i int) (changed bool, lines int) {
	end := len(m.class)
	if i+1 < len(units) {
		end = units[i+1].start
	}
	for l := units[i].start; l < end; l++ {
		if m.blank[l] {
			continue
		}
		lines++
		changed = changed || m.class[l] != ""
	}
	return changed, lines
}

func proseUnits(doc ast.Node, m proseMarks) []proseUnit {
	var units []proseUnit
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		at, ok := firstOffset(n)
		if !ok {
			continue
		}
		start := m.lineAt(at)
		var cut []proseUnit
		switch n := n.(type) {
		case *ast.Paragraph:
			cut = paragraphLines(n, start)
		case *ast.List:
			cut = listItems(n, m)
		case *ast.FencedCodeBlock:
			// The fence stands on the line above the code.
			start--
		}
		if cut == nil {
			cut = []proseUnit{{nodes: []ast.Node{n}, start: start}}
		}
		units = append(units, cut...)
	}
	return units
}

// paragraphLines cuts a paragraph at its line breaks. One that has a break
// inside emphasis or a link stays whole, since a cut there would split the
// mark-up around it.
func paragraphLines(p *ast.Paragraph, start int) []proseUnit {
	units := []proseUnit{{from: p, start: start}}
	for c := p.FirstChild(); c != nil; c = c.NextSibling() {
		last := &units[len(units)-1]
		last.nodes = append(last.nodes, c)
		breaks := lineBreaks(c)
		if breaks == 0 {
			continue
		}
		_, isText := c.(*ast.Text)
		_, isSpan := c.(*diffSpan)
		if breaks > 1 || !isText && !isSpan {
			return nil
		}
		units = append(units, proseUnit{from: p, start: last.start + 1})
	}
	return units
}

func lineBreaks(n ast.Node) int {
	count := 0
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := n.(*ast.Text); ok && entering && (t.SoftLineBreak() || t.HardLineBreak()) {
			count++
		}
		return ast.WalkContinue, nil
	})
	return count
}

// listItems cuts a list into its items. A list with an empty item stays whole,
// since nothing says which line that item is on.
func listItems(l *ast.List, m proseMarks) []proseUnit {
	var units []proseUnit
	for item := l.FirstChild(); item != nil; item = item.NextSibling() {
		at, ok := firstOffset(item)
		if !ok {
			return nil
		}
		units = append(units, proseUnit{from: l, nodes: []ast.Node{item}, start: m.lineAt(at), number: l.Start + len(units)})
	}
	return units
}

// joined puts neighbouring units cut from one block back into one block of its
// kind. An ordered list picks up its numbering where the cut fell.
func joined(units []proseUnit) []ast.Node {
	var blocks []ast.Node
	for i, u := range units {
		if u.from == nil {
			blocks = append(blocks, u.nodes...)
			continue
		}
		if i == 0 || units[i-1].from != u.from {
			blocks = append(blocks, emptied(u))
		}
		block := blocks[len(blocks)-1]
		for _, n := range u.nodes {
			block.AppendChild(block, n)
		}
	}
	for _, b := range blocks {
		if b.Kind() == ast.KindParagraph {
			endLine(b)
		}
	}
	return blocks
}

// endLine drops the line break a paragraph would otherwise end on, once it has
// been cut before the line that break led to.
func endLine(n ast.Node) {
	for n.LastChild() != nil {
		n = n.LastChild()
	}
	if t, ok := n.(*ast.Text); ok {
		t.SetSoftLineBreak(false)
		t.SetHardLineBreak(false)
	}
}

func emptied(u proseUnit) ast.Node {
	l, ok := u.from.(*ast.List)
	if !ok {
		return ast.NewParagraph()
	}
	list := ast.NewList(l.Marker)
	list.IsTight = l.IsTight
	list.Start = u.number
	return list
}

// firstOffset is where a block's source starts, from its own lines or, for a
// container, from the first thing inside it that has any.
func firstOffset(n ast.Node) (int, bool) {
	if t, ok := n.(*ast.Text); ok {
		return t.Segment.Start, true
	}
	if n.Type() == ast.TypeBlock && n.Lines().Len() > 0 {
		return n.Lines().At(0).Start, true
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if at, ok := firstOffset(c); ok {
			return at, true
		}
	}
	return 0, false
}
