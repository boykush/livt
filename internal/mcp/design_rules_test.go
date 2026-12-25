package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/designref"
	"github.com/boykush/livt/internal/uri"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func newDesignRuleTestServer(t *testing.T) *Server {
	t.Helper()
	s := newTestServer(t)
	dir := filepath.Join(s.cfg.Root, "design-rules")
	writeFile(t, filepath.Join(dir, "gui.yaml"), `- key: filter-keeps-its-state-in-the-url
  name: 絞り込みの状態はURLに残る
- key: no-color-alone
  name: 色だけに頼らない
  purpose: 色の見分けがつかなくても読めるようにする
  behaviors:
    - 状態は言葉でも示す
`)
	writeFile(t, filepath.Join(dir, "mcp.yaml"), "- key: reading-an-unknown-key-is-not-found\n  name: キーやURIで1つを読むとき、存在しなければ not found を返す\n")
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
		r.Purpose != "色の見分けがつかなくても読めるようにする" ||
		len(r.Behaviors) != 1 || r.Behaviors[0] != "状態は言葉でも示す" || r.URI != "livt://design-rule/gui/no-color-alone" {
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

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-09/example/EX-05
func TestReadDesignRuleReturnsThePlacesThatPointAtIt(t *testing.T) {
	s := newDesignRuleTestServer(t)
	data, err := json.Marshal(collect.Report{Repo: "acme/web", Rev: "abc", Citations: []automation.Citation{}, DesignRuleReferences: []designref.Reference{
		{URI: "livt://design-rule/gui/no-color-alone", File: "src/Badge.stories.js", Line: 3},
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme-web.json"), string(data))

	got := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/gui/no-color-alone").DesignRule
	if len(got.References) != 1 || got.References[0].Repo != "acme/web" || got.References[0].File != "src/Badge.stories.js" || got.References[0].Line != 3 {
		t.Errorf("references = %+v, want the one reported", got.References)
	}
	other := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/gui/filter-keeps-its-state-in-the-url").DesignRule
	if len(other.References) != 0 {
		t.Errorf("references = %+v, want none for a rule nothing points at", other.References)
	}
}
