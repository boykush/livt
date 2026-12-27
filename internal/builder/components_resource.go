package builder

import (
	"bytes"
	"html/template"
	"strings"

	"github.com/boykush/livt/internal/designref"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

// A livt resource is shown in one of two forms: a sticky on a board, or an item
// of a list. Each is a component, and its states are the kinds of resource it
// shows, one at a time. The resources are made up, and the two forms show the
// same ones.

// stickyStates lists the stickies of the boards.
func stickyStates() []ComponentState {
	sticky := func(state, name string, dot any) ComponentState {
		return resourceState("sticky", state, `<div class="w-[180px]">`, `</div>`, name, dot)
	}
	board, rule := sampleMapping(), sampleRule()
	alone := rule
	alone.Examples = nil
	proposed := alone
	proposed.Status = domain.RuleProposed
	return []ComponentState{
		sticky("story", "story-card", storyMapViewStory{Name: sampleStory, Key: sampleStoryKey, Path: "../story/" + sampleStoryKey + ".html"}),
		sticky("rule", "rule-group", board.RuleGroup(0, alone)),
		sticky("proposed-rule", "rule-group", board.RuleGroup(0, proposed)),
		sticky("example", "example-sticky", board.ExampleSticky(rule, rule.Examples[0])),
		sticky("question", "question-sticky", board.QuestionSticky(domain.Question{ID: "Q-01", Text: sampleQuestion})),
		sticky("terms", "terms-sticky", []termCard{
			{Name: sampleTerm, Ctx: "sales", Href: "../ubiquitous/sales/order.html"},
			{Name: sampleOtherTerm, Href: "../ubiquitous/customer.html"},
		}),
		sticky("undefined-term", "terms-sticky", []termCard{{Name: "shipping-fee"}}),
		sticky("design-rule", "premise-sticky", boardPremise{Key: sampleDesignRuleKey, Name: sampleDesignRule, Href: "../" + uri.DesignRulePage(sampleDesignRuleKey)}),
		sticky("domain-rule", "premise-sticky", boardPremise{Domain: true, Key: sampleDomainRuleKey, Name: sampleDomainRule, Term: sampleTerm, Href: "../ubiquitous/sales/order.html"}),
	}
}

// listItemStates lists the items of the site's lists that share one card: white,
// a gray hairline, and the colour of the resource's sticky on its left edge.
func listItemStates() []ComponentState {
	item := func(state, name string, dot any) ComponentState {
		return resourceState("list-item", state, "", "", name, dot)
	}
	// A page's list wraps these in a list element of its own.
	inList := func(state, name string, dot any) ComponentState {
		return resourceState("list-item", state, "<ul>", "</ul>", name, dot)
	}
	opportunities := []opportunityRef{{Name: sampleOpportunity, Path: "../opportunity/after-the-order.html"}}
	task := func(kind, id, text string) taskItem {
		return taskItem{Kind: kind, ID: id, Text: text, MappingName: sampleStory, StoryPath: "../story/" + sampleStoryKey + ".html",
			MappingPath: "../mapping/" + sampleStoryKey + ".html", Opportunities: opportunities}
	}
	return []ComponentState{
		item("story", "story-item", storyItem{Key: sampleStoryKey, Name: sampleStory, Opportunities: opportunities, MappingPath: "../mapping/" + sampleStoryKey + ".html"}),
		// An example mapping read as a list: its script folds the examples.
		resourceState("list-item", "rule-with-examples",
			`<script>document.documentElement.setAttribute("data-view", "list");</script><div class="mapping">`, `</div>`,
			"rule-group", sampleMapping().RuleGroup(0, sampleRule())),
		item("open-question", "task-card", task("question", "Q-01", sampleQuestion)),
		item("proposed-rule", "task-card", task("proposed-rule", "R-01", sampleRule().Name)),
		item("unautomated-rule", "task-card", task("rule", "R-01", sampleRule().Name)),
		inList("design-rule", "design-rule-item", designRuleCard{
			Key: sampleDesignRuleKey, Interfaces: []string{"gui"}, Name: sampleDesignRule, URI: uri.DesignRule(sampleDesignRuleKey),
			Purpose:    "思っていたのと違う結果に、あとから気づくことをなくす。",
			References: []designref.Place{{Repo: "shop", File: "confirm.tsx", Line: 12}},
		}),
		inList("domain-rule", "domain-rule-item", domainRuleRow{
			Anchor: domainRuleAnchor(sampleDomainRuleKey), Key: sampleDomainRuleKey, Names: []string{sampleDomainRule},
			Places: []domainRulePlaceView{{Label: "shop/order.go", Line: 48, Named: true}},
		}),
	}
}

// resourceState shows one resource through the template the site's pages use for
// it, between what the page puts around it.
func resourceState(component, state, before, after, name string, dot any) ComponentState {
	return ComponentState{Component: component, State: state, render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
		var buf bytes.Buffer
		if err := set.ExecuteTemplate(&buf, "mapping-style", nil); err != nil {
			return "", err
		}
		buf.WriteString(before)
		if err := set.ExecuteTemplate(&buf, name, dot); err != nil {
			return "", err
		}
		buf.WriteString(after)
		for _, script := range []string{"copy-url-script", "mapping-script"} {
			if err := set.ExecuteTemplate(&buf, script, nil); err != nil {
				return "", err
			}
		}
		// The pages it links to are not written beside it, so a link stays on it.
		return template.HTML(strings.ReplaceAll(buf.String(), `href="../`, `href="#../`)), nil
	}}
}

const (
	sampleOpportunity   = "注文したあとの変更"
	sampleStoryKey      = "cancel-an-order"
	sampleStory         = "注文をキャンセルする"
	sampleQuestion      = "一部だけをキャンセルしたら、送料は計算し直す？"
	sampleTerm          = "注文"
	sampleOtherTerm     = "購入者"
	sampleDesignRuleKey = "confirm-what-cannot-be-undone"
	sampleDesignRule    = "取り消せない操作の前に、結果を確かめられる"
	sampleDomainRuleKey = "shipped-order-is-final"
	sampleDomainRule    = "発送した注文は変更できない"
)

func sampleMapping() mappingView {
	return mappingView{Mapping: &domain.ExampleMapping{StoryKey: domain.StoryKey{Value: sampleStoryKey}}}
}

func sampleRule() domain.Rule {
	return domain.Rule{
		ID:   "R-01",
		Name: "発送前の注文はキャンセルできる",
		Examples: []domain.Example{
			{ID: "EX-01", Name: "今朝の注文が発送待ちなら、キャンセルできる"},
			{ID: "EX-02", Name: "昨日発送した注文は、キャンセルできない"},
		},
	}
}
