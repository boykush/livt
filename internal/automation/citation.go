// Package automation carries what an implementation repository's tests say
// they automate. A citation is a claim its author made while writing the test;
// livt records it and shows it, and never decides whether it is true.
package automation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/boykush/livt/internal/comment"
	"github.com/boykush/livt/internal/uri"
)

// Marker separates a claim from a mention. A livt URI alone in a comment is a
// reference — production code cites rules for context too — so only a marked
// line counts as automation.
const Marker = "livt:automates"

// Citation is one line of one test claiming it automates a point of the livt repository.
// File is relative to the scanned repository's root, so the same report reads
// the same wherever it is checked out.
type Citation struct {
	// URI is the point of the livt repository the test claims. It is spelled out in the
	// report because the browsable URL sits beside it, and "uri" next to
	// "url" is one letter apart from the wrong field.
	URI  string `json:"livt_uri"`
	File string `json:"file"`
	Line int    `json:"line"`
	// URL is where a reader can see that line on the forge. Empty when the
	// forge could not be identified: the link is decoration, and its absence
	// never changes whether the citation counts.
	URL string `json:"url,omitempty"`
}

var (
	// citation requires the line to hold the marker, one URI, and nothing
	// else. A trailing "and EX-02" would otherwise be dropped in silence,
	// which is how the old free-form citations lost half their examples.
	citation = regexp.MustCompile(comment.Lead + regexp.QuoteMeta(Marker) + `\s+(\S+)` + comment.Tail)
	attempt  = regexp.MustCompile(comment.Lead + regexp.QuoteMeta(Marker) + `\b`)
)

// Marked reports whether a line means to be a claim, read or not. A line that
// meant to be one and is not is warned about, because a malformed claim that
// scans as nothing is the one failure nobody would see.
func Marked(text string) bool {
	return attempt.MatchString(text)
}

// Read reads the livt URI a marked line claims. It answers with a warning
// rather than a URI when the line cannot be read, and with neither for a
// template, which shows the shape and claims nothing.
func Read(text string) (claimed string, warning string) {
	m := citation.FindStringSubmatch(text)
	if m == nil {
		return "", Marker + " must be followed by one livt URI and nothing else"
	}
	if strings.ContainsAny(m[1], "{}") {
		// A template is documentation showing the shape, not a claim about
		// this file. Skipping it silently is what lets the marker be
		// written about in a README without inventing a citation.
		return "", ""
	}
	if _, ok := uri.Parse(m[1]); !ok {
		return "", fmt.Sprintf("%q is not a livt URI", m[1])
	}
	if _, ok := uri.ParseDesignRule(m[1]); ok {
		// A design rule is pointed at, not automated: a place that has to
		// do with it claims nothing about it being kept, and it has a mark
		// of its own for that.
		return "", fmt.Sprintf("%q is a design rule, which is pointed at and not automated: write livt:design-rule in place of %s", m[1], Marker)
	}
	if key, ok := uri.ParseDomainRule(m[1]); ok {
		// Naming a domain rule already says the code keeps it, so there is
		// nothing for a test to claim.
		return "", fmt.Sprintf("%q is a domain rule, which is marked where the code keeps it and not automated: write livt:domain-rule %s in place of %s", m[1], key, Marker)
	}
	return m[1], ""
}
