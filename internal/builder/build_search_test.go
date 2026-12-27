package builder

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/i18n"
)

func readSearch(t *testing.T, b Builder) []searchItem {
	t.Helper()
	var items []searchItem
	if err := json.Unmarshal([]byte(readPage(t, b, searchPage)), &items); err != nil {
		t.Fatal(err)
	}
	return items
}

func TestSearchHoldsEveryKindAndWhereItIsRead(t *testing.T) {
	b := emptyDirsBuilder(t)
	b.DesignRulesDir = t.TempDir()
	b.Lang = i18n.Ja
	writeFile(t, filepath.Join(b.OpportunitiesDir, "demo.md"), "---\nname: 揮発する会話\n---\n\n会話が残らない。\n困る。\n")
	writeFile(t, filepath.Join(b.USMDir, "demo.yaml"), storyMapYAML("協働する", "checkout"))
	writeFile(t, filepath.Join(b.StoriesDir, "checkout.md"), "---\nname: 注文する\n---\n\n買い物客として\n**注文**したい\nそうすれば届く\n\n補足。\n")
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), `rules:
  - id: R-01
    name: 在庫があれば注文できる
    examples:
      - id: EX-01
        name: 在庫が1つ
      - id: EX-02
        name: 退役した具体例
        retired: true
  - id: R-02
    name: まだ合意していない
    status: proposed
  - id: R-03
    name: 退役したルール
    status: retired
questions:
  - id: Q-01
    text: 予約はどうするか
`)
	writeFile(t, filepath.Join(b.MappingsDir, "loose.yaml"), "name: ストーリーのない実例マッピング\nrules: []\n")
	writeFile(t, filepath.Join(b.UbiquitousDir, "order", "cart.md"), "---\nname: カート\n---\n\n[注文](cart.md)の対象。\n")
	writeFile(t, filepath.Join(b.DesignRulesDir, "calm.yaml"), "interfaces: [gui]\nname: 静かに知らせる\npurpose: 手を止めない。\nbehaviors:\n  - 後で読める\n")
	report, err := json.Marshal(collect.Report{Repo: "acme/impl", Rev: "abc123", DomainRules: []codification.Mark{
		{Key: "never-negative", Name: "合計は0円を下回らない", Terms: []string{"livt://ubiquitous/order/cart"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.AutomationsDir, "impl.json"), string(report))
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	want := []searchItem{
		{Kind: "board", Name: "協働する", URL: "board/demo.html"},
		{Kind: "board", Name: "その他のボード", URL: "other-board/index.html"},
		{Kind: "opportunity", Name: "揮発する会話", Line: "会話が残らない。", Body: "会話が残らない。\n困る。", URL: "opportunity/demo.html"},
		{Kind: "story", Name: "注文する", Line: "そうすれば届く", Body: "買い物客として\n注文したい\nそうすれば届く\n\n補足。", URL: "story/checkout.html"},
		{Kind: "mapping", Name: "ストーリーのない実例マッピング", URL: "other-board/index.html#frame-mapping-loose"},
		{Kind: "term", Name: "カート", In: "order", Line: "注文の対象。", Body: "注文の対象。", URL: "term/order/cart.html"},
		{Kind: "design-rule", Name: "静かに知らせる", Line: "手を止めない。", Body: "手を止めない。\n後で読める", URL: "design-rules.html#calm"},
		{Kind: "domain-rule", Name: "合計は0円を下回らない", In: "用語：カート", URL: "term/order/cart.html#domain-rule-never-negative"},
		{Kind: "rule", Name: "在庫があれば注文できる", In: "注文する", URL: "board/demo.html#frame-mapping-checkout-rule-R-01"},
		{Kind: "provisional-rule", Name: "まだ合意していない", In: "注文する", URL: "board/demo.html#frame-mapping-checkout-rule-R-02"},
		{Kind: "question", Name: "予約はどうするか", In: "注文する", URL: "board/demo.html#frame-mapping-checkout-question-Q-01"},
		{Kind: "example", Name: "在庫が1つ", In: "注文する", Line: "ルール：在庫があれば注文できる", URL: "board/demo.html#frame-mapping-checkout-rule-R-01-example-EX-01"},
	}
	got := readSearch(t, b)
	if !slices.Equal(got, want) {
		t.Errorf("search.json holds\n%+v\nwant\n%+v", got, want)
	}
	home := readPage(t, b, "index.html")
	for _, item := range got {
		if !strings.Contains(home, `data-search-kind-of="`+item.Kind+`"`) {
			t.Errorf("the page has no look for a %s", item.Kind)
		}
	}
}

func TestSearchOfAnEmptyRepositoryIsAnEmptyList(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readPage(t, b, searchPage)); got != "[]" {
		t.Errorf("search.json = %s, want an empty list", got)
	}
}

// The home page is a search, and every other page has one to open over it.
func TestEveryPageCanSearch(t *testing.T) {
	b := filledBuilder(t)
	b.singlePages = true
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		if page == "story-maps.html" {
			continue // Only leads elsewhere.
		}
		html, home := readPage(t, b, page), page == "index.html"
		prefix := strings.Repeat("../", strings.Count(filepath.ToSlash(page), "/"))
		for hook, want := range map[string]bool{
			`data-search="home"`:                       home,
			`<dialog id="search-window"`:               !home,
			`command="show-modal"`:                     !home,
			`<script src="` + prefix + searchScript:    true,
			`data-index="` + prefix + searchPage + `"`: true,
		} {
			if got := strings.Contains(html, hook); got != want {
				t.Errorf("%s has %s: %v, want %v", page, hook, got, want)
			}
		}
	}
}
