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

// callListDomainRules asks a connected client for the rules, the way an
// agent working in an implementation repository would.
func callListDomainRules(t *testing.T, s *Server) (listDomainRulesOutput, string) {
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

	res, err := cs.CallTool(ctx, &mcpsdk.CallToolParams{Name: listDomainRulesTool, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call %s: %v", listDomainRulesTool, err)
	}
	var out listDomainRulesOutput
	if err := json.Unmarshal([]byte(contentText(res)), &out); err != nil {
		t.Fatalf("decode %s: %v", listDomainRulesTool, err)
	}
	return out, cs.InitializeResult().Instructions
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-07/example/EX-02
func TestListDomainRulesReachesARuleNamedInAnotherRepository(t *testing.T) {
	s := newTestServer(t)
	// The rule is named in the repository that holds the domain model, and the
	// application, in a repository of its own, only points at it.
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "design.json"), `{
  "repo": "acme/design", "rev": "d00d", "citations": [],
  "domain_rules": [
    {"key": "price-includes-tax", "name": "価格は税込みで持つ", "terms": ["livt://ubiquitous/story"],
     "file": "domain/price.ts", "line": 4, "url": "https://github.com/acme/design/blob/d00d/domain/price.ts#L4"}
  ]
}`)
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "app.json"), `{
  "repo": "acme/app", "rev": "abc1", "citations": [],
  "domain_rules": [{"key": "price-includes-tax", "file": "internal/cart.go", "line": 12}]
}`)

	out, _ := callListDomainRules(t, s)

	if len(out.DomainRules) != 1 {
		t.Fatalf("rules = %+v, want the one key joined across both repositories", out.DomainRules)
	}
	rule := out.DomainRules[0]
	if rule.Key != "price-includes-tax" || len(rule.Names) != 1 || rule.Names[0] != "価格は税込みで持つ" {
		t.Errorf("rule = %+v, want its key and name", rule)
	}
	if len(rule.Terms) != 1 || rule.Terms[0] != "livt://ubiquitous/story" {
		t.Errorf("terms = %v, want the term it points at", rule.Terms)
	}
	if len(rule.Places) != 2 {
		t.Fatalf("places = %+v, want both lines", rule.Places)
	}
	source := rule.Places[0]
	if !source.Named || source.Repo != "acme/design" || source.File != "domain/price.ts" || source.Line != 4 || source.URL == "" {
		t.Errorf("first place = %+v, want the naming line in the repository that names it, with where to read it", source)
	}
	if follower := rule.Places[1]; follower.Named || follower.Repo != "acme/app" {
		t.Errorf("second place = %+v, want the application's line that only points at it", follower)
	}
}

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-10/example/EX-02
func TestADomainRuleIsListedByKeyWithNoURI(t *testing.T) {
	s := newTestServer(t)
	writeFile(t, filepath.Join(s.cfg.Root, "automations", "acme", "app.json"), `{"repo": "acme/app", "citations": [],
  "domain_rules": [{"key": "price-includes-tax", "name": "価格は税込みで持つ", "terms": ["livt://ubiquitous/story"], "file": "price.go", "line": 4}]}`)

	rules, err := s.cfg.domainRules()
	if err != nil {
		t.Fatal(err)
	}
	listed, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(listed), `"key":"price-includes-tax"`) || strings.Contains(string(listed), `"uri"`) {
		t.Errorf("listed %s, want the key and no uri", listed)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-01/example/EX-03
func TestListDomainRulesIsEmptyWhenNoRepositoryReportedOne(t *testing.T) {
	out, _ := callListDomainRules(t, newTestServer(t))

	if out.DomainRules == nil || len(out.DomainRules) != 0 {
		t.Errorf("rules = %#v, want an empty list: a livt repository holds none of its own", out.DomainRules)
	}
}

// livt:automates livt://mapping/read-ubiquitous-rules-from-implementation/rule/R-02/example/EX-01
// The handshake teaches both markers, each from the scanner's own constant, so
// an agent is never left to write a domain rule as a claim on a rule of an
// example mapping.
func TestInstructionsTeachTheDomainRuleMarkerApartFromTheClaim(t *testing.T) {
	_, instructions := callListDomainRules(t, newTestServer(t))

	if !strings.Contains(instructions, codification.Marker) || !strings.Contains(instructions, automation.Marker) {
		t.Errorf("instructions = %q, want both markers", instructions)
	}
	if !strings.Contains(instructions, listDomainRulesTool) {
		t.Errorf("instructions = %q, want the tool that lists the rules", instructions)
	}
}

// livt:automates livt://mapping/point-at-domain-rules-from-example-mappings/rule/R-05/example/EX-03
// The server cannot check whether a test goes through a domain rule, so what
// it can do is say when a claim is not to be written.
func TestInstructionsSayWhenARuleNamingDomainRulesIsNotClaimed(t *testing.T) {
	_, instructions := callListDomainRules(t, newTestServer(t))

	for _, want := range []string{"domain_rules", "goes through those domain rules", "do not claim"} {
		if !strings.Contains(instructions, want) {
			t.Errorf("instructions lack %q", want)
		}
	}
}
