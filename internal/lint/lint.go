// Package lint finds what livt can read but a team will find hard to maintain.
// What livt cannot read is not looked for here: reading it already fails.
package lint

import (
	"path/filepath"

	"github.com/boykush/livt/internal/parser"
)

// LongDefinition is a term whose definition's prose is over the limit.
type LongDefinition struct {
	// Path is the term's file, relative to the ubiquitous directory.
	Path   string
	Name   string
	Length int
}

// Definitions reads every term under ubiquitousDir and answers with how many
// it read and which of their definitions are longer than limit.
func Definitions(ubiquitousDir string, limit int) (checked int, long []LongDefinition, err error) {
	terms, err := parser.ParseAllTerms(ubiquitousDir)
	if err != nil {
		return 0, nil, err
	}
	for _, t := range terms {
		n := length(t.Body)
		if n <= limit {
			continue
		}
		name := t.Name
		if name == "" {
			name = t.Key
		}
		long = append(long, LongDefinition{Path: filepath.Join(t.Ctx, t.Key+".md"), Name: name, Length: n})
	}
	return len(terms), long, nil
}
