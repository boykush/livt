// Package automation carries what an implementation repository's tests say
// they automate. A citation is a claim its author made while writing the test;
// livt records it and shows it, and never decides whether it is true.
package automation

import "time"

// Marker separates a claim from a mention. A livt URI alone in a comment is a
// reference — production code cites rules for context too — so only a marked
// line counts as automation.
const Marker = "livt:automates"

// UbiquitousRuleMarker opens a line that names a ubiquitous rule or points at
// one by its key. The word is still the maintainer's working name, so it is
// spelled here and nowhere else: every reader and every message takes it from
// this constant.
const UbiquitousRuleMarker = "livt:ubiquitous-rule"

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

// UbiquitousRule is one line of an implementation repository holding a rule
// that appears everywhere rather than in one story. The rule lives in the
// implementation and livt only reads it, so the line is the whole record: the
// key that says which rule it is, and the name on the one line that names it.
type UbiquitousRule struct {
	// Key is a sequence of words, as a story's key is. The same key on
	// another line, or in another repository, is the same rule.
	Key string `json:"key"`
	// Name is written in one place, which is the source for it. Every other
	// line carries the key alone and leaves this empty.
	Name string `json:"name,omitempty"`
	// Terms are the livt URIs of the terms the line points at. Pointing at
	// one is optional: a rule may belong to no term, as a term may belong to
	// no context.
	Terms []string `json:"terms,omitempty"`
	File  string   `json:"file"`
	Line  int      `json:"line"`
	URL   string   `json:"url,omitempty"`
}

// Report is one implementation repository's answer, covering the whole of it.
// That coverage is what lets a reader tell "scanned and not automated" from
// "never looked" — the absent report is the second, and needs no declaration
// anywhere to say so.
type Report struct {
	Repo        string     `json:"repo"`
	Rev         string     `json:"rev,omitempty"`
	GeneratedAt time.Time  `json:"generated_at"`
	Citations   []Citation `json:"citations"`
	// UbiquitousRules is left out of a report that found none, so a report
	// written before the field existed and one written after read the same.
	UbiquitousRules []UbiquitousRule `json:"ubiquitous_rules,omitempty"`
}
