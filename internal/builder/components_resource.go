package builder

import (
	"bytes"
	"errors"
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

// stickyStates lists the stickies of what is written on the board itself. Those of
// what has a page of its own are among pageLinkStates, with the mark that opens it.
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
		sticky("rule", "rule-group", board.RuleGroup(0, alone)),
		sticky("proposed-rule", "rule-group", board.RuleGroup(0, proposed)),
		sticky("example", "example-sticky", board.ExampleSticky(rule, rule.Examples[0])),
		sticky("question", "question-sticky", board.QuestionSticky(domain.Question{ID: "Q-01", Text: sampleQuestion})),
		sticky("terms", "terms-sticky", []termCard{
			{Name: sampleTerm, Ctx: "sales", Href: "../ubiquitous/sales/order.html"},
			{Name: sampleOtherTerm, Href: "../ubiquitous/customer.html"},
		}),
		sticky("undefined-term", "terms-sticky", []termCard{{Name: "shipping-fee"}}),
		// The story opens this page at the sticky's own fragment.
		sticky("opened-by-url", "rule-group", board.RuleGroup(0, alone)),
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
			BoardPath: "#board", Page: "../mapping/" + sampleStoryKey + ".html", Opportunities: opportunities}
	}
	return []ComponentState{
		item("story", "story-item", storyItem{Key: sampleStoryKey, Name: sampleStory, Opportunities: opportunities, MappingPath: "../mapping/" + sampleStoryKey + ".html"}),
		// An example mapping read as a list: its script folds the examples.
		resourceState("list-item", "rule-with-examples",
			`<div data-view="list"><div class="mapping">`, `</div></div>`,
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

// pageHeadingStates lists what says which resource a page is: the title on the
// frame of a board, and the subject at the head of any other page.
func pageHeadingStates() []ComponentState {
	subject := func(state string, kind uri.Kind, name, key, ctx string) ComponentState {
		return ComponentState{Component: "page-subject", State: state, render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
			dot, err := newPageSubject(kind, name, "#"+key, key, ctx, nil)
			if err != nil {
				return "", err
			}
			return withCopyScript(set, "page-subject", dot)
		}}
	}
	return []ComponentState{
		boardFrameState("one-frame"),
		boardState("several-frames"),
		subject("story", uri.KindStory, sampleStory, sampleStoryKey, ""),
		subject("opportunity", uri.KindOpportunity, sampleOpportunity, "after-the-order", ""),
		subject("term", uri.KindTerm, sampleTerm, "order", "sales"),
	}
}

// boardFrameState is one frame of a board at its actual size, as the board draws it.
func boardFrameState(state string) ComponentState {
	return ComponentState{Component: "board-frame", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
		frame, err := sampleBoardFrame(cat, sampleStoryKey, 2)
		if err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if err := writeBoardStyles(&buf, set); err != nil {
			return "", err
		}
		// The board leaves room for the name above its frames, and its script sets the zoom.
		buf.WriteString(`<div class="board-surface"><div class="board-row px-1 pt-8 pb-1" style="--zoom: 1">`)
		if err := set.ExecuteTemplate(&buf, "board-frame-of-many", frame); err != nil {
			return "", err
		}
		buf.WriteString(`</div></div>`)
		if err := set.ExecuteTemplate(&buf, "copy-url-script", nil); err != nil {
			return "", err
		}
		return template.HTML(buf.String()), nil
	}}
}

// boardState is a board of several frames, zoomed out until the whole of it shows.
func boardState(state string) ComponentState {
	return ComponentState{Component: "board", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
		row := boardRow{Wraps: true}
		for i, key := range []string{"cancel-order", "change-address", "reorder", "track-parcel"} {
			frame, err := sampleBoardFrame(cat, key, 5+2*i)
			if err != nil {
				return "", err
			}
			row.Frames = append(row.Frames, frame)
		}
		var buf bytes.Buffer
		if err := writeBoardStyles(&buf, set); err != nil {
			return "", err
		}
		// The board takes the window, as the side menu does.
		buf.WriteString(`<div data-board class="board-surface -mx-4 md:-mx-8 -my-6 md:-my-8">`)
		if err := set.ExecuteTemplate(&buf, "board-surface", boardView{Rows: []boardRow{row}}); err != nil {
			return "", err
		}
		buf.WriteString(`</div>`)
		return template.HTML(buf.String()), nil
	}}
}

// sampleBoardFrame is the frame of an example mapping with so many rules.
func sampleBoardFrame(cat i18n.Catalog, key string, rules int) (boardFrame, error) {
	kind, err := cat.T("label.example-mapping")
	if err != nil {
		return boardFrame{}, err
	}
	mapping := sampleMapping()
	mapping.Name, mapping.Page = sampleStory, "#"+key
	for range rules {
		mapping.Mapping.Rules = append(mapping.Mapping.Rules, sampleRule())
	}
	return boardFrame{
		Anchor: uri.FrameAnchor(uri.KindMapping, key), Kind: kind,
		Name: sampleStory, Key: key, Page: mapping.Page, Mapping: &mapping,
	}, nil
}

func writeBoardStyles(buf *bytes.Buffer, set *template.Template) error {
	for _, part := range []string{"mapping-style", "board-frame-style", "board-zoom-style"} {
		if err := set.ExecuteTemplate(buf, part, nil); err != nil {
			return err
		}
	}
	return nil
}

func withCopyScript(set *template.Template, name string, dot any) (template.HTML, error) {
	var buf bytes.Buffer
	for _, part := range []struct {
		name string
		dot  any
	}{{name, dot}, {"copy-url-script", nil}} {
		if err := set.ExecuteTemplate(&buf, part.name, part.dot); err != nil {
			return "", err
		}
	}
	return template.HTML(buf.String()), nil
}

// stickyLinkStates lists the link that moves within a board, one state for each way
// it can look.
func stickyLinkStates() []ComponentState {
	type link struct {
		kind        uri.Kind
		label, name string
	}
	links := func(state string, all []link, held ...string) ComponentState {
		return ComponentState{Component: "sticky-link", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
			var buf bytes.Buffer
			buf.WriteString(`<div class="flex flex-wrap items-start gap-4">`)
			for i, l := range all {
				label, err := cat.T(l.label)
				if err != nil {
					return "", err
				}
				dot, err := newStickyLink(l.kind, label, l.name, "#frame")
				if err != nil {
					return "", err
				}
				if i < len(held) {
					dot = dot.as(held[i])
				}
				if err := set.ExecuteTemplate(&buf, "sticky-link", dot); err != nil {
					return "", err
				}
			}
			buf.WriteString(`</div>`)
			return template.HTML(buf.String()), nil
		}}
	}
	mapping := link{uri.KindMapping, "label.example-mapping", ""}
	canvas := link{uri.KindOpportunityCanvas, "label.opportunity-canvas", ""}
	storyMap := link{uri.KindStoryMap, "label.story-map", sampleStoryMap}
	return []ComponentState{
		links("to-each-kind", []link{storyMap, mapping, canvas}),
		links("pointed-at-and-focused", []link{storyMap, storyMap, storyMap}, "none", "hover:", "focus-visible:"),
		links("long-name", []link{{uri.KindStoryMap, "label.story-map", "注文を受けてから、商品がお客さまの手元に届き、返品の期限が過ぎるまで"}}),
		{Component: "sticky-link", State: "nowhere-to-lead", render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
			var buf bytes.Buffer
			buf.WriteString(`<div class="flex items-start gap-2">`)
			for _, card := range []storyMapViewStory{
				{Name: sampleStory, Key: sampleStoryKey, Path: "#story", Frame: "#frame"},
				{Name: sampleStory, Key: sampleStoryKey, Path: "#story"},
			} {
				buf.WriteString(`<div class="flex flex-col gap-2 w-[180px]">`)
				if err := set.ExecuteTemplate(&buf, "story-card", card); err != nil {
					return "", err
				}
				buf.WriteString(`</div>`)
			}
			buf.WriteString(`</div>`)
			if err := set.ExecuteTemplate(&buf, "copy-url-script", nil); err != nil {
				return "", err
			}
			return template.HTML(buf.String()), nil
		}},
	}
}

// resourceLinkStates lists the links to a resource that are not text, one state for
// each shape.
func resourceLinkStates() []ComponentState {
	links := func(state, partial string, all ...[4]string) ComponentState {
		return ComponentState{Component: "resource-link", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
			var buf bytes.Buffer
			buf.WriteString(`<div class="flex flex-wrap items-center gap-3">`)
			for _, l := range all {
				label := ""
				if l[1] != "" {
					var err error
					if label, err = cat.T(l[1]); err != nil {
						return "", err
					}
				}
				link, err := newResourceLink(uri.Kind(l[0]), label, l[2], l[3])
				if err != nil {
					return "", err
				}
				if err := set.ExecuteTemplate(&buf, partial, link); err != nil {
					return "", err
				}
			}
			buf.WriteString(`</div>`)
			return template.HTML(buf.String()), nil
		}}
	}
	opportunity, storyMap, story, mapping := string(uri.KindOpportunity), string(uri.KindStoryMap), string(uri.KindStory), string(uri.KindMapping)
	return []ComponentState{
		links("in-a-list", "resource-chip",
			[4]string{opportunity, "", sampleOpportunity, "#opportunity"},
			[4]string{story, "", sampleStory, "#story"},
			[4]string{storyMap, "label.story-map", sampleStoryMap, "#story-map"}),
		links("on-a-page", "resource-button",
			[4]string{opportunity, "label.opportunity", sampleOpportunity, "#opportunity"},
			[4]string{storyMap, "label.story-map", sampleStoryMap, "#story-map"},
			[4]string{mapping, "label.example-mapping", "", "#mapping"}),
	}
}

// pageLinkStates lists the mark on a sticky that opens a page, on each kind of
// sticky that has one and then in each way it can look.
func pageLinkStates() []ComponentState {
	type part struct {
		name string
		dot  any
	}
	stickies := func(state string, parts func(i18n.Catalog) ([]part, error)) ComponentState {
		return ComponentState{Component: "page-link", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
			all, err := parts(cat)
			if err != nil {
				return "", err
			}
			var buf bytes.Buffer
			buf.WriteString(`<div class="flex flex-wrap items-start gap-4">`)
			for _, part := range all {
				buf.WriteString(`<div class="w-[180px]">`)
				if err := set.ExecuteTemplate(&buf, part.name, part.dot); err != nil {
					return "", err
				}
				buf.WriteString(`</div>`)
			}
			buf.WriteString(`</div>`)
			if err := set.ExecuteTemplate(&buf, "copy-url-script", nil); err != nil {
				return "", err
			}
			return template.HTML(buf.String()), nil
		}}
	}
	return []ComponentState{
		stickies("on-each-sticky", func(cat i18n.Catalog) ([]part, error) {
			label, err := cat.T("label.opportunity")
			if err != nil {
				return nil, err
			}
			head, err := newHeadSticky(uri.KindOpportunity, label, sampleOpportunity, "#opportunity")
			return []part{
				{"resource-sticky", head},
				{"story-card", storyMapViewStory{Name: sampleStory, Key: sampleStoryKey, Path: "#story"}},
				{"terms-sticky", []termCard{
					{Name: sampleTerm, Ctx: "sales", Href: "#../ubiquitous/sales/order.html"},
					{Name: sampleOtherTerm, Href: "#../ubiquitous/customer.html"},
				}},
				{"premise-sticky", boardPremise{Key: sampleDesignRuleKey, Name: sampleDesignRule, Href: "#../" + uri.DesignRulePage(sampleDesignRuleKey)}},
				{"premise-sticky", boardPremise{Domain: true, Key: sampleDomainRuleKey, Name: sampleDomainRule, Term: sampleTerm, Href: "#../ubiquitous/sales/order.html"}},
			}, err
		}),
		{Component: "page-link", State: "pointed-at-and-focused", render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
			var buf bytes.Buffer
			buf.WriteString(`<div class="flex flex-wrap items-start gap-4">`)
			link := newPageLink("#story", sampleStory)
			// A sticky makes its own link, so the look is held in what it wrote.
			for _, held := range []pageLink{link, link.as("hover:"), link.as("focus-visible:")} {
				var card bytes.Buffer
				if err := set.ExecuteTemplate(&card, "story-card", storyMapViewStory{Name: link.Name, Key: sampleStoryKey, Path: link.Href}); err != nil {
					return "", err
				}
				if !strings.Contains(card.String(), link.Face) {
					return "", errors.New("the story card has no page link to hold")
				}
				buf.WriteString(`<div class="w-[180px]">` + strings.Replace(card.String(), link.Face, held.Face, 1) + `</div>`)
			}
			buf.WriteString(`</div>`)
			if err := set.ExecuteTemplate(&buf, "copy-url-script", nil); err != nil {
				return "", err
			}
			return template.HTML(buf.String()), nil
		}},
		stickies("no-page", func(i18n.Catalog) ([]part, error) {
			return []part{
				{"story-card", storyMapViewStory{Name: sampleStory, Key: sampleStoryKey}},
				{"terms-sticky", []termCard{{Name: "shipping-fee"}}},
				{"premise-sticky", boardPremise{Key: "not-written-yet"}},
			}, nil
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
	sampleStoryMap      = "注文から受け取りまで"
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

// sampleSearchItems is what the search finds in Storybook.
var sampleSearchItems = []searchItem{
	{Kind: searchBoard, Name: "注文を取り消す", URL: "#"},
	{Kind: searchStory, Name: "発送前の注文をキャンセルする", Line: "そうすれば買い直しをすぐに始められる", URL: "#"},
	{Kind: searchTerm, Name: "キャンセル", In: "order", Line: "発送前の注文を、買い物客が取り消すこと。", URL: "#"},
	{Kind: searchDesignRule, Name: "取り消せない操作は、実行の前に確かめる", Line: "キャンセルのような操作を、誤って進めないようにする。", Body: "キャンセルのような操作を、誤って進めないようにする。", URL: "#"},
	{Kind: searchDomainRule, Name: "発送した注文はキャンセルできない", In: "用語：キャンセル", URL: "#"},
	{Kind: searchRule, Name: "発送前なら、注文をキャンセルできる", In: "発送前の注文をキャンセルする", URL: "#"},
	{Kind: searchProvisional, Name: "一部の商品だけのキャンセルは、受け付けない", In: "発送前の注文をキャンセルする", URL: "#"},
	{Kind: searchQuestion, Name: "予約商品のキャンセルは、いつまで受け付けるか", In: "発送前の注文をキャンセルする", URL: "#"},
	{Kind: searchExample, Name: "発送準備中の注文をキャンセルすると、代金が戻る", In: "発送前の注文をキャンセルする", Line: "ルール：発送前なら、注文をキャンセルできる", URL: "#"},
}
