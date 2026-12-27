package uri

// livt:automates livt://mapping/scope-terms-by-context/rule/R-03
// livt:automates livt://mapping/trace-test-to-rule/rule/R-01

import (
	"strings"
	"testing"
)

// livt:automates livt://mapping/trace-test-to-rule/rule/R-02/example/EX-02
// The cases below write down the derivation from a livt URI to its anchor on
// the page, and this is the one implementation the SSG and the CLI both read
// it through, so neither can drift off the table.
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-01/example/EX-01
// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-01/example/EX-02
func TestPagesFollowTheDocumentedScheme(t *testing.T) {
	cases := []struct {
		uri  string
		got  string
		want string
	}{
		{Mapping("checkout"), MappingPage("checkout"), "mapping/checkout.html"},
		{Rule("checkout", "R-01"), RulePage("checkout", "R-01"), "mapping/checkout.html#rule-R-01"},
		{Example("checkout", "R-01", "EX-01"), ExamplePage("checkout", "R-01", "EX-01"), "mapping/checkout.html#rule-R-01-example-EX-01"},
		{Question("checkout", "Q-01"), QuestionPage("checkout", "Q-01"), "mapping/checkout.html#question-Q-01"},
		{Story("checkout"), StoryPage("checkout"), "story/checkout.html"},
		{StoryMap("discovery"), StoryMapPage("discovery"), "story-map/discovery.html"},
		{Term("", "livt-uri"), TermPage("", "livt-uri"), "term/livt-uri.html"},
		{Term("billing", "invoice"), TermPage("billing", "invoice"), "term/billing/invoice.html"},
	}

	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s lands on %q, want %q", c.uri, c.got, c.want)
		}
	}
}

// livt:automates livt://mapping/trace-test-to-rule/rule/R-01/example/EX-02
// An example id is numbered within its rule, so one board holds an EX-01
// under every rule. The anchor carries the rule for the same reason the URI
// does.
func TestExampleAnchorsSeparateTheSameIDUnderDifferentRules(t *testing.T) {
	if ExampleAnchor("R-01", "EX-01") == ExampleAnchor("R-02", "EX-01") {
		t.Fatal("EX-01 under two rules collapsed onto a single anchor")
	}
}

// livt:automates livt://mapping/scope-terms-by-context/rule/R-03/example/EX-03
// The glossary is one table, so two rows sharing a key have to be told apart
// by their anchors alone. Joining a context to a key with anything a kebab-
// case key can hold would let a scoped term land on a context-free one that
// reads the same.
func TestTermAnchorsSeparateTheSameKeyAcrossContexts(t *testing.T) {
	if TermAnchor("billing", "invoice") == TermAnchor("shipping", "invoice") {
		t.Fatal("one key under two contexts collapsed onto a single anchor")
	}
	if TermAnchor("billing", "invoice") == TermAnchor("", "billing-invoice") {
		t.Fatal("a scoped term collided with a context-free key reading the same joined up")
	}
}

// livt:automates livt://mapping/trace-test-to-rule/rule/R-02/example/EX-01
// What the livt repository stores is the livt URI, and the deployment URL is
// prefixed onto it only at render time — so no page here may resolve to a
// host or an absolute path on its own, or the livt repository would be
// carrying a deployment it cannot know.
func TestPagesCarryNoDeployment(t *testing.T) {
	for _, got := range []string{
		MappingPage("checkout"),
		RulePage("checkout", "R-01"),
		ExamplePage("checkout", "R-01", "EX-01"),
		QuestionPage("checkout", "Q-01"),
		StoryPage("checkout"),
		StoryMapPage("discovery"),
		TermPage("", "livt-uri"),
		TermPage("billing", "invoice"),
	} {
		if strings.Contains(got, "://") || strings.HasPrefix(got, "/") {
			t.Errorf("%q resolves on its own; prefixing the deployment is the renderer's job", got)
		}
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-07/example/EX-01
// A board holds several resources and has no livt URI of its own, so it takes a
// path no resource's page is under.
func TestBoardsTakeNoResourcesPage(t *testing.T) {
	if got, want := BoardPage("discovery"), "board/discovery.html"; got != want {
		t.Errorf("board lands on %q, want %q", got, want)
	}
	if got, want := FrameAnchor(KindMapping, "checkout"), "frame-mapping-checkout"; got != want {
		t.Errorf("frame anchor = %q, want %q", got, want)
	}
}
