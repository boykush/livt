package builder

import (
	"strconv"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

// diffSheetView is a canvas or a story map compared as it is read: a canvas box by
// box, a map activity by activity. What stands on both sides is level, so a reader
// goes across and never looks for the other half.
type diffSheetView struct {
	Anchor string
	// Added says that there was nothing before.
	Added   bool
	Comment string
	Blocks  []diffBlockView
}

// diffBlockView is one part of the sheet. Changed is what sets it apart from the
// parts that only stand around the change.
type diffBlockView struct {
	Number  string
	Heading string
	Face    string
	Changed bool
	Rows    []diffRowView
}

// diffRowView is one sticky before and after, nil on a side that has none.
type diffRowView struct {
	Before *diffNoteView
	After  *diffNoteView
}

type diffNoteView struct {
	diffLineView
	Tone string
	// Kind says what sort of sticky it is, where the block's heading does not.
	Kind string
	// Depth is how far under the one above it the sticky hangs.
	Depth int
}

// diffSheet lays out a change to a canvas or a story map, nil for any other kind. A
// withdrawal is read from the words it left, as every kind's is.
func (b *Builder) diffSheet(c diff.Change) *diffSheetView {
	if c.Became == diff.BecameWithdrawn {
		return nil
	}
	before, after := c.Sides()
	var blocks []diffBlockView
	switch c.Kind {
	case uri.KindOpportunityCanvas:
		blocks = b.canvasBlocks(before, after)
	case uri.KindStoryMap:
		blocks = b.storyMapBlocks(before, after)
	default:
		return nil
	}
	return &diffSheetView{
		Anchor:  diffAnchor(c.URI),
		Added:   c.Became == diff.BecameAdded,
		Comment: b.commentHref(c.Path, c.Line, "R"),
		Blocks:  blocks,
	}
}

// canvasZoneFaces are the canvas's three panels, in the colours of its sheet.
var canvasZoneFaces = map[string]string{
	domain.ZoneFacts:    "bg-rose-50",
	domain.ZoneSolution: "bg-sky-50",
	domain.ZoneValue:    "bg-emerald-50",
}

const canvasNoteTone = "bg-white border border-gray-200"

// canvasBlocks are the boxes in the order they are filled in, without one that is
// empty on both sides.
func (b *Builder) canvasBlocks(before, after []diff.Field) []diffBlockView {
	var blocks []diffBlockView
	for _, box := range (&domain.OpportunityCanvas{}).Boxes() {
		block := b.diffBlock(diff.CanvasLabel(box.Key), canvasNoteTone, before, after)
		block.Number, block.Face = strconv.Itoa(box.Number), canvasZoneFaces[box.Zone]
		blocks = append(blocks, block)
	}
	return held(append(blocks, b.termsBlock(before, after)))
}

func (b *Builder) termsBlock(before, after []diff.Field) diffBlockView {
	return b.diffBlock(diff.LabelTerms, "bg-sticky-term", before, after)
}

// diffBlock is a part made of the fields under one label.
func (b *Builder) diffBlock(label, tone string, before, after []diff.Field) diffBlockView {
	block := diffBlockView{}
	if label != "" {
		block.Heading = i18n.Of(b.Lang).Msg(label)
	}
	before, after = labelledBy(label, before), labelledBy(label, after)
	for _, p := range diff.Align(before, after) {
		block.add(diffRow(at(before, p.Before), at(after, p.After), diffNoteView{Tone: tone}))
	}
	return block
}

func (v *diffBlockView) add(row diffRowView) {
	v.Rows = append(v.Rows, row)
	v.Changed = v.Changed || row.Before == nil || row.After == nil || row.Before.Op != string(diff.OpContext)
}

func held(blocks []diffBlockView) []diffBlockView {
	var kept []diffBlockView
	for _, block := range blocks {
		if len(block.Rows) > 0 {
			kept = append(kept, block)
		}
	}
	return kept
}

func labelledBy(label string, fields []diff.Field) []diff.Field {
	var under []diff.Field
	for _, f := range fields {
		if f.Label == label {
			under = append(under, f)
		}
	}
	return under
}

func at(fields []diff.Field, i int) *diff.Field {
	if i < 0 {
		return nil
	}
	return &fields[i]
}

// diffRow draws what became of one sticky, on the side or sides that have it.
func diffRow(before, after *diff.Field, base diffNoteView) diffRowView {
	note := func(l diff.Line) *diffNoteView {
		n := base
		n.diffLineView = diffLineView{Op: string(l.Op), Text: l.Field.Value, Parts: diffPartViews(l.Parts)}
		return &n
	}
	switch {
	case after == nil:
		return diffRowView{Before: note(diff.Line{Op: diff.OpDel, Field: *before})}
	case before == nil:
		return diffRowView{After: note(diff.Line{Op: diff.OpAdd, Field: *after})}
	case before.Value == after.Value:
		same := diff.Line{Op: diff.OpContext, Field: *after}
		return diffRowView{Before: note(same), After: note(same)}
	}
	del, add := diff.Reworded(*before, *after)
	return diffRowView{Before: note(del), After: note(add)}
}

// storyMapLevels are the map's stickies from the top of the backbone down.
var storyMapLevels = []struct{ label, tone string }{
	{diff.LabelActivity, "bg-sticky-activity font-semibold"},
	{diff.LabelStep, "bg-sticky-user-task font-semibold"},
	{diff.LabelStory, "bg-sticky-story"},
}

// storyMapBlocks are the map's own name and releases, then a block for each
// activity with the user tasks and stories under it.
func (b *Builder) storyMapBlocks(before, after []diff.Field) []diffBlockView {
	blocks := []diffBlockView{
		b.diffBlock("", "bg-sticky-story-map", before, after),
		b.diffBlock(diff.LabelRelease, canvasNoteTone, before, after),
	}
	was, is := branches(diff.LabelActivity, before), branches(diff.LabelActivity, after)
	for _, p := range diff.Align(heads(was), heads(is)) {
		var block diffBlockView
		b.addBranch(&block, 0, branch(was, p.Before), branch(is, p.After))
		blocks = append(blocks, block)
	}
	return held(append(blocks, b.termsBlock(before, after)))
}

// addBranch adds a sticky of the backbone and then what hangs under it, level by
// level, so that a user task moved to another activity leaves one and joins the other.
func (b *Builder) addBranch(block *diffBlockView, depth int, before, after []diff.Field) {
	level := storyMapLevels[depth]
	base := diffNoteView{Tone: level.tone, Kind: i18n.Of(b.Lang).Msg(level.label), Depth: depth}
	block.add(diffRow(first(before), first(after), base))
	if depth+1 == len(storyMapLevels) {
		return
	}
	under := storyMapLevels[depth+1].label
	was, is := branches(under, before), branches(under, after)
	for _, p := range diff.Align(heads(was), heads(is)) {
		b.addBranch(block, depth+1, branch(was, p.Before), branch(is, p.After))
	}
}

// branches cuts a map's fields at each one of a label, with what follows it until
// the next. A field before the first, or of no level of the backbone, is in none.
func branches(label string, fields []diff.Field) [][]diff.Field {
	var cut [][]diff.Field
	for _, f := range fields {
		switch {
		case f.Label == label:
			cut = append(cut, []diff.Field{f})
		case len(cut) > 0 && onBackbone(f):
			cut[len(cut)-1] = append(cut[len(cut)-1], f)
		}
	}
	return cut
}

func onBackbone(f diff.Field) bool {
	for _, level := range storyMapLevels {
		if f.Label == level.label {
			return true
		}
	}
	return false
}

func heads(branches [][]diff.Field) []diff.Field {
	fields := make([]diff.Field, 0, len(branches))
	for _, b := range branches {
		fields = append(fields, b[0])
	}
	return fields
}

func branch(branches [][]diff.Field, i int) []diff.Field {
	if i < 0 {
		return nil
	}
	return branches[i]
}

func first(fields []diff.Field) *diff.Field {
	if len(fields) == 0 {
		return nil
	}
	return &fields[0]
}
