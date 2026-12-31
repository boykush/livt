package diff

import "github.com/boykush/livt/internal/domain"

// Pair is one row of a comparison: a field as the base has it and as the head has
// it, by their places in the two lists. A side with nothing in the row is -1.
type Pair struct {
	Before, After int
}

// Weights of a pairing. The same words are the same thing, whatever its key says;
// a key holds on to one reworded past recognition.
const (
	sameWords = 3.0
	sameKey   = 2.0
)

// Align sets two lists level, each kept in its own order: what both hold, then what
// carries the same key, then what is similar enough to be one thing reworded. What
// is left stands in a row of its own.
func Align(before, after []Field) []Pair {
	weight := make([][]float64, len(before))
	for i, a := range before {
		weight[i] = make([]float64, len(after))
		for j, b := range after {
			weight[i][j] = pairing(a, b)
		}
	}
	best := make([][]float64, len(before)+1)
	for i := range best {
		best[i] = make([]float64, len(after)+1)
	}
	for i := len(before) - 1; i >= 0; i-- {
		for j := len(after) - 1; j >= 0; j-- {
			best[i][j] = max(best[i+1][j], best[i][j+1])
			if w := weight[i][j]; w > 0 {
				best[i][j] = max(best[i][j], w+best[i+1][j+1])
			}
		}
	}
	var pairs []Pair
	i, j := 0, 0
	for i < len(before) && j < len(after) {
		w := weight[i][j]
		switch {
		case w > 0 && best[i][j] == w+best[i+1][j+1]:
			pairs = append(pairs, Pair{Before: i, After: j})
			i, j = i+1, j+1
		case best[i+1][j] >= best[i][j+1]:
			pairs = append(pairs, Pair{Before: i, After: -1})
			i++
		default:
			pairs = append(pairs, Pair{Before: -1, After: j})
			j++
		}
	}
	for ; i < len(before); i++ {
		pairs = append(pairs, Pair{Before: i, After: -1})
	}
	for ; j < len(after); j++ {
		pairs = append(pairs, Pair{Before: -1, After: j})
	}
	return pairs
}

// pairing is how strongly two fields are one thing, 0 when nothing says they are.
func pairing(a, b Field) float64 {
	switch {
	case a.same(b):
		return sameWords
	case a.Label != b.Label:
		return 0
	case a.Key != "" && a.Key == b.Key:
		return sameKey
	}
	if share := similarity([]rune(a.Value), []rune(b.Value)); share >= similarEnough || grew(a.Value, b.Value) {
		return share
	}
	return 0
}

// Reworded is a paired field's two lines, broken down to what moved.
func Reworded(before, after Field) (del, add Line) {
	del, add = Line{Op: OpDel, Field: before}, Line{Op: OpAdd, Field: after}
	if d, a, ok := parts(before.Value, after.Value); ok {
		del.Parts, add.Parts = d, a
	}
	return del, add
}

// Sides are a change's fields as each revision holds them.
func (c Change) Sides() (before, after []Field) {
	for _, l := range c.Lines {
		if l.Op != OpAdd {
			before = append(before, l.Field)
		}
		if l.Op != OpDel {
			after = append(after, l.Field)
		}
	}
	return before, after
}

// provisional says whether an entry is a rule not agreed yet.
func provisional(e Entry) bool {
	for _, f := range e.Fields {
		if f.Provisional() {
			return true
		}
	}
	return false
}

// Provisional says whether the field is the status of a provisional rule.
func (f Field) Provisional() bool {
	return f == StatusField(domain.RuleProposed)
}

// StatusField is the line that says how a rule stands.
func StatusField(s domain.RuleStatus) Field { return labelled(LabelStatus, statusPrefix+string(s)) }

// CanvasLabel is the label of what sits in a canvas box.
func CanvasLabel(box string) string { return canvasLabelPrefix + box }
