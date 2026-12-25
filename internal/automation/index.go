package automation

import (
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
)

// Reported is one implementation repository's citations, as its report holds
// them: whose answer they are, and at which revision it was read.
type Reported struct {
	Repo      string
	Rev       string
	Citations []Citation
}

// Index answers what automates a point of the livt repository.
type Index struct {
	byURI map[string][]domain.Automation
}

// NewIndex gathers every repository's citations by the URI they claim.
func NewIndex(reported []Reported) *Index {
	idx := &Index{byURI: map[string][]domain.Automation{}}
	for _, r := range reported {
		for _, c := range r.Citations {
			idx.byURI[c.URI] = append(idx.byURI[c.URI], domain.Automation{
				Repo: r.Repo, Rev: r.Rev, File: c.File, Line: c.Line, URL: c.URL,
			})
		}
	}
	return idx
}

// For returns what automates this exact URI. A rule and its examples are asked
// for separately and neither answers for the other: deriving one from the
// other would be an inference, and the test author already said which they
// meant.
func (i *Index) For(uri string) []domain.Automation {
	if i == nil {
		return nil
	}
	return i.byURI[uri]
}

// Attach hangs the collected citations onto a mapping's rules and examples.
// The mapping on disk says nothing about automation, so this is the only place
// a board learns what the tests cover.
func (i *Index) Attach(em *domain.ExampleMapping) {
	if i == nil || em == nil {
		return
	}
	key := em.StoryKey.Value
	for ri := range em.Rules {
		r := &em.Rules[ri]
		r.Automations = i.For(uri.Rule(key, r.ID))
		for ei := range r.Examples {
			ex := &r.Examples[ei]
			ex.Automations = i.For(uri.Example(key, r.ID, ex.ID))
		}
	}
}
