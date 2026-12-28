package cmd

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGlossaryShowsEachWordWithItsDomainRules(t *testing.T) {
	own := fstest.MapFS{
		"ubiquitous/order.md":          {Data: []byte("---\nname: 注文\ndefinition: |\n  [客](livt://ubiquitous/sales/customer)が頼んだもの。[詳細](https://example.com)\n---\n\n頼まれてから届くまでの話。\n")},
		"ubiquitous/sales/customer.md": {Data: []byte("---\nname: 客\ndefinition: 頼む人。\n---\n")},
		"automations/boykush/livt.json": {Data: []byte(`{"repo":"boykush/livt","citations":[],"domain_rules":[
			{"key":"paid-order-is-kept","name":"支払った注文は消さない","terms":["livt://ubiquitous/order"],"file":"order.go","line":1}]}`)},
	}

	var out bytes.Buffer
	if err := writeGlossary(&out, own, "ubiquitous"); err != nil {
		t.Fatal(err)
	}
	want := `
## 注文 (order)

客が頼んだもの。[詳細](https://example.com)

頼まれてから届くまでの話。

- 支払った注文は消さない

## 客 (sales/customer)

頼む人。
`
	if got := out.String(); !strings.HasSuffix(got, want) {
		t.Errorf("glossary = %s\nwant it to end with %s", got, want)
	}
}

func TestGlossaryFollowsTheLocale(t *testing.T) {
	for name, tc := range map[string]struct{ all, messages, lang, want string }{
		"japanese":                {lang: "ja_JP.UTF-8", want: "ubiquitous"},
		"english":                 {lang: "en_US.UTF-8", want: "internal/glossary/en"},
		"another language":        {lang: "fr_FR.UTF-8", want: "internal/glossary/en"},
		"none":                    {want: "internal/glossary/en"},
		"messages over lang":      {messages: "ja_JP.UTF-8", lang: "en_US.UTF-8", want: "ubiquitous"},
		"all over messages, lang": {all: "C", messages: "ja_JP.UTF-8", lang: "ja_JP.UTF-8", want: "internal/glossary/en"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("LC_ALL", tc.all)
			t.Setenv("LC_MESSAGES", tc.messages)
			t.Setenv("LANG", tc.lang)
			if got := glossaryDir(); got != tc.want {
				t.Errorf("glossaryDir() = %q, want %q", got, tc.want)
			}
		})
	}
}
