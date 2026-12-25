package designref

import "strings"

// Reported is one implementation repository's references, as its report
// holds them.
type Reported struct {
	Repo       string
	Rev        string
	References []Reference
}

// Place is one line that points at a design rule, with the repository it was
// read from.
type Place struct {
	Repo string
	Rev  string
	File string
	Line int
	// URL is where the line can be read on the forge, empty when the host
	// could not be identified.
	URL string
}

// Label names the place the way a reader scans it: the repository and the
// file, without the path that only a machine follows.
func (p Place) Label() string {
	name := p.File[strings.LastIndexByte(p.File, '/')+1:]
	if p.Repo == "" {
		return name
	}
	return p.Repo[strings.LastIndexByte(p.Repo, '/')+1:] + ": " + name
}

// Index answers which places point at a design rule.
type Index struct {
	byURI map[string][]Place
}

// NewIndex gathers every repository's references by the design rule they
// point at.
func NewIndex(reported []Reported) *Index {
	idx := &Index{byURI: map[string][]Place{}}
	for _, r := range reported {
		for _, ref := range r.References {
			idx.byURI[ref.URI] = append(idx.byURI[ref.URI], Place{
				Repo: r.Repo, Rev: r.Rev, File: ref.File, Line: ref.Line, URL: ref.URL,
			})
		}
	}
	return idx
}

// For returns the places that point at the design rule with this URI.
func (i *Index) For(uri string) []Place {
	if i == nil {
		return nil
	}
	return i.byURI[uri]
}
