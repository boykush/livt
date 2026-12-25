package mcp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// callListUbiquitousRules asks a connected client for the rules, the way an
// agent working in an implementation repository would.
func callListUbiquitousRules(t *testing.T, s *Server) (listUbiquitousRulesOutput, string) {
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

	res, err := cs.CallTool(ctx, &mcpsdk.CallToolParams{Name: listUbiquitousRulesTool, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call %s: %v", listUbiquitousRulesTool, err)
	}
	var out listUbiquitousRulesOutput
	if err := json.Unmarshal([]byte(contentText(res)), &out); err != nil {
		t.Fatalf("decode %s: %v", listUbiquitousRulesTool, err)
	}
	return out, cs.InitializeResult().Instructions
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-07/example/EX-01
func TestListUbiquitousRulesReachesARuleNamedInAnotherRepository(t *testing.T) {
	s := newTestServer(t)
	// The rule is named beside the design system's Storybook story, and the
	// application, in a repository of its own, only points at it.
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "design.json"), `{
  "repo": "acme/design", "rev": "d00d", "citations": [],
  "ubiquitous_rules": [
    {"key": "no-color-alone", "name": "色だけに頼らない", "terms": ["livt://ubiquitous/story"],
     "file": "src/Sticky.stories.tsx", "line": 4, "url": "https://github.com/acme/design/blob/d00d/src/Sticky.stories.tsx#L4"}
  ]
}`)
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "app.json"), `{
  "repo": "acme/app", "rev": "abc1", "citations": [],
  "ubiquitous_rules": [{"key": "no-color-alone", "file": "internal/board.go", "line": 12}]
}`)

	out, _ := callListUbiquitousRules(t, s)

	if len(out.UbiquitousRules) != 1 {
		t.Fatalf("rules = %+v, want the one key joined across both repositories", out.UbiquitousRules)
	}
	rule := out.UbiquitousRules[0]
	if rule.Key != "no-color-alone" || len(rule.Names) != 1 || rule.Names[0] != "色だけに頼らない" {
		t.Errorf("rule = %+v, want its key and name", rule)
	}
	if len(rule.Terms) != 1 || rule.Terms[0] != "livt://ubiquitous/story" {
		t.Errorf("terms = %v, want the term it points at", rule.Terms)
	}
	if len(rule.Places) != 2 {
		t.Fatalf("places = %+v, want both lines", rule.Places)
	}
	source := rule.Places[0]
	if !source.Named || source.Repo != "acme/design" || source.File != "src/Sticky.stories.tsx" || source.Line != 4 || source.URL == "" {
		t.Errorf("first place = %+v, want the naming line in the design system, with where to read it", source)
	}
	if follower := rule.Places[1]; follower.Named || follower.Repo != "acme/app" {
		t.Errorf("second place = %+v, want the application's line that only points at it", follower)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-01/example/EX-03
func TestListUbiquitousRulesIsEmptyWhenNoRepositoryReportedOne(t *testing.T) {
	out, _ := callListUbiquitousRules(t, newTestServer(t))

	if out.UbiquitousRules == nil || len(out.UbiquitousRules) != 0 {
		t.Errorf("rules = %#v, want an empty list: a livt repository holds none of its own", out.UbiquitousRules)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-02/example/EX-01
// The handshake teaches both markers, each from the scanner's own constant, so
// an agent is never left to write a ubiquitous rule as a claim on a rule of an
// example mapping.
func TestInstructionsTeachTheUbiquitousRuleMarkerApartFromTheClaim(t *testing.T) {
	_, instructions := callListUbiquitousRules(t, newTestServer(t))

	if !strings.Contains(instructions, codification.Marker) || !strings.Contains(instructions, automation.Marker) {
		t.Errorf("instructions = %q, want both markers", instructions)
	}
	if !strings.Contains(instructions, listUbiquitousRulesTool) {
		t.Errorf("instructions = %q, want the tool that lists the rules", instructions)
	}
}
