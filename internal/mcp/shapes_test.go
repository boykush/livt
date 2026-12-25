package mcp

import (
	"context"
	"slices"
	"testing"

	"github.com/boykush/livt/internal/uri"
	"github.com/boykush/livt/internal/uri/uritest"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// livt:ubiquitous-rule livt-uri-readable-and-has-a-page
func TestEveryShapeOfALivtURIIsReadOverMCP(t *testing.T) {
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

	listed, err := cs.ListResourceTemplates(ctx, nil)
	if err != nil {
		t.Fatalf("list resource templates: %v", err)
	}
	var advertised []string
	for _, tm := range listed.ResourceTemplates {
		advertised = append(advertised, tm.URITemplate)
	}
	slices.Sort(advertised)
	want := slices.Sorted(slices.Values(uri.Templates))
	if !slices.Equal(advertised, want) {
		t.Errorf("advertised %v, want every shape and nothing else: %v", advertised, want)
	}

	for _, shape := range uri.Shapes {
		if resourceWords[shape.Template].Description == "" {
			t.Errorf("%s is registered with no description of its own", shape.Template)
		}
		raw := uritest.Fill(t, shape.Template)
		res, err := cs.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: raw})
		if err != nil {
			t.Errorf("read %s: %v", raw, err)
			continue
		}
		if len(res.Contents) != 1 || res.Contents[0].Text == "" {
			t.Errorf("read %s: got %+v, want one JSON body", raw, res.Contents)
		}
	}
}
