package collect

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/designref"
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

// Warning is something to put right about one marked line, said because a
// malformed claim that scans as nothing is the one failure nobody would see.
type Warning struct {
	Text string
	// LeftOut says the report was written without the line. A line that was
	// read all the same, such as a domain rule naming no term, leaves the
	// report whole.
	LeftOut bool
}

// Scan reads a checkout and reports what its tests claim to automate, with a
// warning for each marked line that needs putting right.
func Scan(root string, opts Options) (Report, []Warning, error) {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	report := Report{
		Repo:        opts.Repo,
		Rev:         opts.Rev,
		GeneratedAt: now().UTC().Truncate(time.Second),
		Citations:   []automation.Citation{},
	}
	var warnings []Warning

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
		found, err := scanFile(path, filepath.ToSlash(rel), opts, report.Rev)
		if err != nil {
			return err
		}
		report.Citations = append(report.Citations, found.citations...)
		report.DomainRules = append(report.DomainRules, found.marks...)
		report.DesignRuleReferences = append(report.DesignRuleReferences, found.references...)
		warnings = append(warnings, found.warnings...)
		return nil
	})
	if err != nil {
		return Report{}, nil, err
	}
	return report, warnings, nil
}

// lines is what one file's marked lines came to.
type lines struct {
	citations  []automation.Citation
	marks      []codification.Mark
	references []designref.Reference
	warnings   []Warning
}

func scanFile(path, rel string, opts Options, rev string) (lines, error) {
	f, err := os.Open(path) // #nosec G304 -- the path comes from walking the root the caller named
	if err != nil {
		return lines{}, err
	}
	defer f.Close() //nolint:errcheck // read-only

	head := make([]byte, 8000)
	n, _ := f.Read(head)
	if bytes.IndexByte(head[:n], 0) >= 0 {
		return lines{}, nil
	}
	if _, err := f.Seek(0, 0); err != nil {
		return lines{}, err
	}
	// Read whole, so the walk's size cap is the only limit: a minified bundle
	// is one line as long as its file, and a line too long to read would stop
	// the scan of every other file with it.
	data, err := io.ReadAll(f)
	if err != nil {
		return lines{}, fmt.Errorf("%s: %w", rel, err)
	}

	var found lines
	warn := func(line int, warning string, leftOut bool) {
		if warning != "" {
			found.warnings = append(found.warnings, Warning{Text: fmt.Sprintf("%s:%d: %s", rel, line, warning), LeftOut: leftOut})
		}
	}
	line := 0
	for text := range strings.Lines(string(data)) {
		line++
		// What a marked line means is its owner's to say. The walk only
		// knows where the line stands, and adds that.
		switch {
		case codification.Marked(text):
			mark, warning, ok := codification.Read(text)
			warn(line, warning, !ok)
			if ok {
				mark.File, mark.Line, mark.URL = rel, line, lineURL(opts, rev, rel, line)
				found.marks = append(found.marks, mark)
			}
		case designref.Marked(text):
			pointed, warning := designref.Read(text)
			warn(line, warning, pointed == "")
			if pointed != "" {
				found.references = append(found.references, designref.Reference{URI: pointed, File: rel, Line: line, URL: lineURL(opts, rev, rel, line)})
			}
		case automation.Marked(text):
			claimed, warning := automation.Read(text)
			warn(line, warning, claimed == "")
			if claimed != "" {
				found.citations = append(found.citations, automation.Citation{URI: claimed, File: rel, Line: line, URL: lineURL(opts, rev, rel, line)})
			}
		}
	}
	return found, nil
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
