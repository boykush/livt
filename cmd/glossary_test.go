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
	if err := writeGlossary(&out, own); err != nil {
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
