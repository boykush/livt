package mcp

// livt:automates livt://mapping/trace-test-to-rule/rule/R-04

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/boykush/livt/internal/uri"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// everyKind is one URI of each shape the livt repository can address, against the
// fixture newTestServer builds.
var everyKind = []string{
	"livt://mapping/demo",
	"livt://mapping/demo/rule/R-01",
	"livt://mapping/demo/rule/R-01/example/EX-01",
	"livt://mapping/demo/question/Q-01",
	"livt://story-map/demo-map",
	"livt://story/demo",
	"livt://ubiquitous/story",
	"livt://opportunity/demo-map",
	"livt://opportunity-canvas/demo-map",
}

// livt:automates livt://mapping/trace-test-to-rule/rule/R-04/example/EX-02
// What the CLI prints is what an MCP resources/read serves. Both go through
// Resolve, and this drives a real session to hold that to the byte.
func TestResolveMatchesTheMCPResourceRead(t *testing.T) {
	ctx := context.Background()
	s := newTestServer(t)

	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	serverSession, err := s.mcpServer().Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer cs.Close()

	for _, raw := range everyKind {
		read, err := cs.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: raw})
		if err != nil {
			t.Errorf("resources/read %s: %v", raw, err)
			continue
		}
		p, ok := uri.Parse(raw)
		if !ok {
			t.Errorf("Parse(%q) failed", raw)
			continue
		}
		payload, err := s.Resolve(p)
		if err != nil {
			t.Errorf("Resolve(%s): %v", raw, err)
			continue
		}
		body, err := json.Marshal(payload)
		if err != nil {
			t.Errorf("marshal %s: %v", raw, err)
			continue
		}
		if got, want := string(body), read.Contents[0].Text; got != want {
			t.Errorf("%s\n CLI: %s\n MCP: %s", raw, got, want)
		}
	}
}

// livt:automates livt://mapping/trace-test-to-rule/rule/R-04/example/EX-01
// Every kind the livt repository holds resolves, not just the rules.
func TestResolveEveryKind(t *testing.T) {
	s := newTestServer(t)
	for _, raw := range everyKind {
		p, ok := uri.Parse(raw)
		if !ok {
			t.Errorf("Parse(%q) failed", raw)
			continue
		}
		if _, err := s.Resolve(p); err != nil {
			t.Errorf("Resolve(%s): %v", raw, err)
		}
	}
}

// A URI whose shape is fine but whose item is absent is not the same failure as
// a livt repository that will not read, so only the first is ErrNotFound.
func TestResolveReportsMissingItemsAsNotFound(t *testing.T) {
	s := newTestServer(t)
	for _, raw := range []string{
		"livt://mapping/nope",
		"livt://mapping/demo/rule/R-99",
		"livt://mapping/demo/rule/R-01/example/EX-99",
		"livt://mapping/demo/rule/R-02/example/EX-01", // right example id, wrong rule
		"livt://mapping/demo/question/Q-99",
		"livt://story-map/nope",
		"livt://story/nope",
		"livt://ubiquitous/nope",
	} {
		p, ok := uri.Parse(raw)
		if !ok {
			t.Errorf("Parse(%q) failed", raw)
			continue
		}
		if _, err := s.Resolve(p); !errors.Is(err, ErrNotFound) {
			t.Errorf("Resolve(%s) error = %v, want ErrNotFound", raw, err)
		}
	}
}

// Told that a mapping is not there, an agent concludes nothing was decided. A
// file that will not parse has to say so instead.
func TestResolveReportsAnUnreadableFileAsItself(t *testing.T) {
	root := t.TempDir()
	broken := "name: [注文\n"
	writeFile(t, filepath.Join(root, "discoveries", "example-mappings", "demo.yaml"), broken)
	writeFile(t, filepath.Join(root, "discoveries", "usm", "demo.yaml"), broken)
	writeFile(t, filepath.Join(root, "discoveries", "opportunity-canvases", "demo.yaml"), broken)
	writeFile(t, filepath.Join(root, "stories", "demo.md"), "---\n"+broken+"---\n")
	writeFile(t, filepath.Join(root, "opportunities", "demo.md"), "---\n"+broken+"---\n")
	writeFile(t, filepath.Join(root, "ubiquitous", "demo.md"), "---\n"+broken+"---\n")
	cfg := Config{Root: root}
	s := NewServer(cfg, "test")

	for _, raw := range []string{
		"livt://mapping/demo",
		"livt://mapping/demo/rule/R-01",
		"livt://mapping/demo/rule/R-01/example/EX-01",
		"livt://mapping/demo/question/Q-01",
		"livt://story-map/demo",
		"livt://opportunity-canvas/demo",
		"livt://story/demo",
		"livt://opportunity/demo",
		"livt://ubiquitous/demo",
	} {
		p, ok := uri.Parse(raw)
		if !ok {
			t.Fatalf("Parse(%q) failed", raw)
		}
		_, resolved := s.Resolve(p)
		for _, err := range []error{resolved, cfg.Verify(p)} {
			if err == nil || errors.Is(err, ErrNotFound) {
				t.Errorf("%s: error = %v, want the reason the file could not be read", raw, err)
			}
		}
	}
}
