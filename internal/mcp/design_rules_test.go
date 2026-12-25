package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/uri"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func newDesignRuleTestServer(t *testing.T) *Server {
	t.Helper()
	s := newTestServer(t)
	dir := filepath.Join(s.cfg.Root, "design-rules")
	writeFile(t, filepath.Join(dir, "gui", "no-color-alone.md"), "---\nname: 色だけに頼らない\n---\n\n色の見分けがつかなくても読めるようにする\n")
	writeFile(t, filepath.Join(dir, "gui", "filter-keeps-its-state-in-the-url.md"), "---\nname: 絞り込みの状態はURLに残る\n---\n")
	writeFile(t, filepath.Join(dir, "mcp", "reading-an-unknown-key-is-not-found.md"), "---\nname: キーやURIで1つを読むとき、存在しなければ not found を返す\n---\n")
	return s
}

func callListDesignRules(t *testing.T, s *Server, args map[string]any) (listDesignRulesOutput, string) {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	serverSession, err := s.mcpServer().Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	res, err := cs.CallTool(ctx, &mcpsdk.CallToolParams{Name: listDesignRulesTool, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", listDesignRulesTool, err)
	}
	var out listDesignRulesOutput
	if err := json.Unmarshal([]byte(contentText(res)), &out); err != nil {
		t.Fatalf("decode %s: %v", listDesignRulesTool, err)
	}
	return out, cs.InitializeResult().Instructions
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-03
func TestListDesignRulesListsEveryInterfaceOrOne(t *testing.T) {
	s := newDesignRuleTestServer(t)

	all, instructions := callListDesignRules(t, s, map[string]any{})
	if len(all.DesignRules) != 3 {
		t.Fatalf("design rules = %+v, want all three", all.DesignRules)
	}
	first := all.DesignRules[0]
	if first.Interface != "gui" || first.Key != "filter-keeps-its-state-in-the-url" ||
		first.Name != "絞り込みの状態はURLに残る" || first.URI != "livt://design-rule/gui/filter-keeps-its-state-in-the-url" {
		t.Errorf("first = %+v, want gui's first rule with its name and uri", first)
	}
	if !strings.Contains(instructions, listDesignRulesTool) {
		t.Errorf("instructions do not name %s", listDesignRulesTool)
	}

	one, _ := callListDesignRules(t, s, map[string]any{"interface": "mcp"})
	if len(one.DesignRules) != 1 || one.DesignRules[0].Interface != "mcp" {
		t.Errorf("mcp's design rules = %+v, want its one rule", one.DesignRules)
	}

	// An interface nobody wrote a rule for is a list with nothing in it, as a
	// list narrowed by an unknown opportunity is.
	none, _ := callListDesignRules(t, s, map[string]any{"interface": "cli"})
	if none.DesignRules == nil || len(none.DesignRules) != 0 {
		t.Errorf("cli's design rules = %#v, want an empty list", none.DesignRules)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-03
func TestReadDesignRuleReturnsItsNameAndReason(t *testing.T) {
	s := newDesignRuleTestServer(t)
	got := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/gui/no-color-alone")
	r := got.DesignRule
	if r.Interface != "gui" || r.Key != "no-color-alone" || r.Name != "色だけに頼らない" ||
		r.Body != "色の見分けがつかなくても読めるようにする" || r.URI != "livt://design-rule/gui/no-color-alone" {
		t.Errorf("design rule = %+v", r)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-04
func TestReadDesignRuleNotFound(t *testing.T) {
	s := newDesignRuleTestServer(t)
	for _, raw := range []string{
		"livt://design-rule/gui/no-such-rule",
		"livt://design-rule/cli/no-color-alone",
		// The key exists, under another interface.
		"livt://design-rule/mcp/no-color-alone",
	} {
		_, err := s.reader(uri.KindDesignRule)(context.Background(), readReq(raw))
		if err == nil {
			t.Errorf("%s was read, want not found", raw)
			continue
		}
		var rpcErr interface{ Error() string }
		if !errors.As(err, &rpcErr) || !strings.Contains(strings.ToLower(err.Error()), "not found") {
			t.Errorf("%s: err = %v, want not found", raw, err)
		}
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-04/example/EX-03
func TestARuleStandingInForADesignRuleCarriesItsNameAndURI(t *testing.T) {
	s := newDesignRuleTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "discoveries", "example-mappings", "show-status.yaml"),
		"rules:\n"+
			"  - id: R-01\n"+
			"    design_rule: gui/no-color-alone\n"+
			"    examples:\n"+
			"      - id: EX-01\n"+
			"        name: チップはアイコンと形で見分けられる\n"+
			"  - id: R-02\n"+
			"    design_rule: gui/not-written-yet\n"+
			"  - id: R-03\n"+
			"    name: ストーリーが自分で書いたルール\n")

	got := readResource[ruleResult](t, s.reader(uri.KindRule), "livt://mapping/show-status/rule/R-01")
	r := got.Rule
	if r.Name != "色だけに頼らない" {
		t.Errorf("name = %q, want the design rule's", r.Name)
	}
	if r.DesignRule == nil || r.DesignRule.URI != "livt://design-rule/gui/no-color-alone" || !r.DesignRule.Found ||
		r.DesignRule.Interface != "gui" || r.DesignRule.Key != "no-color-alone" {
		t.Errorf("design_rule = %+v, want the one in its place, found", r.DesignRule)
	}
	if len(r.Examples) != 1 || r.Examples[0].URI != "livt://mapping/show-status/rule/R-01/example/EX-01" {
		t.Errorf("examples = %+v, want the story's own, citable as ever", r.Examples)
	}

	missing := readResource[ruleResult](t, s.reader(uri.KindRule), "livt://mapping/show-status/rule/R-02").Rule
	if missing.Name != "gui/not-written-yet" || missing.DesignRule == nil || missing.DesignRule.Found {
		t.Errorf("R-02 = %q %+v, want the reference as written, not found", missing.Name, missing.DesignRule)
	}

	own := readResource[ruleResult](t, s.reader(uri.KindRule), "livt://mapping/show-status/rule/R-03").Rule
	if own.DesignRule != nil {
		t.Errorf("R-03 carries design_rule %+v, want none", own.DesignRule)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-08
func TestADesignRuleCarriesTheTestsThatCiteIt(t *testing.T) {
	s := newDesignRuleTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "site.json"), `{
  "repo": "acme/site", "rev": "abc1",
  "citations": [{"livt_uri": "livt://design-rule/gui/filter-keeps-its-state-in-the-url", "file": "filter_test.go", "line": 9}]
}`)

	cited := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/gui/filter-keeps-its-state-in-the-url").DesignRule
	if !cited.Automated || len(cited.Automations) != 1 || cited.Automations[0].File != "filter_test.go" || cited.Automations[0].Repo != "acme/site" {
		t.Errorf("cited design rule = %+v, want automated by the one test", cited)
	}
	uncited := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/gui/no-color-alone").DesignRule
	if uncited.Automated || len(uncited.Automations) != 0 {
		t.Errorf("uncited design rule = %+v, want not automated", uncited)
	}

	all, instructions := callListDesignRules(t, s, map[string]any{"interface": "gui"})
	for _, r := range all.DesignRules {
		if want := r.Key == "filter-keeps-its-state-in-the-url"; r.Automated != want {
			t.Errorf("%s automated = %v, want %v", r.Key, r.Automated, want)
		}
	}
	if !strings.Contains(instructions, "livt://design-rule/gui/") {
		t.Error("instructions do not show how a test claims a design rule")
	}
}
