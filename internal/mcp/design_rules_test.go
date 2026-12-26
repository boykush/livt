package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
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
	writeFile(t, filepath.Join(dir, "newest-first.yaml"), "interfaces: [gui, mcp]\nname: 新しい順に並ぶ\n")
	writeFile(t, filepath.Join(dir, "no-color-alone.yaml"), `interfaces: [gui]
name: 色だけに頼らない
purpose: 色の見分けがつかなくても読めるようにする
behaviors:
  - 状態は言葉でも示す
`)
	writeFile(t, filepath.Join(dir, "unknown-key-is-not-found.yaml"), "interfaces: [mcp]\nname: キーやURIで1つを読むとき、存在しなければ not found を返す\n")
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
	if !slices.Equal(first.Interfaces, []string{"gui", "mcp"}) || first.Key != "newest-first" ||
		first.Name != "新しい順に並ぶ" || first.URI != "livt://design-rule/newest-first" {
		t.Errorf("first = %+v, want the first rule with its interfaces, name and uri", first)
	}
	if !strings.Contains(instructions, listDesignRulesTool) {
		t.Errorf("instructions do not name %s", listDesignRulesTool)
	}

	// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-10/example/EX-01
	// A rule kept at two interfaces is in the list of each.
	for iface, want := range map[string][]string{
		"gui": {"newest-first", "no-color-alone"},
		"mcp": {"newest-first", "unknown-key-is-not-found"},
	} {
		one, _ := callListDesignRules(t, s, map[string]any{"interface": iface})
		var got []string
		for _, r := range one.DesignRules {
			got = append(got, r.Key)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s's design rules = %v, want %v", iface, got, want)
		}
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
	got := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/no-color-alone")
	r := got.DesignRule
	if !slices.Equal(r.Interfaces, []string{"gui"}) || r.Key != "no-color-alone" || r.Name != "色だけに頼らない" ||
		r.Purpose != "色の見分けがつかなくても読めるようにする" ||
		len(r.Behaviors) != 1 || r.Behaviors[0] != "状態は言葉でも示す" || r.URI != "livt://design-rule/no-color-alone" {
		t.Errorf("design rule = %+v", r)
	}
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-07/example/EX-08
func TestReadDesignRuleNotFound(t *testing.T) {
	s := newDesignRuleTestServer(t)
	for _, raw := range []string{
		"livt://design-rule/no-such-rule",
		// The key exists; an interface is no part of the address.
		"livt://design-rule/gui/no-color-alone",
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
		{URI: "livt://design-rule/no-color-alone", File: "src/Badge.stories.js", Line: 3},
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme-web.json"), string(data))

	got := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/no-color-alone").DesignRule
	if len(got.References) != 1 || got.References[0].Repo != "acme/web" || got.References[0].File != "src/Badge.stories.js" || got.References[0].Line != 3 {
		t.Errorf("references = %+v, want the one reported", got.References)
	}
	other := readResource[designRuleResult](t, s.reader(uri.KindDesignRule), "livt://design-rule/newest-first").DesignRule
	if len(other.References) != 0 {
		t.Errorf("references = %+v, want none for a rule nothing points at", other.References)
	}
}
