package automation

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/boykush/livt/internal/uri"
)

// commentLead is what may precede the marker: whitespace and the punctuation
// every language starts a comment with. Word characters are excluded so the
// marker written inside code — a string literal, this file — is not read as a
// claim.
const commentLead = `^[\s/#*;%!<>'()\-]*`

var (
	// citation requires the line to hold the marker, one URI, and nothing
	// else. A trailing "and EX-02" would otherwise be dropped in silence,
	// which is how the old free-form citations lost half their examples.
	citation = regexp.MustCompile(commentLead + regexp.QuoteMeta(Marker) + `\s+(\S+)\s*$`)
	attempt  = regexp.MustCompile(commentLead + regexp.QuoteMeta(Marker) + `\b`)

	// A ubiquitous rule's line holds its key, then the name in quotes on the
	// one line that names it, then any terms it points at. The name is quoted
	// because it is prose with spaces in it, and the quotes are what keep a
	// term URI after it from being read as its last word.
	ubiquitousRule        = regexp.MustCompile(commentLead + regexp.QuoteMeta(UbiquitousRuleMarker) + `\s+(\S+)(?:\s+"([^"]*)")?((?:\s+\S+)*)\s*$`)
	ubiquitousRuleAttempt = regexp.MustCompile(commentLead + regexp.QuoteMeta(UbiquitousRuleMarker) + `(\s|$)`)

	// ubiquitousRuleKey is a story key's alphabet: words of lowercase letters
	// and digits joined by hyphens, so a key reads the same in a comment, a
	// URL and a file name.
	ubiquitousRuleKey = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// skipDirs are trees that hold other people's code. Hidden directories are
// skipped too, which is what keeps a nested worktree in .claude out of a scan
// of the repository around it.
var skipDirs = map[string]bool{"node_modules": true, "vendor": true, "dist": true, "target": true}

// maxFileSize keeps a scan away from data files a repository happens to carry.
const maxFileSize = 4 << 20

// Options carry what a checkout cannot answer for itself, all optional: an
// origin read from git fills the rest.
type Options struct {
	Repo        string
	Rev         string
	Base        string
	URLTemplate string
	Now         func() time.Time
}

// Scan reads a checkout and reports what its tests claim to automate. The
// warnings name lines that meant to be citations and are not, because a
// malformed claim that scans as nothing is the one failure nobody would see.
func Scan(root string, opts Options) (Report, []string, error) {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	report := Report{
		Repo:        opts.Repo,
		Rev:         opts.Rev,
		GeneratedAt: now().UTC().Truncate(time.Second),
		Citations:   []Citation{},
	}
	var warnings []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || skipDirs[name]) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > maxFileSize {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		found, rules, warned, err := scanFile(path, filepath.ToSlash(rel), opts, report.Rev)
		if err != nil {
			return err
		}
		report.Citations = append(report.Citations, found...)
		report.UbiquitousRules = append(report.UbiquitousRules, rules...)
		warnings = append(warnings, warned...)
		return nil
	})
	if err != nil {
		return Report{}, nil, err
	}
	return report, warnings, nil
}

func scanFile(path, rel string, opts Options, rev string) ([]Citation, []UbiquitousRule, []string, error) {
	f, err := os.Open(path) // #nosec G304 -- the path comes from walking the root the caller named
	if err != nil {
		return nil, nil, nil, err
	}
	defer f.Close() //nolint:errcheck // read-only

	head := make([]byte, 8000)
	n, _ := f.Read(head)
	if bytes.IndexByte(head[:n], 0) >= 0 {
		return nil, nil, nil, nil
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, nil, nil, err
	}
	// Read whole, so the walk's size cap is the only limit: a minified bundle
	// is one line as long as its file, and a line too long to read would stop
	// the scan of every other file with it.
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%s: %w", rel, err)
	}

	var found []Citation
	var rules []UbiquitousRule
	var warnings []string
	line := 0
	for text := range strings.Lines(string(data)) {
		line++
		if ubiquitousRuleAttempt.MatchString(text) {
			rule, warning, ok := readUbiquitousRule(text)
			if warning != "" {
				warnings = append(warnings, fmt.Sprintf("%s:%d: %s", rel, line, warning))
			}
			if ok {
				rule.File, rule.Line, rule.URL = rel, line, lineURL(opts, rev, rel, line)
				rules = append(rules, rule)
			}
			continue
		}
		if !attempt.MatchString(text) {
			continue
		}
		m := citation.FindStringSubmatch(text)
		if m == nil {
			warnings = append(warnings, fmt.Sprintf("%s:%d: %s must be followed by one livt URI and nothing else", rel, line, Marker))
			continue
		}
		if strings.ContainsAny(m[1], "{}") {
			// A template is documentation showing the shape, not a claim about
			// this file. Skipping it silently is what lets the marker be
			// written about in a README without inventing a citation.
			continue
		}
		if _, ok := uri.Parse(m[1]); !ok {
			warnings = append(warnings, fmt.Sprintf("%s:%d: %q is not a livt URI", rel, line, m[1]))
			continue
		}
		found = append(found, Citation{URI: m[1], File: rel, Line: line, URL: lineURL(opts, rev, rel, line)})
	}
	return found, rules, warnings, nil
}

// readUbiquitousRule reads one marked line. It answers with a warning rather
// than a rule when the line meant to be one and is not, for the reason a
// malformed citation does: a line that scans as nothing is the failure nobody
// would see.
func readUbiquitousRule(text string) (UbiquitousRule, string, bool) {
	if strings.ContainsAny(text, "{}") {
		// A template shows the shape and names no rule, as with a citation.
		return UbiquitousRule{}, "", false
	}
	m := ubiquitousRule.FindStringSubmatch(text)
	if m == nil {
		return UbiquitousRule{}, UbiquitousRuleMarker + ` must be followed by a key, then optionally a name in double quotes and the livt URIs of terms`, false
	}
	key, name := m[1], m[2]
	if !ubiquitousRuleKey.MatchString(key) {
		return UbiquitousRule{}, fmt.Sprintf("%q is not a key: write words of lowercase letters and digits joined by hyphens", key), false
	}
	if strings.Contains(m[0], `""`) && name == "" {
		return UbiquitousRule{}, "the name in quotes is empty: leave the quotes out on a line that only points at the rule", false
	}
	rule := UbiquitousRule{Key: key, Name: name}
	for _, term := range strings.Fields(m[3]) {
		// Only a term can be pointed at from here. A rule of an example
		// mapping is decided in the livt repository and claimed with the
		// other marker, and the two are kept apart on purpose.
		if _, _, ok := uri.ParseTerm(term); !ok {
			return UbiquitousRule{}, fmt.Sprintf("%q is not the livt URI of a term; a rule of an example mapping is claimed with %s", term, Marker), false
		}
		rule.Terms = append(rule.Terms, term)
	}
	return rule, "", true
}

func lineURL(opts Options, rev, rel string, line int) string {
	if opts.URLTemplate == "" || opts.Base == "" || rev == "" {
		return ""
	}
	return strings.NewReplacer(
		"{base}", opts.Base,
		"{rev}", rev,
		"{path}", rel,
		"{line}", strconv.Itoa(line),
	).Replace(opts.URLTemplate)
}
