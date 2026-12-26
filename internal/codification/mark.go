// Package codification carries the domain rules an implementation
// repository holds: rules the domain code itself promises, so that every
// place using the model gets them without keeping them again. Such a rule
// lives in the implementation, where one marked line names it; livt reads the
// lines and keeps the rule as text, and never decides one.
package codification

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/comment"
	"github.com/boykush/livt/internal/uri"
)

// Marker opens a line that names a domain rule or points at one by its
// key. The word is still the maintainer's working name, so it is spelled here
// and nowhere else: every reader and every message takes it from this
// constant.
const Marker = "livt:domain-rule"

// Mark is one line of an implementation repository carrying a ubiquitous
// rule's key. The rule lives in the implementation and livt only reads it, so
// the line is the whole record: the key that says which rule it is, and the
// name on the one line that names it.
type Mark struct {
	// Key is a sequence of words, as a story's key is. The same key on
	// another line, or in another repository, is the same rule.
	Key string `json:"key"`
	// Name is written in one place, which is the source for it. Every other
	// line carries the key alone and leaves this empty.
	Name string `json:"name,omitempty"`
	// Terms holds the livt URI of the term the rule is about. A line points
	// at one term: the field stays a list so that a report written before
	// that was settled still reads.
	Terms []string `json:"terms,omitempty"`
	File  string   `json:"file"`
	Line  int      `json:"line"`
	URL   string   `json:"url,omitempty"`
}

var (
	// A mark holds the rule's key, then the name in quotes on the one line
	// that names it, then the term it is about. The name is quoted because
	// it is prose with spaces in it, and the quotes are what keep a term URI
	// after it from being read as its last word.
	mark    = regexp.MustCompile(comment.Lead + regexp.QuoteMeta(Marker) + `\s+(\S+)(?:\s+"([^"]*)")?((?:\s+\pL\S*)*)` + comment.Tail)
	attempt = regexp.MustCompile(comment.Lead + regexp.QuoteMeta(Marker) + `(\s|$)`)

	// key is a story key's alphabet: words of lowercase letters and digits
	// joined by hyphens, so a key reads the same in a comment, a URL and a
	// file name.
	key = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// Marked reports whether a line means to be a mark, read or not.
func Marked(text string) bool {
	return attempt.MatchString(text)
}

// Read reads one marked line. It answers with a warning rather than a mark
// when the line meant to be one and is not, for the reason a malformed
// citation does: a line that scans as nothing is the failure nobody would see.
// Where the line stands is the caller's to fill in.
func Read(text string) (Mark, string, bool) {
	if strings.ContainsAny(text, "{}") {
		// A template shows the shape and names no rule, as with a citation.
		return Mark{}, "", false
	}
	m := mark.FindStringSubmatch(text)
	if m == nil {
		return Mark{}, Marker + ` must be followed by a key, then optionally a name in double quotes and the livt URI of a term`, false
	}
	k, name := m[1], m[2]
	if !key.MatchString(k) {
		return Mark{}, fmt.Sprintf("%q is not a key: write words of lowercase letters and digits joined by hyphens", k), false
	}
	if strings.Contains(m[0], `""`) && name == "" {
		return Mark{}, "the name in quotes is empty: leave the quotes out on a line that only points at the rule", false
	}
	read := Mark{Key: k, Name: name}
	for _, term := range strings.Fields(m[3]) {
		// Only a term can be pointed at from here. A rule of an example
		// mapping is decided in the livt repository and claimed with the
		// other marker, and the two are kept apart on purpose.
		if _, _, ok := uri.ParseTerm(term); !ok {
			return Mark{}, fmt.Sprintf("%q is not the livt URI of a term; a rule of an example mapping is claimed with %s", term, automation.Marker), false
		}
		read.Terms = append(read.Terms, term)
	}
	if len(read.Terms) > 1 {
		// One rule, one term: the rule is listed on that term's page and
		// nowhere else. The line is still collected with the first, since
		// dropping it would hide the rule, and the warning names what was
		// left out so nobody has to guess which term won.
		dropped := strings.Join(read.Terms[1:], ", ")
		read.Terms = read.Terms[:1]
		return read, fmt.Sprintf("%q points at more than one term: a domain rule is about one, so %s is read and %s left out", k, read.Terms[0], dropped), true
	}
	if read.Name != "" && len(read.Terms) == 0 {
		// A domain rule is about something the model names, so the line that
		// names the rule says which term. The line is still collected: a
		// rule left out would be the failure nobody sees, and the warning is
		// what gets the term added.
		return read, fmt.Sprintf("the line naming %q points at no term: end it with the livt URI of the term the rule is about", k), true
	}
	return read, "", true
}
