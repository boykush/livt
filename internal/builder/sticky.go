package builder

import (
	"slices"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
)

// The templates of an example mapping's stickies take the sticky's own subject
// beside the board it is on: a sticky's anchor and its mark in a diff are read
// off the board.

// ruleGroup is one rule and the examples under it. Index tells apart what the
// folds of a page's rules control.
type ruleGroup struct {
	mappingView
	Index int
	Rule  domain.Rule
}

// exampleSticky is one example of Rule.
type exampleSticky struct {
	mappingView
	Rule    domain.Rule
	Example domain.Example
}

type questionSticky struct {
	mappingView
	Question domain.Question
}

func (v mappingView) RuleGroup(index int, rule domain.Rule) ruleGroup {
	return ruleGroup{mappingView: v, Index: index, Rule: rule}
}

// Open says the row starts unfolded: an example under it carries a mark, which
// folded away nobody would find.
func (g ruleGroup) Open() bool {
	return g.List && slices.ContainsFunc(g.Rule.Examples, func(ex domain.Example) bool {
		return g.DiffMarks[uri.Example(g.Mapping.StoryKey.Value, g.Rule.ID, ex.ID)] != nil
	})
}

func (v mappingView) ExampleSticky(rule domain.Rule, example domain.Example) exampleSticky {
	return exampleSticky{mappingView: v, Rule: rule, Example: example}
}

func (v mappingView) QuestionSticky(question domain.Question) questionSticky {
	return questionSticky{mappingView: v, Question: question}
}
