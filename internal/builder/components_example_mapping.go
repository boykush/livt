package builder

import (
	"bytes"
	"html/template"
	"strings"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
)

// exampleMappingState shows one made-up example mapping, laid out as the view
// the reader would have chosen on the mapping's page: "board" or "list".
func exampleMappingState(view string) ComponentState {
	return ComponentState{Component: "example-mapping", State: view, Wide: true, render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
		var buf bytes.Buffer
		if view == "list" {
			buf.WriteString(`<script>document.documentElement.setAttribute("data-view", "list");</script>`)
		}
		sample := sampleMappingView()
		for _, part := range []string{"example-mapping-style", "example-mapping", "example-mapping-script"} {
			if err := set.ExecuteTemplate(&buf, part, sample); err != nil {
				return "", err
			}
		}
		// The pages it links to are not written beside it, so a link stays on it.
		return template.HTML(strings.ReplaceAll(buf.String(), `href="../`, `href="#../`)), nil
	}}
}

// sampleMappingView is the example mapping every state shows, so the states
// differ by their layout alone. A domain rule leads to two of its rules and a
// design rule to one.
func sampleMappingView() mappingView {
	shipped := domain.DomainRuleRef{Key: "shipped-order-is-final", Names: []string{"発送した注文は変更できない"}}
	confirmed := domain.DesignRuleRef{Key: "confirm-what-cannot-be-undone", Name: "取り消せない操作の前に、結果を確かめられる", Found: true}
	em := &domain.ExampleMapping{
		StoryKey: domain.StoryKey{Value: "cancel-an-order"},
		Rules: []domain.Rule{
			{ID: "R-01", Name: "発送前の注文はキャンセルできる", DomainRules: []domain.DomainRuleRef{shipped}, Examples: []domain.Example{
				{ID: "EX-01", Name: "今朝の注文が発送待ちなら、キャンセルできる"},
				{ID: "EX-02", Name: "昨日発送した注文は、キャンセルできない"},
			}},
			{ID: "R-02", Name: "キャンセルする前に、返金額がわかる", DesignRules: []domain.DesignRuleRef{confirmed}, Examples: []domain.Example{
				{ID: "EX-01", Name: "3,000円の注文なら、3,000円が戻るとわかってからキャンセルする"},
			}},
			{ID: "R-03", Name: "注文の一部だけをキャンセルできる", DomainRules: []domain.DomainRuleRef{shipped}, Examples: []domain.Example{
				{ID: "EX-01", Name: "本2冊のうち1冊をやめると、残りの1冊が届く"},
				{ID: "EX-02", Name: "2冊とも発送していたら、1冊だけでもやめられない"},
			}},
		},
		Questions: []domain.Question{{ID: "Q-01", Text: "一部をキャンセルしたら、送料は計算し直す？"}},
	}
	hrefs := map[string]string{shipped.Key: "../ubiquitous/order.html"}
	terms := map[string]string{shipped.Key: "注文"}
	return mappingView{
		Name:            "注文をキャンセルする",
		StoryPath:       "../story/cancel-an-order.html",
		Mapping:         em,
		Ubiquitous:      []termCard{{Name: "注文", Href: "../ubiquitous/order.html"}, {Name: "発送", Href: "../ubiquitous/shipment.html"}},
		DomainRuleHrefs: hrefs,
		DomainRuleTerms: terms,
		Links:           linkBoard(em, hrefs, terms),
	}
}
