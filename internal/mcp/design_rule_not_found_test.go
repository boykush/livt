package mcp

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/uri"
	"github.com/boykush/livt/internal/uri/uritest"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Every shape is read through one function, so the rule is checked here once,
// over every shape, and a shape added later is held to it without a test of
// its own.
//
// livt:automates livt://design-rule/mcp/reading-an-unknown-key-is-not-found
func TestReadingWhatDoesNotExistIsNotFoundForEveryShape(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	uritest.Write(t, root)
	s := NewServer(Config{Root: root}, "test")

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

	placeholder := regexp.MustCompile(`\{[^}]+\}`)
	for _, shape := range uri.Shapes {
		// The item the repository holds is read, so what follows is about the
		// missing one and not about a shape nothing can read.
		held := uritest.Fill(t, shape.Template)
		if _, err := cs.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: held}); err != nil {
			t.Errorf("read %s: %v", held, err)
			continue
		}
		missing := placeholder.ReplaceAllString(shape.Template, "no-such-item")
		res, err := cs.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: missing})
		if err == nil {
			t.Errorf("%s was read as %v, want not found", missing, res.Contents)
			continue
		}
		if !strings.Contains(strings.ToLower(err.Error()), "not found") {
			t.Errorf("%s: %v, want not found", missing, err)
		}
	}
}
