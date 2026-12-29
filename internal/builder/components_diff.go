package builder

import (
	"bytes"
	"html/template"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

// resourceDiffStates lists the comparison of livt resources: the list of what
// changed, and the one picked from it.
func resourceDiffStates() []ComponentState {
	return []ComponentState{
		resourceDiffState("several-resources", "", sampleDiff()),
		resourceDiffState("in-a-pull-request", "#pull-request", sampleDiff()),
	}
}

func resourceDiffState(state, pullRequest string, result *diff.Result) ComponentState {
	return ComponentState{Component: "resource-diff", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
		var buf bytes.Buffer
		// It is as wide as the diff page, which has no side menu.
		buf.WriteString(`<style>body > main.max-w-3xl { max-width: none; }</style>`)
		if err := set.ExecuteTemplate(&buf, "diff-style", nil); err != nil {
			return "", err
		}
		b := Builder{Lang: i18n.Lang(cat.Msg("lang.code")), PullRequest: pullRequest}
		if err := set.ExecuteTemplate(&buf, "resource-diff", b.diffSectionViews(result)); err != nil {
			return "", err
		}
		return template.HTML(buf.String()), nil //nolint:gosec // livt's own template
	}}
}

// sampleDiff is one change of each sort: an example reworded under a rule that
// stood still, a term added, and a design rule reworded.
func sampleDiff() *diff.Result {
	text := func(op diff.Op, value string, parts ...diff.Part) diff.Line {
		return diff.Line{Op: op, Field: diff.Field{Value: value}, Parts: parts}
	}
	labelled := func(label, value string) diff.Line {
		return diff.Line{Op: diff.OpContext, Field: diff.Field{Label: label, Translate: true, Value: value}}
	}
	same := func(value string) diff.Part { return diff.Part{Text: value} }
	moved := func(value string) diff.Part { return diff.Part{Text: value, Changed: true} }

	rule := sampleRule()
	ruleURI := uri.Rule(sampleStoryKey, rule.ID)
	return &diff.Result{
		Context: map[string]diff.Entry{ruleURI: {URI: ruleURI, Kind: uri.KindRule, Title: rule.ID, Fields: []diff.Field{{Value: rule.Name}}}},
		Changes: []diff.Change{
			{
				URI: uri.Example(sampleStoryKey, rule.ID, "EX-01"), Kind: uri.KindExample, Parent: uri.Mapping(sampleStoryKey), ParentTitle: sampleStory,
				Title: rule.ID + " EX-01", Became: diff.BecameChanged, Page: "#example",
				Path: "discoveries/example-mappings/" + sampleStoryKey + ".yaml", Line: 6,
				Lines: []diff.Line{
					text(diff.OpDel, "発送の前日にキャンセルすると、全額が戻る", same("発送の"), moved("前日"), same("にキャンセルすると、全額が戻る")),
					text(diff.OpAdd, "発送の1時間前にキャンセルすると、全額が戻る", same("発送の"), moved("1時間前"), same("にキャンセルすると、全額が戻る")),
				},
			},
			{
				URI: uri.Term("sales", "order"), Kind: uri.KindTerm, Title: sampleTerm, Became: diff.BecameAdded, Page: "#term",
				Path: "ubiquitous/sales/order.md", Line: 2,
				Lines: []diff.Line{text(diff.OpAdd, sampleTerm)},
			},
			{
				URI: uri.DesignRule(sampleDesignRuleKey), Kind: uri.KindDesignRule, Title: sampleDesignRule, Became: diff.BecameChanged, Page: "#design-rule",
				Path: "design-rules/" + sampleDesignRuleKey + ".yaml", Line: 2,
				Lines: []diff.Line{
					text(diff.OpDel, "取り消せない操作の前に、確かめられる", same("取り消せない操作の前に、"), same("確かめられる")),
					text(diff.OpAdd, sampleDesignRule, same("取り消せない操作の前に、"), moved("結果を"), same("確かめられる")),
					labelled(diff.LabelInterface, "gui"),
				},
			},
		},
	}
}
