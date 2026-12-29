package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/boykush/livt/internal/uri"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerResources exposes the livt repository as addressable resources, so a client
// reads the livt repository by URI (opportunity -> story map -> story -> mapping -> rule ->
// example, with the canvas, questions, and ubiquitous terms linked alongside)
// rather than calling a tool.
// Only resource templates are advertised — no concrete resources and no
// subscribe — keeping the server stateless with every read served fresh.
func (s *Server) registerResources(srv *mcpsdk.Server) {
	// The list of what is readable is the list of shapes a livt URI can take,
	// and not one kept here: a shape added to uri.Shapes is registered with no
	// change to this file.
	for _, shape := range uri.Shapes {
		words := resourceWords[shape.Template]
		if words.Name == "" {
			// A shape nobody has described yet is still readable. A test
			// holds every shape to a description of its own.
			words = resourceWording{Name: string(shape.Kind), Title: string(shape.Kind)}
		}
		srv.AddResourceTemplate(&mcpsdk.ResourceTemplate{
			Name:        words.Name,
			Title:       words.Title,
			Description: words.Description,
			MIMEType:    "application/json",
			URITemplate: shape.Template,
		}, s.reader(shape.Kind))
	}
}

// resourceWording is what a client is told about one shape.
type resourceWording struct {
	Name, Title, Description string
}

// resourceWords describes each shape to a client, keyed by its template.
var resourceWords = map[string]resourceWording{
	uri.MappingTemplate: {
		Name:        "example-mapping",
		Title:       "Example mapping",
		Description: "An example mapping (rules, examples, questions, ubiquitous terms) for a story, addressed by story key. Every rule, example, and question inside carries its own uri — the address to read next or to cite. story_uri is present when a story file exists for the key; name is the mapping's own name when it has one, and the only name a mapping with no story file carries.",
	},
	uri.RuleTemplate: {
		Name:        "rule",
		Title:       "Rule",
		Description: "A single rule, its status, its examples, and its automation record (issues, automated) from a story's example mapping. status is proposed while the rule is provisional, put forward but not yet agreed — a candidate to discuss, not a decision to automate — accepted once it is, and rejected or retired once it has closed. Rule ids restart in every mapping, so the whole uri — story key included — is what addresses this rule. A closed rule resolves too, carrying retired: true and, when something took its place, superseded_by: the uris to read next.",
	},
	uri.ExampleTemplate: {
		Name:        "example",
		Title:       "Example",
		Description: "A single example of a rule. Example ids are numbered within their rule, so the address carries the rule id: EX-01 names nothing on its own. A retired example resolves too, carrying retired: true and any superseded_by uris.",
	},
	uri.QuestionTemplate: {
		Name:        "question",
		Title:       "Question",
		Description: "A single question from a story's example mapping. Questions hang off the mapping rather than off a rule, so the address stops at the story key. A retired question resolves too, carrying retired: true; a question settled into a rule carries that rule in superseded_by, which is where its answer landed.",
	},
	uri.OpportunityTemplate: {
		Name:        "opportunity",
		Title:       "Opportunity",
		Description: "One thing the product could take on — a user problem together with the business benefit of solving it — addressed by opportunity key. Carries the statement, the uri of its canvas when one has been filled in, and its story_map when one has been drawn. Read this to learn why a story map exists before reading what it maps.",
	},
	uri.OpportunityCanvasTemplate: {
		Name:        "opportunity-canvas",
		Title:       "Opportunity canvas",
		Description: "The Opportunity Canvas filled in for an opportunity: ten boxes holding the problems, the users, what they do today, the business challenges, the value and metrics, the adoption strategy, and the budget. Every box is returned, empty ones included — a blank box records a question the opportunity has not answered yet. A canvas stands without an opportunity file: opportunity_key is always there, opportunity_uri only when an opportunity file shares the key.",
	},
	uri.StoryMapTemplate: {
		Name:        "story-map",
		Title:       "Story map",
		Description: "The user story map drawn for an opportunity (activities, steps, story cards, releases, ubiquitous terms), addressed by the opportunity's key: an opportunity has one map, filed under its key. opportunity_key is that key, opportunity_uri the opportunity when a file describes it; name is the map's own, or the key when it has none.",
	},
	uri.StoryTemplate: {
		Name:        "story",
		Title:       "Story",
		Description: "A story's name, body, and frontmatter meta, addressed by story key, plus the uris of its example mapping and of the opportunities it sits on.",
	},
	uri.TermTemplate: {
		Name:        "ubiquitous-term",
		Title:       "Ubiquitous language term",
		Description: "A ubiquitous language term's name, definition in body, and explanation of the concept in explanation where it has one, addressed by term key. This shape addresses a term that holds across contexts; one scoped to a single context is addressed by ubiquitous-term-in-context instead.",
	},
	uri.DesignRuleTemplate: {
		Name:        "design-rule",
		Title:       "Design rule",
		Description: "A design rule: a rule kept at an interface the product is used through, addressed by key. interfaces are the ones it is kept at, one or more. name is the rule's statement, purpose says why in one sentence, and behaviors, where it has them, are the finer things the rule lets a user do. references are the places in implementation repositories that point at the rule with the livt:design-rule mark: where to look for how it is applied, not a claim that it is kept.",
	},
	uri.DomainRuleTemplate: {
		Name:        "domain-rule",
		Title:       "Domain rule",
		Description: "A domain rule: a rule the domain code itself promises, about a term of the ubiquitous language, addressed by key. It is written in an implementation repository and read from what each last reported, so a key marked since then is not found yet. names holds its name (one, unless no line names it yet or two lines disagree), terms the uri of the term it is about, and places every line carrying the key; the place marked named is the source to read it in.",
	},
	uri.ScopedTermTemplate: {
		Name:        "ubiquitous-term-in-context",
		Title:       "Ubiquitous language term in a context",
		Description: "A ubiquitous language term scoped to one context, addressed by context and term key. A context is optional and bounds where the term's meaning holds, so the same term key can name one thing across contexts and another inside one — the ctx is part of what addresses this term, not a label on it.",
	},
}

// reader serves the URIs that address one kind.
func (s *Server) reader(want uri.Kind) mcpsdk.ResourceHandler {
	return func(_ context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
		return s.read(req.Params.URI, want)
	}
}

// read serves one resource. The URI has to parse as the shape its own template
// advertises, so a handler never answers for a neighbouring shape. Resolving
// goes through Resolve — the same entry the CLI uses, which is what keeps the
// two surfaces on one JSON shape.
func (s *Server) read(resURI string, want uri.Kind) (*mcpsdk.ReadResourceResult, error) {
	p, ok := uri.Parse(resURI)
	if !ok || p.Kind != want {
		return nil, mcpsdk.ResourceNotFoundError(resURI)
	}
	payload, err := s.Resolve(p)
	if errors.Is(err, ErrNotFound) {
		return nil, mcpsdk.ResourceNotFoundError(resURI)
	}
	if err != nil {
		return nil, err
	}
	return jsonResource(resURI, payload)
}

// jsonResource marshals v as the single application/json content of a resource.
func jsonResource(resURI string, v any) (*mcpsdk.ReadResourceResult, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &mcpsdk.ReadResourceResult{
		Contents: []*mcpsdk.ResourceContents{{
			URI:      resURI,
			MIMEType: "application/json",
			Text:     string(body),
		}},
	}, nil
}
