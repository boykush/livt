// Package mcp serves the livt repository (opportunities and their canvases,
// story maps, stories, example mappings, ubiquitous language) over the Model
// Context Protocol so
// implementation repos can fetch what was decided for a story or rule without reading
// livt's source. The livt repository usually lives in a separate checkout from the
// consumer, so Config.Root locates it explicitly.
package mcp

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"time"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/designref"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// httpPath is where the Streamable HTTP transport is mounted. Consumers point
// their MCP client at this path, e.g. http://localhost:5488/mcp.
const httpPath = "/mcp"

// instructions rides the MCP handshake, so it reaches the consuming agent on
// every session. It carries the one practice the payloads cannot teach on their
// own: how to cite the livt repository in artifacts that outlive the connection.
const instructions = `livt serves the livt repository: opportunities and their canvases, story maps, stories, example mappings, ubiquitous language, and design rules. It is the product's text — what the team has agreed on the opportunities it is working on, not a specification of everything the product already does — and it is read-only.

The words in it mean what its ubiquitous language says, which may differ from their usual meaning. Look a word up with ` + listTermsTool + `, even one you already know, before naming things in code and tests and before deciding what something is or where it belongs.

Cite the livt repository by livt URI. Whenever a rule, example, or question is referenced outside the livt repository — a test comment, an issue body, a commit message, a PR description — copy the "uri" from the result verbatim, and never write a bare "id". Ids are unique only within one mapping file, so R-02 exists in every mapping and identifies nothing on its own.

    good: // livt://mapping/place-order-with-saved-card/rule/R-13/example/EX-01
    bad:  // R-13 EX-01

A test that automates a rule or an example claims it, and a claim carries the marker ` + automation.Marker + `: the comment line holds the marker and that one livt URI, nothing else. Everywhere else the bare URI is what you want — production code cites rules for context too, and only a marked line is collected as automation. Where in the file the marked comment sits is your repository's convention, not livt's.

    claim:     // ` + automation.Marker + ` livt://mapping/place-order-with-saved-card/rule/R-13/example/EX-01
    reference: // livt://mapping/place-order-with-saved-card/rule/R-13

A domain rule is the other thing a comment can hold: a rule the domain code itself promises, about a term of the ubiquitous language. It is not decided in the livt repository. It lives in the implementation, named on one line by a key, a name and the uri of the term it is about, and any other line that follows it carries the key alone; ` + listDomainRulesTool + ` returns the ones every repository has reported, each with its uri, livt://domain-rule/{domain_rule_key}, to cite it by in text such as an issue or a definition. A rule of an example mapping is never written this way.

    names it:   // ` + codification.Marker + ` prices-include-tax "A price is shown with tax" livt://ubiquitous/price
    follows it: // ` + codification.Marker + ` prices-include-tax

A rule of an example mapping can name the domain rules it stands on; they come back with the rule as domain_rules, by key, uri and name. A claim on such a rule says more than that the outcome is right: it says the behaviour goes through those domain rules. Claim it when the code under test reaches the domain code, or the result of an API backed by it, and the test's data makes the domain rule matter, such as one retired item among five. Add that data first when it is missing. When the judgement is copied in place, do not claim, even if the outcome is right: the rule then stays unautomated, which is true. Leave the cases the domain rule tells apart to the domain code.

A design rule is a rule kept at an interface the product is used through, such as a GUI, an MCP server or a CLI. It is written in the livt repository, as a sentence that can be answered as kept or not, and has a livt URI; one rule can be kept at several interfaces. ` + listDesignRulesTool + ` returns them all, each with its interfaces. Read the ones of the interface you are working on before adding a screen, a tool or a command to it. Point at a design rule once, from what keeps it for the rest: a component, in its component catalogue if there is one, or else the shared code:

    reference: // ` + designref.Marker + ` livt://design-rule/{design_rule_key}

A reference is collected and listed with the design rule. It is not automation and claims nothing about the rule being kept, so ` + automation.Marker + ` never takes a design rule.

A published living-document URL is a convenience link for humans, not the citation form: it depends on where the site is deployed, and the livt URI does not.`

// Config locates the livt repository. Root points at the repository's root; the
// input subdirectories are derived from it the same way build/serve lay them out,
// unless Dirs places them.
type Config struct {
	Root string
	// Dirs, when set, says where each input directory is instead of deriving
	// it from Root. The builder resolves through this Config too, and its
	// directories are its own fields rather than a fixed layout.
	Dirs *Dirs
}

// Dirs is the livt repository's input layout, one directory per kind of item.
type Dirs struct {
	Opportunities string
	Canvases      string
	Mappings      string
	Stories       string
	USM           string
	Ubiquitous    string
	DesignRules   string
	Automations   string
}

func (c Config) opportunitiesDir() string {
	if c.Dirs != nil {
		return c.Dirs.Opportunities
	}
	return filepath.Join(c.Root, "opportunities")
}

func (c Config) canvasesDir() string {
	if c.Dirs != nil {
		return c.Dirs.Canvases
	}
	return filepath.Join(c.Root, "discoveries", "opportunity-canvases")
}

// automationsDir holds the reports the implementation repositories push, read
// per request like everything else so a long-running server serves what was
// merged a moment ago.
func (c Config) automationsDir() string {
	if c.Dirs != nil {
		return c.Dirs.Automations
	}
	return filepath.Join(c.Root, "automations")
}

func (c Config) mappingsDir() string {
	if c.Dirs != nil {
		return c.Dirs.Mappings
	}
	return filepath.Join(c.Root, "discoveries", "example-mappings")
}

func (c Config) storiesDir() string {
	if c.Dirs != nil {
		return c.Dirs.Stories
	}
	return filepath.Join(c.Root, "stories")
}

func (c Config) usmDir() string {
	if c.Dirs != nil {
		return c.Dirs.USM
	}
	return filepath.Join(c.Root, "discoveries", "usm")
}

func (c Config) ubiquitousDir() string {
	if c.Dirs != nil {
		return c.Dirs.Ubiquitous
	}
	return filepath.Join(c.Root, "ubiquitous")
}

func (c Config) designRulesDir() string {
	if c.Dirs != nil {
		return c.Dirs.DesignRules
	}
	return filepath.Join(c.Root, "design-rules")
}

// Server exposes the livt repository under Config over MCP. version is the livt build
// version, reported in the MCP handshake (distinct from the per-result
// spec_version, which is the livt repository's git revision).
type Server struct {
	cfg     Config
	version string
}

func NewServer(cfg Config, version string) *Server {
	return &Server{cfg: cfg, version: version}
}

// Run serves the tools over stdio, blocking until the client disconnects or ctx
// is cancelled.
func (s *Server) Run(ctx context.Context) error {
	return s.mcpServer().Run(ctx, &mcpsdk.StdioTransport{})
}

// RunHTTP serves the livt repository over Streamable HTTP at addr, blocking until ctx is
// cancelled. The livt repository is read-only and identical for every client, so the
// handler is stateless: each request is served from a temporary session with no
// retained per-client state, which lets one local server back many repos.
// Responses are plain JSON -- the server never pushes server-initiated
// notifications, so it needs no event stream.
func (s *Server) RunHTTP(ctx context.Context, addr string) error {
	httpSrv := &http.Server{Addr: addr, Handler: s.httpHandler()}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()
	if err := httpSrv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// httpHandler builds the Streamable HTTP handler mounted at httpPath. Split out
// from RunHTTP so tests can drive it via httptest without binding a port.
func (s *Server) httpHandler() http.Handler {
	srv := s.mcpServer()
	handler := mcpsdk.NewStreamableHTTPHandler(
		func(*http.Request) *mcpsdk.Server { return srv },
		&mcpsdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
	mux := http.NewServeMux()
	mux.Handle(httpPath, handler)
	return mux
}

// mcpServer builds the configured SDK server. Split out so tests can assert tool
// registration without standing up a transport.
func (s *Server) mcpServer() *mcpsdk.Server {
	srv := mcpsdk.NewServer(
		&mcpsdk.Implementation{Name: "livt", Version: s.version},
		&mcpsdk.ServerOptions{Instructions: instructions},
	)
	s.registerTools(srv)
	s.registerResources(srv)
	return srv
}
