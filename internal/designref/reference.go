// Package designref carries the places of an implementation repository that
// point at a design rule: a component, a story in a component catalogue, a
// test, whichever suits the rule. A reference says only that the place has to
// do with the rule. It claims nothing about the rule being kept, so it is no
// automation and counts towards no status; livt collects the lines and shows
// where they are.
package designref

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/boykush/livt/internal/comment"
	"github.com/boykush/livt/internal/uri"
)

// Marker opens a line that points at a design rule. It is spelled here and
// nowhere else: every reader and every message takes it from this constant.
const Marker = "livt:design-rule"

// Reference is one line of an implementation repository pointing at a design
// rule. File is relative to the scanned repository's root.
type Reference struct {
	// URI is the design rule's livt URI, spelled out beside the browsable
	// URL for the reason a citation's is.
	URI  string `json:"livt_uri"`
	File string `json:"file"`
	Line int    `json:"line"`
	URL  string `json:"url,omitempty"`
}

var (
	reference = regexp.MustCompile(comment.Lead + regexp.QuoteMeta(Marker) + `\s+(\S+)` + comment.Tail)
	attempt   = regexp.MustCompile(comment.Lead + regexp.QuoteMeta(Marker) + `(\s|$)`)
)

// Marked reports whether a line means to be a reference, read or not.
func Marked(text string) bool {
	return attempt.MatchString(text)
}

// Read reads the design rule a marked line points at. It answers with a
// warning rather than a URI when the line cannot be read, and with neither
// for a template, which shows the shape and points at nothing.
func Read(text string) (pointed string, warning string) {
	m := reference.FindStringSubmatch(text)
	if m == nil {
		return "", Marker + " must be followed by the livt URI of one design rule and nothing else"
	}
	if strings.ContainsAny(m[1], "{}") {
		return "", ""
	}
	if !IsDesignRule(m[1]) {
		return "", fmt.Sprintf("%q is not the livt URI of a design rule", m[1])
	}
	return m[1], ""
}

// IsDesignRule reports whether a livt URI names a design rule.
func IsDesignRule(raw string) bool {
	_, _, ok := uri.ParseDesignRule(raw)
	return ok
}
